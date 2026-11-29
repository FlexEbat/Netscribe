package collector

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/netip"
	"runtime/debug"
	"slices"
	"strings"
	"sync"
	"sync/atomic"
	"time"
	"unicode/utf8"

	"github.com/FlexEbat/Netscribe/internal/config"
	"github.com/FlexEbat/Netscribe/internal/model"
)

const (
	dnsTimeout     = time.Second
	dnsConcurrency = 256
	finishTimeout  = 5 * time.Second
	maxHostname    = 253
)

// ScanStore is the part of store.Repo the scanner needs.
type ScanStore interface {
	StartScan(ctx context.Context, target string) (model.Scan, error)
	FinishScan(ctx context.Context, id int64, status, errMsg string) error
	GetScan(ctx context.Context, id int64) (model.Scan, error)
	ApplyResult(ctx context.Context, scanID int64, r Result) error
}

// Resolver does reverse DNS lookups. *net.Resolver satisfies it.
type Resolver interface {
	LookupAddr(ctx context.Context, addr string) ([]string, error)
}

// Scanner runs the collectors in order and records the outcome.
type Scanner struct {
	store     ScanStore
	discovery Collector
	resolver  Resolver
	log       *slog.Logger
	dnsWait   time.Duration
	events    Publisher
	busy      atomic.Bool

	// The scan that runs and how to stop it. userCancelled says that a person stopped it,
	// which ends it as cancelled and not as failed.
	runMu         sync.Mutex
	runID         int64
	runCancel     context.CancelFunc
	userCancelled bool

	// cfg is the config in force, SetConfig replaces it while the server runs. A scan
	// copies it into scanCfg when it takes the scan slot and keeps that copy to the end,
	// so a reload never changes a running scan.
	cfgMu   sync.RWMutex
	cfg     config.Config
	scanCfg config.Config

	// wake tells Schedule that scan.interval changed. timer is replaced in tests.
	wake chan struct{}
	// failed tells Schedule that a scheduled scan failed, so it can retry after scan.retryAfter.
	failed chan struct{}
	timer  func(time.Duration) (<-chan time.Time, func() bool)

	// enrichers run after the discovery stage, in order: SNMP first, because LLDP uses
	// what it learned. An error of an enricher is logged, the scan goes on.
	enrichers []Collector

	// late run after classify, in order: the order of section 5.2 puts ssh behind it.
	// An error of a late collector is logged, the scan goes on.
	late []Collector

	// docker is also the last of late. It keeps its own state and watches the daemon
	// between scans.
	docker *Docker

	// dhcp listens between scans when discovery.dhcpListen is on.
	dhcp *DHCP

	// classifier sets the kind of devices nothing else has typed, facts gives it
	// sysServices and open ports. Both are optional.
	classifier *Classifier
	facts      func(model.DeviceKey) Facts

	// nmap is the optional last resort for devices nothing else could type. It is asked
	// only when discovery.nmap is on, and then only about those devices.
	nmap *Nmap
}

// NewScanner returns a scanner that discovers hosts with ARP and resolves names with system DNS.
func NewScanner(store ScanStore, cfg config.Config, log *slog.Logger) *Scanner {
	probe, snmp, services := NewProbe(log), NewSNMP(log), NewServices(log)
	openWebPorts := func(ip string) []int { return mergePorts(probe.openPorts(ip), services.openPorts(ip)) }
	httpBanner, mdns, ssdp := NewHTTPBanner(log, openWebPorts), NewMDNS(log), NewSSDP(log)
	dhcp := NewDHCP(log)
	tlsCerts := NewTLSCerts(log, func(addr string) []int { return mergePorts(probe.openPorts(addr), services.openPorts(addr)) })
	nmap := NewNmap(log)
	nmap.ports = openWebPorts
	docker := NewDocker(cfg.Docker, log)
	lldp := NewLLDP(snmp, log)
	classifier, err := DefaultClassifier()
	if err != nil {
		log.Error("the built-in classify rules are broken, kinds are not set", "err", err)
		classifier = nil
	}
	return &Scanner{
		store: store, discovery: NewARP(), resolver: net.DefaultResolver, cfg: cfg, log: log, dnsWait: dnsTimeout,
		wake: make(chan struct{}, 1), failed: make(chan struct{}, 1),
		// The order matters: the probe finds hosts the SNMP collector then asks, LLDP
		// tells which ports are trunks, and the router and switch tables use both.
		dhcp:       dhcp,
		enrichers:  []Collector{NewNDP(log), probe, snmp, lldp, NewSNMPARP(snmp, lldp, log), services, httpBanner, tlsCerts, mdns, ssdp, dhcp},
		late:       []Collector{NewSSH(log), docker},
		docker:     docker,
		classifier: classifier,
		nmap:       nmap,
		facts: func(k model.DeviceKey) Facts {
			f := Facts{
				Services: -1, Ports: openWebPorts(k.IP),
				HTTP: httpBanner.banner(k.IP), MDNS: mdns.serviceTypes(k.IP), SSDP: ssdp.announced(k.IP), Nmap: nmap.guess(k.IP), TLS: tlsCerts.certFacts(k.IP), DHCP: dhcp.facts(k.MAC),
			}
			if n, ok := snmp.servicesOf(k.IP); ok {
				f.Services = n
			}
			return f
		},
	}
}

// ErrBusy means another scan is running: one scan at a time (section 9.6 of the spec).
var ErrBusy = errors.New("a scan is already running")

// ErrNotRunning means the scan that was asked to stop is not the one that runs.
var ErrNotRunning = errors.New("the scan is not running")

// ErrNoTargets means there is nothing to scan: no targets are configured.
var ErrNoTargets = errors.New("no scan targets")

// Publisher receives scan events. *events.Hub satisfies it. A nil Publisher drops them.
type Publisher interface {
	Publish(name string, data any)
}

// Progress is the data of a scan.progress event.
type Progress struct {
	ScanID int64  `json:"scanId"`
	Stage  string `json:"stage"`
	Done   int    `json:"done"`
	Total  int    `json:"total"`
}

// stages is the number of progress steps of a scan: discovery, dns, store, and snmp
// (with lldp) when enrichers are set.
func (s *Scanner) stages() int {
	if len(s.enrichers) > 0 {
		return 4
	}
	return 3
}

// SetEvents sets the receiver of scan events.
func (s *Scanner) SetEvents(p Publisher) { s.events = p }

// Docker returns the Docker collector, which the server also runs between scans.
func (s *Scanner) Docker() *Docker { return s.docker }

// Busy reports whether a scan is running: the automatic update waits for it to end.
func (s *Scanner) Busy() bool { return s.busy.Load() }

func (s *Scanner) config() config.Config {
	s.cfgMu.RLock()
	defer s.cfgMu.RUnlock()
	return s.cfg
}

// SetConfig replaces the config for the next scan. The scan that is running ends with
// the config it started with. The Docker collector reconnects when its settings change.
func (s *Scanner) SetConfig(cfg config.Config) {
	s.cfgMu.Lock()
	intervalChanged := s.cfg.Scan.Interval != cfg.Scan.Interval
	targetsChanged := !slices.Equal(s.cfg.Scan.Targets, cfg.Scan.Targets) || s.cfg.AllowPublicTargets != cfg.AllowPublicTargets
	s.cfg = cfg
	s.cfgMu.Unlock()
	if s.docker != nil {
		s.docker.Reconfigure(cfg.Docker)
		if targetsChanged {
			s.docker.Retarget()
		}
	}
	if intervalChanged {
		select {
		case s.wake <- struct{}{}:
		default: // a wake-up is already waiting
		}
	}
}

func (s *Scanner) publish(name string, data any) {
	if s.events != nil {
		s.events.Publish(name, data)
	}
}

func (s *Scanner) progress(scanID int64, stage string, done int) {
	s.publish("scan.progress", Progress{ScanID: scanID, Stage: stage, Done: done, Total: s.stages()})
}

// begin takes the single scan slot and records the new scan. The caller releases the
// slot with s.busy.Store(false) once the scan has ended.
func (s *Scanner) begin(ctx context.Context, targets []netip.Prefix, withNmap bool) (model.Scan, error) {
	if len(targets) == 0 {
		return model.Scan{}, ErrNoTargets
	}
	if !s.busy.CompareAndSwap(false, true) {
		return model.Scan{}, ErrBusy
	}
	scan, err := s.store.StartScan(ctx, joinTargets(targets))
	if err != nil {
		s.busy.Store(false)
		return model.Scan{}, fmt.Errorf("start scan: %w", err)
	}
	s.scanCfg = s.config()
	if withNmap {
		s.scanCfg.Discovery.Nmap = true // for this scan only
	}
	s.log.Info("scan started", "scan", scan.ID, "target", scan.Target)
	s.publish("scan.started", scan)
	return scan, nil
}

// Run scans the targets and waits for the result. The discovery stage decides the
// outcome: when it fails, or the scan is canceled before the result is stored, the
// scan ends as failed and the device state stays as it was.
func (s *Scanner) Run(ctx context.Context, targets []netip.Prefix) (model.Scan, error) {
	scan, err := s.begin(ctx, targets, false)
	if err != nil {
		return model.Scan{}, err
	}
	defer s.busy.Store(false)
	rctx, stop := s.track(ctx, scan.ID)
	defer stop()
	return s.execute(rctx, scan, targets)
}

// track makes the scan stoppable by Cancel. The returned stop ends the tracking.
func (s *Scanner) track(ctx context.Context, id int64) (context.Context, func()) {
	rctx, cancel := context.WithCancel(ctx)
	s.runMu.Lock()
	s.runID, s.runCancel, s.userCancelled = id, cancel, false
	s.runMu.Unlock()
	return rctx, func() {
		s.runMu.Lock()
		if s.runID == id {
			s.runID, s.runCancel, s.userCancelled = 0, nil, false
		}
		s.runMu.Unlock()
		cancel()
	}
}

// Cancel ends the running scan id: nothing it found is applied and the scan row gets the
// status cancelled. ErrNotRunning means that scan is not the one that runs.
func (s *Scanner) Cancel(id int64) error {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	if s.runID == 0 || s.runID != id || s.runCancel == nil {
		return ErrNotRunning
	}
	s.userCancelled = true
	s.runCancel()
	return nil
}

// cancelledByPerson says whether the scan id was stopped by Cancel and not by the end of
// the server.
func (s *Scanner) cancelledByPerson(id int64) bool {
	s.runMu.Lock()
	defer s.runMu.Unlock()
	return s.runID == id && s.userCancelled
}

// Start records the scan and returns it while the scan continues in the background
// until it ends or ctx is canceled. ErrBusy means a scan is already running.
func (s *Scanner) Start(ctx context.Context, targets []netip.Prefix) (model.Scan, error) {
	return s.start(ctx, targets, false, false)
}

// StartWithNmap is Start with nmap switched on for this scan, whatever discovery.nmap says.
func (s *Scanner) StartWithNmap(ctx context.Context, targets []netip.Prefix) (model.Scan, error) {
	return s.start(ctx, targets, true, false)
}

// start begins a scan in the background. scheduled marks a scan the schedule started: only
// its failure is retried after scan.retryAfter, a failed scan that a person started is not.
func (s *Scanner) start(ctx context.Context, targets []netip.Prefix, withNmap, scheduled bool) (model.Scan, error) {
	scan, err := s.begin(ctx, targets, withNmap)
	if err != nil {
		return model.Scan{}, err
	}
	rctx, stop := s.track(ctx, scan.ID)
	go func() {
		defer s.busy.Store(false)
		defer stop()
		defer func() {
			// Collectors are guarded one by one, this catches the rest of a scan. Without
			// it a bug would end the process and leave the scan row running.
			if r := recover(); r != nil {
				s.log.Error("scan panicked", "scan", scan.ID, "panic", r, "stack", string(debug.Stack()))
				_, _ = s.fail(rctx, scan.ID, fmt.Errorf("internal error: %v", r))
			}
		}()
		// execute records its own failure in the log and in the scan row.
		if _, err := s.execute(rctx, scan, targets); err != nil && scheduled && rctx.Err() == nil {
			select {
			case s.failed <- struct{}{}:
			default: // a retry is already waiting
			}
		}
	}()
	return scan, nil
}

// Schedule starts a scan every scan.interval until ctx ends. An interval of 0 turns the
// schedule off. A new interval takes effect at once: the wait starts over with it. A tick
// that finds a scan still running is skipped. targets turns the config in force into the
// scan targets, so a change of scan.targets applies to the next scheduled scan.
func (s *Scanner) Schedule(ctx context.Context, targets func(config.Config) ([]netip.Prefix, error)) {
	newTimer := s.timer
	if newTimer == nil {
		newTimer = func(d time.Duration) (<-chan time.Time, func() bool) {
			t := time.NewTimer(d)
			return t.C, t.Stop
		}
	}
	if s.dhcp != nil {
		s.dhcp.Listen(ctx, s.config().Discovery.DHCPListen, func() []netip.Prefix {
			p, _ := targets(s.config()) // a bad target list leaves nothing to listen on
			return p
		})
	}
	for {
		var tick <-chan time.Time
		stop := func() bool { return false }
		if iv := s.config().Scan.Interval.Std(); iv > 0 {
			tick, stop = newTimer(iv)
		}
		select {
		case <-ctx.Done():
			stop()
			return
		case <-s.wake:
			stop()
		case <-tick:
			s.scheduled(ctx, targets)
		case <-s.failed:
			stop()
			s.retryAfterFailure(ctx, targets, newTimer)
		}
	}
}

// retryAfterFailure waits scan.retryAfter and starts the scheduled scan again. It ends early
// when the config changes the schedule or ctx ends. A retry that fails asks for the next one.
func (s *Scanner) retryAfterFailure(ctx context.Context, targets func(config.Config) ([]netip.Prefix, error), newTimer func(time.Duration) (<-chan time.Time, func() bool)) {
	wait := s.config().Scan.RetryAfter.Std()
	if wait <= 0 {
		return
	}
	s.log.Info("the scheduled scan failed, trying again", "after", wait.String())
	tick, stop := newTimer(wait)
	select {
	case <-ctx.Done():
		stop()
	case <-s.wake:
		stop()
	case <-tick:
		s.scheduled(ctx, targets)
	}
}

func (s *Scanner) scheduled(ctx context.Context, targets func(config.Config) ([]netip.Prefix, error)) {
	list, err := targets(s.config())
	if err != nil {
		s.log.Warn("scheduled scan not started", "err", err)
		return
	}
	_, err = s.start(ctx, list, false, true)
	switch {
	case err == nil:
	case errors.Is(err, ErrBusy):
		s.log.Info("scheduled scan skipped, the previous scan is still running")
	case errors.Is(err, ErrNoTargets):
		s.log.Warn("scheduled scan skipped, no scan targets are configured")
	default:
		s.log.Error("scheduled scan not started", "err", err)
	}
}

func (s *Scanner) execute(ctx context.Context, scan model.Scan, targets []netip.Prefix) (model.Scan, error) {
	res, err := safeCollect(ctx, s.discovery, Input{Targets: targets, Config: s.scanCfg})
	if err != nil {
		return s.fail(ctx, scan.ID, fmt.Errorf("%s: %w", s.discovery.Name(), err))
	}
	s.progress(scan.ID, "discovery", 1)
	s.resolveHostnames(ctx, res.Devices)
	if err := ctx.Err(); err != nil {
		return s.fail(ctx, scan.ID, err)
	}
	s.progress(scan.ID, "dns", 2)
	if len(s.enrichers) > 0 {
		res = s.enrich(ctx, targets, res)
		if err := ctx.Err(); err != nil {
			return s.fail(ctx, scan.ID, err)
		}
		s.progress(scan.ID, "snmp", 3)
	}
	res.OfflineAfter = s.scanCfg.Scan.OfflineAfter
	if err := s.store.ApplyResult(ctx, scan.ID, res); err != nil {
		return s.fail(ctx, scan.ID, fmt.Errorf("store result: %w", err))
	}
	s.progress(scan.ID, "store", s.stages())

	fctx, cancel := detached(ctx)
	defer cancel()
	if err := s.store.FinishScan(fctx, scan.ID, "done", ""); err != nil {
		return model.Scan{}, fmt.Errorf("finish scan: %w", err)
	}
	final, err := s.store.GetScan(fctx, scan.ID)
	if err != nil {
		return model.Scan{}, fmt.Errorf("read scan: %w", err)
	}
	s.log.Info("scan finished", "scan", final.ID, "devices", final.DeviceCount)
	s.publish("scan.finished", final)
	s.publish("topology.changed", struct{}{})
	return final, nil
}

// enrich runs the enrichers on the devices the discovery stage found and appends what
// they learn. The store applies the inputs in order and a later non-empty value wins, so
// a name read over SNMP replaces the name from reverse DNS. A failing enricher costs only
// its own facts.
func (s *Scanner) enrich(ctx context.Context, targets []netip.Prefix, base Result) Result {
	var devices []model.Device
	known := map[model.DeviceKey]struct{}{}
	remember := func(inputs []model.DeviceInput) {
		for _, d := range inputs {
			if d.IP6 != "" && d.Key.MAC != "" {
				// The IPv6 address goes to the device that has the MAC, or starts a device
				// that has no IPv4 address at all.
				if i := slices.IndexFunc(devices, func(x model.Device) bool { return x.MAC == d.Key.MAC }); i >= 0 {
					devices[i].IP6 = d.IP6
				} else if d.Key.IP == "" {
					devices = append(devices, model.Device{MAC: d.Key.MAC, IP6: d.IP6, Hostname: d.Hostname})
					known[d.Key] = struct{}{}
					continue
				}
			}
			if _, ok := known[d.Key]; ok || d.Key.IP == "" {
				continue
			}
			known[d.Key] = struct{}{}
			devices = append(devices, model.Device{MAC: d.Key.MAC, IP: d.Key.IP, Hostname: d.Hostname})
		}
	}
	remember(base.Devices)

	res := base
	// collect runs cs on what is known so far and merges what they return. It reports
	// false when the scan was canceled.
	collect := func(cs []Collector) bool {
		for _, c := range cs {
			if ctx.Err() != nil {
				return false
			}
			// Devices found by an earlier collector are asked by the later ones.
			out, err := safeCollect(ctx, c, Input{Targets: targets, Devices: devices, Config: s.scanCfg})
			if err != nil {
				if ctx.Err() == nil {
					s.log.Warn("collector failed", "collector", c.Name(), "err", err)
				}
				continue
			}
			if s.resolver != nil {
				s.resolveHostnames(ctx, out.Devices) // names for the hosts the discovery stage did not see
			}
			remember(out.Devices)
			res.Devices = append(res.Devices, out.Devices...)
			res.Interfaces = append(res.Interfaces, out.Interfaces...)
			res.Links = append(res.Links, out.Links...)
			res.LinksPolled = append(res.LinksPolled, out.LinksPolled...)
			res.FDBPolled = append(res.FDBPolled, out.FDBPolled...)
			res.Services = mergeServices(res.Services, out.Services)
			res.ServicesPolled = append(res.ServicesPolled, out.ServicesPolled...)
			res.Containers = append(res.Containers, out.Containers...)
			res.ContainersPolled = append(res.ContainersPolled, out.ContainersPolled...)
		}
		return true
	}
	if !collect(s.enrichers) {
		return res
	}
	fillVendors(res.Devices)
	if s.classifier != nil {
		res.Devices = append(res.Devices, s.askNmap(ctx, targets, devices, res.Devices)...)
		s.classifier.Apply(res.Devices, s.facts)
	}
	collect(s.late)
	return res
}

// askNmap runs nmap on the devices that no other source could type, before the
// classifier looks at what it guessed. It does nothing unless discovery.nmap is on.
func (s *Scanner) askNmap(ctx context.Context, targets []netip.Prefix, devices []model.Device, inputs []model.DeviceInput) []model.DeviceInput {
	if s.nmap == nil || !s.scanCfg.Discovery.Nmap {
		return nil
	}
	// With discovery.nmapScope "all" every device is asked, with the default only the
	// ones nothing else could type. The collector itself skips a device with no open port.
	untyped := map[string]bool{}
	for _, k := range s.classifier.Untyped(inputs, s.facts) {
		untyped[k.IP] = true
	}
	all := s.scanCfg.Discovery.NmapScope == "all"
	var ask []model.Device
	for _, d := range devices {
		if all || untyped[d.IP] {
			ask = append(ask, d)
		}
	}
	if len(ask) == 0 {
		return nil
	}
	out, err := safeCollect(ctx, s.nmap, Input{Targets: targets, Devices: ask, Config: s.scanCfg})
	if err != nil {
		if ctx.Err() == nil {
			s.log.Warn("collector failed", "collector", s.nmap.Name(), "err", err)
		}
		return nil
	}
	return out.Devices
}

// IdentifyResult is what nmap found out about one device.
type IdentifyResult struct {
	OS   string           // the system name, may be empty
	Kind model.DeviceKind // the kind the classifier derives from it, unknown when none
}

// StartIdentify asks nmap about one device in the background and calls done with the
// answer. It refuses at once when nmap cannot be found, when the address is not IPv4, or
// when a scan or another identification is running, because they share the scan slot.
func (s *Scanner) StartIdentify(ctx context.Context, ip string, done func(IdentifyResult, error)) error {
	if s.nmap == nil || !s.nmap.State(s.config().Discovery).Available {
		return ErrNmapUnavailable
	}
	addr, err := netip.ParseAddr(ip)
	if err != nil || !addr.Is4() {
		return ErrNoAddress
	}
	// A manual device can carry any address, so the same limit as for a scan applies here:
	// without it a person who may add devices could aim nmap at loopback, a link-local
	// service or a host on the Internet.
	if !inScanTargets(s.config(), addr) {
		return ErrOutOfScope
	}
	if !s.busy.CompareAndSwap(false, true) {
		return ErrBusy
	}
	go func() {
		defer s.busy.Store(false)
		defer func() {
			if r := recover(); r != nil {
				s.log.Error("identify panicked", "panic", r, "stack", string(debug.Stack()))
				done(IdentifyResult{Kind: model.KindUnknown}, fmt.Errorf("internal error: %v", r))
			}
		}()
		id, err := s.nmap.Identify(ctx, s.config().Discovery, ip)
		res := IdentifyResult{OS: id.OS, Kind: model.KindUnknown}
		if err == nil && s.classifier != nil {
			res.Kind = s.classifier.Kind("", "", Facts{Services: -1, Nmap: id.Facts})
		}
		done(res, err)
	}()
	return nil
}

// inScanTargets reports whether addr lies inside one of the scan targets of cfg.
func inScanTargets(cfg config.Config, addr netip.Addr) bool {
	for _, t := range cfg.Scan.Targets {
		p, err := config.ParseTarget(t, cfg.AllowPublicTargets)
		if err == nil && p.Contains(addr) {
			return true
		}
	}
	return false
}

// NmapState tells whether nmap is switched on and can be found.
func (s *Scanner) NmapState() NmapState {
	if s.nmap == nil {
		return NmapState{Reason: "nmap is not part of this build"}
	}
	return s.nmap.State(s.config().Discovery)
}

// mergeServices adds the services of later to those of base. A service that is in both
// keeps one entry, where a banner or a name that is set wins over one that is empty, so
// the port scan and the HTTP stage do not wipe each other when the store applies them.
func mergeServices(base, later []model.ServiceInput) []model.ServiceInput {
	type key struct {
		dev   model.DeviceKey
		ip    string
		port  int
		proto string
	}
	index := make(map[key]int, len(base))
	for i, s := range base {
		index[key{s.Device, s.IP, s.Port, s.Proto}] = i
	}
	for _, s := range later {
		k := key{s.Device, s.IP, s.Port, s.Proto}
		i, ok := index[k]
		if !ok {
			index[k] = len(base)
			base = append(base, s)
			continue
		}
		if s.Name != "" {
			base[i].Name = s.Name
		}
		if s.Banner != "" {
			base[i].Banner = s.Banner
		}
		if s.TLS != nil {
			base[i].TLS = s.TLS
		}
	}
	return base
}

// mergePorts joins two lists of open ports without repeats.
func mergePorts(a, b []int) []int {
	seen := map[int]struct{}{}
	var out []int
	for _, list := range [][]int{a, b} {
		for _, p := range list {
			if _, ok := seen[p]; !ok {
				seen[p] = struct{}{}
				out = append(out, p)
			}
		}
	}
	return out
}

// fail records the failure with a context that survives cancellation, because
// the usual reason to land here is that ctx was canceled.
func (s *Scanner) fail(ctx context.Context, id int64, cause error) (model.Scan, error) {
	if s.cancelledByPerson(id) {
		return s.cancelled(ctx, id, cause)
	}
	msg := cause.Error()
	if errors.Is(cause, context.Canceled) {
		msg = "canceled"
	}
	fctx, cancel := detached(ctx)
	defer cancel()
	if err := s.store.FinishScan(fctx, id, "failed", msg); err != nil {
		s.log.Error("record failed scan", "scan", id, "err", err)
		return model.Scan{}, cause
	}
	s.log.Warn("scan failed", "scan", id, "reason", msg)
	final, err := s.store.GetScan(fctx, id)
	if err != nil {
		return model.Scan{}, cause
	}
	s.publish("scan.finished", final)
	return final, cause
}

// cancelled ends a scan a person stopped. It is not a failure: nothing was applied, so the
// devices and their missed_scans stay as they were, and nobody is told the scan failed.
func (s *Scanner) cancelled(ctx context.Context, id int64, cause error) (model.Scan, error) {
	fctx, cancel := detached(ctx)
	defer cancel()
	if err := s.store.FinishScan(fctx, id, "cancelled", ""); err != nil {
		s.log.Error("record cancelled scan", "scan", id, "err", err)
		return model.Scan{}, cause
	}
	s.log.Info("scan cancelled", "scan", id)
	final, err := s.store.GetScan(fctx, id)
	if err != nil {
		return model.Scan{}, cause
	}
	s.publish("scan.finished", final)
	return final, cause
}

func detached(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(context.WithoutCancel(ctx), finishTimeout)
}

func joinTargets(targets []netip.Prefix) string {
	parts := make([]string, len(targets))
	for i, t := range targets {
		parts[i] = t.String()
	}
	return strings.Join(parts, ",")
}

// resolveHostnames fills empty hostnames from reverse DNS. Every lookup has its own
// timeout and they run side by side, so a dead DNS server costs one timeout in total.
func (s *Scanner) resolveHostnames(ctx context.Context, devs []model.DeviceInput) {
	sem := make(chan struct{}, dnsConcurrency)
	var wg sync.WaitGroup
loop:
	for i := range devs {
		if devs[i].Hostname != "" || (devs[i].Key.IP == "" && devs[i].IP6 == "") {
			continue
		}
		select {
		case sem <- struct{}{}:
		case <-ctx.Done():
			break loop
		}
		wg.Add(1)
		go func(d *model.DeviceInput) {
			defer wg.Done()
			defer func() { <-sem }()
			lctx, cancel := context.WithTimeout(ctx, s.dnsWait)
			defer cancel()
			addr := d.Key.IP
			if addr == "" {
				addr = d.IP6
			}
			names, err := s.resolver.LookupAddr(lctx, addr)
			if err != nil || len(names) == 0 {
				return
			}
			d.Hostname = cleanHostname(names[0])
		}(&devs[i])
	}
	wg.Wait()
}

func cleanHostname(name string) string {
	name = strings.TrimSuffix(strings.TrimSpace(name), ".")
	if len(name) > maxHostname {
		name = name[:maxHostname]
		// Do not leave half of a multi-byte character at the end.
		for name != "" {
			if r, size := utf8.DecodeLastRuneInString(name); r != utf8.RuneError || size > 1 {
				break
			}
			name = name[:len(name)-1]
		}
	}
	return strings.Map(func(r rune) rune {
		if model.UnsafeRune(r) {
			return -1 // names come from the network and end up in logs and terminals
		}
		return r
	}, name)
}
