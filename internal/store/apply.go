package store

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/netip"
	"strings"
	"unicode/utf8"

	"github.com/FlexEbat/Netscribe/internal/collector"
	"github.com/FlexEbat/Netscribe/internal/model"
	dbgen "github.com/FlexEbat/Netscribe/internal/store/db"
)

// ApplyResult merges the result of a scan into the database in one transaction.
//
// A device is identified by its MAC, or by its IP when it has none. A known MAC with
// a new IP updates the row. A device found by IP that has no MAC yet gets the MAC.
// Devices whose IP lies inside the scan targets and that the scan did not see are counted
// as missed and go offline when they have missed Result.OfflineAfter scans in a row. They
// stay in the database. Devices outside the targets are left alone,
// so scanning one subnet never marks the others offline.
func (s *Store) ApplyResult(ctx context.Context, scanID int64, r collector.Result) error {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("apply result: %w", err)
	}
	defer func() { _ = tx.Rollback() }() // after Commit this is a no-op
	q := s.q.WithTx(tx)

	scan, err := q.GetScan(ctx, scanID)
	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return fmt.Errorf("apply result: %w", err)
	}
	if scan.Status != "running" {
		return fmt.Errorf("apply result: scan %d is not running", scanID)
	}
	targets, err := parseTargets(scan.Target)
	if err != nil {
		return fmt.Errorf("apply result: %w", err)
	}

	// The first completed scan is the baseline: it has nothing to compare with, so it
	// writes no changes. Later scans are compared with the state they started from.
	done, err := q.CountDoneScansExcept(ctx, scanID)
	if err != nil {
		return fmt.Errorf("apply result: %w", err)
	}
	var before snapshot
	if done > 0 {
		if before, err = takeSnapshot(ctx, q); err != nil {
			return fmt.Errorf("apply result: %w", err)
		}
	}

	ts := formatTime(s.now())
	seen := make(map[int64]struct{}, len(r.Devices))
	for _, in := range r.Devices {
		id, err := mergeDevice(ctx, q, in, ts)
		if err != nil {
			return fmt.Errorf("apply result: %w", err)
		}
		seen[id] = struct{}{}
	}

	if err := applyInterfaces(ctx, q, r.Interfaces); err != nil {
		return fmt.Errorf("apply result: %w", err)
	}
	if err := applyLinks(ctx, q, r, ts); err != nil {
		return fmt.Errorf("apply result: %w", err)
	}
	if err := applyServices(ctx, q, r, ts); err != nil {
		return fmt.Errorf("apply result: %w", err)
	}
	if err := applyContainers(ctx, q, r, ts); err != nil {
		return fmt.Errorf("apply result: %w", err)
	}

	// A result that does not say (a test, the seed) keeps the old rule: gone at the first miss.
	offlineAfter := int64(max(r.OfflineAfter, 1))
	online, err := q.ListOnlineDeviceAddrs(ctx)
	if err != nil {
		return fmt.Errorf("apply result: %w", err)
	}
	for _, d := range online {
		if _, ok := seen[d.ID]; ok || (!inTargets(targets, d.Ip) && !inTargets(targets, d.Ip6)) {
			continue
		}
		// A device that a scan misses counts as missed. It goes offline when the count reaches
		// scan.offlineAfter, so one lost packet writes no offline change. A scan that failed
		// never gets here, so it counts for no device. A manual device is not in this list.
		missed, err := q.MissDevice(ctx, d.ID)
		if err != nil {
			return fmt.Errorf("apply result: %w", err)
		}
		if missed >= offlineAfter {
			if err := q.SetDeviceOffline(ctx, d.ID); err != nil {
				return fmt.Errorf("apply result: %w", err)
			}
		}
	}

	// The presence of every scanned device, as the scan leaves it. A manual device is not
	// scanned, so a row for it would only invent an uptime.
	all, err := q.ListDevices(ctx)
	if err != nil {
		return fmt.Errorf("apply result: %w", err)
	}
	for _, d := range all {
		_, was := seen[d.ID]
		if d.Manual != 0 || (!was && !inTargets(targets, d.Ip) && !inTargets(targets, d.Ip6)) {
			continue
		}
		// Presence says whether this scan saw the device. A device that is still online because
		// it has not missed enough scans was not there, and the history must say so.
		var seenNow int64
		if was {
			seenNow = 1
		}
		if err := q.InsertPresence(ctx, dbgen.InsertPresenceParams{ScanID: scanID, DeviceID: d.ID, Online: seenNow, Ip: d.Ip}); err != nil {
			return fmt.Errorf("apply result: %w", err)
		}
	}

	if done > 0 {
		after, err := takeSnapshot(ctx, q)
		if err != nil {
			return fmt.Errorf("apply result: %w", err)
		}
		if err := writeChanges(ctx, q, scanID, ts, diffSnapshots(before, after)); err != nil {
			return fmt.Errorf("apply result: %w", err)
		}
	}

	links, err := q.ListLinks(ctx)
	if err != nil {
		return fmt.Errorf("apply result: %w", err)
	}
	containers, err := q.CountContainers(ctx)
	if err != nil {
		return fmt.Errorf("apply result: %w", err)
	}
	if err := q.SetScanCounts(ctx, dbgen.SetScanCountsParams{
		DeviceCount: int64(len(seen)), LinkCount: int64(len(links)), ContainerCount: containers, ID: scanID,
	}); err != nil {
		return fmt.Errorf("apply result: %w", err)
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("apply result: %w", err)
	}
	return nil
}

func parseTargets(list string) ([]netip.Prefix, error) {
	var out []netip.Prefix
	for _, part := range strings.Split(list, ",") {
		p, err := netip.ParsePrefix(strings.TrimSpace(part))
		if err != nil {
			return nil, fmt.Errorf("scan target %q: %w", part, err)
		}
		out = append(out, p)
	}
	return out, nil
}

func inTargets(targets []netip.Prefix, ip string) bool {
	addr, err := netip.ParseAddr(ip)
	if err != nil {
		return false
	}
	for _, t := range targets {
		if t.Contains(addr) {
			return true
		}
	}
	return false
}

// mergeDevice inserts or updates one device and returns its row id.
// A non-empty value wins over an empty one, and an unknown kind never replaces a known one.
func mergeDevice(ctx context.Context, q *dbgen.Queries, in model.DeviceInput, ts string) (int64, error) {
	mac := strings.ToLower(strings.TrimSpace(in.Key.MAC))
	ip := strings.TrimSpace(in.Key.IP)
	ip6 := normalizeIP6(in.IP6)
	if mac == "" && ip == "" && ip6 == "" {
		return 0, errors.New("device has neither mac nor ip")
	}
	if in.Source == "" {
		return 0, errors.New("device has no source")
	}
	// Names and descriptions come from the network, so a third party controls them.
	in.Hostname, in.Vendor, in.Description = cleanText(in.Hostname), cleanText(in.Vendor), cleanText(in.Description)
	in.OSGuess = cleanText(in.OSGuess)
	if utf8.RuneCountInString(in.OSGuess) > maxOSGuessRunes {
		in.OSGuess = string([]rune(in.OSGuess)[:maxOSGuessRunes])
	}
	kind := string(in.Kind)
	if kind == "" {
		kind = string(model.KindUnknown)
	}

	cur, found, err := findDevice6(ctx, q, mac, ip, ip6)
	if err != nil {
		return 0, err
	}
	if !found {
		if ip6 != "" {
			if err := q.ClearIP6Elsewhere(ctx, dbgen.ClearIP6ElsewhereParams{Ip6: ip6, ID: 0}); err != nil {
				return 0, fmt.Errorf("move address %s: %w", ip6, err)
			}
		}
		id, err := q.InsertDevice(ctx, dbgen.InsertDeviceParams{
			Mac: mac, Ip: ip, Ip6: ip6, Hostname: in.Hostname, Vendor: in.Vendor, Kind: kind,
			Description: in.Description, OsGuess: in.OSGuess, Source: in.Source, FirstSeenAt: ts, LastSeenAt: ts,
		})
		if err != nil {
			return 0, fmt.Errorf("insert device: %w", err)
		}
		if err := writeVerdict(ctx, q, id, in, model.DeviceKind(kind), true); err != nil {
			return 0, err
		}
		return id, nil
	}

	if kind == string(model.KindUnknown) || cur.KindLocked != 0 {
		kind = cur.Kind // an unknown kind never replaces a known one, a person's choice stays
	}
	hostname := firstNonEmpty(in.Hostname, cur.Hostname)
	if in.Source == "mdns" || in.Source == "dhcp" {
		// A name from mDNS only fills an empty hostname, it never replaces a known one.
		hostname = firstNonEmpty(cur.Hostname, in.Hostname)
	}
	// A device found by an alias keeps its own MAC and addresses: what the scan saw is what
	// a merged device used to have, and taking it over would make the next scan miss.
	byAlias := (mac != "" && cur.Mac != "" && cur.Mac != mac) ||
		(mac == "" && ip != "" && cur.Ip != "" && cur.Ip != ip)
	if byAlias {
		mac, ip, ip6 = "", "", ""
	}
	if ip6 != "" {
		// An address that moved to this device is no longer on the one that had it.
		if err := q.ClearIP6Elsewhere(ctx, dbgen.ClearIP6ElsewhereParams{Ip6: ip6, ID: cur.ID}); err != nil {
			return 0, fmt.Errorf("move address %s: %w", ip6, err)
		}
	}
	err = q.UpdateDeviceFromScan(ctx, dbgen.UpdateDeviceFromScanParams{
		Mac:         firstNonEmpty(mac, cur.Mac),
		Ip:          firstNonEmpty(ip, cur.Ip),
		Ip6:         firstNonEmpty(ip6, cur.Ip6),
		Hostname:    hostname,
		Vendor:      firstNonEmpty(in.Vendor, cur.Vendor),
		Kind:        kind,
		Source:      betterSource(cur.Source, in.Source),
		Description: firstNonEmpty(in.Description, cur.Description),
		OsGuess:     firstNonEmpty(in.OSGuess, cur.OsGuess),
		LastSeenAt:  ts,
		ID:          cur.ID,
	})
	if err != nil {
		return 0, fmt.Errorf("update device %d: %w", cur.ID, err)
	}
	if cur.KindLocked == 0 {
		if err := writeVerdict(ctx, q, cur.ID, in, model.DeviceKind(cur.Kind), false); err != nil {
			return 0, err
		}
	}
	return cur.ID, nil
}

// writeVerdict stores why the classifier chose the kind. A kind that arrived with the input
// replaces the score and the reasons of the one before. An unknown kind only writes its
// candidates, and only while the device has no kind: a known kind keeps its reasons.
func writeVerdict(ctx context.Context, q *dbgen.Queries, id int64, in model.DeviceInput, stored model.DeviceKind, inserted bool) error {
	known := in.Kind != "" && in.Kind != model.KindUnknown
	candidates := !known && len(in.KindReasons) > 0 && (stored == "" || stored == model.KindUnknown)
	if !known && !candidates {
		return nil
	}
	if inserted && in.KindScore == 0 && len(in.KindReasons) == 0 {
		return nil // the columns already hold the defaults
	}
	score := max(0, min(in.KindScore, 100))
	if candidates {
		score = 0
	}
	err := q.SetKindVerdict(ctx, dbgen.SetKindVerdictParams{KindScore: int64(score), KindReasons: encodeReasons(in.KindReasons), ID: id})
	if err != nil {
		return fmt.Errorf("store the reasons for the kind of device %d: %w", id, err)
	}
	return nil
}

// findDevice looks a device up by MAC, then among records without a MAC by IP.
// An input without a MAC falls back to any record with that IP.
func findDevice(ctx context.Context, q *dbgen.Queries, mac, ip string) (dbgen.Device, bool, error) {
	return findDevice6(ctx, q, mac, ip, "")
}

// findDevice6 is findDevice that also knows the IPv6 address: a device with neither a MAC
// nor an IPv4 address is found by it.
func findDevice6(ctx context.Context, q *dbgen.Queries, mac, ip, ip6 string) (dbgen.Device, bool, error) {
	lookups := []func() (dbgen.Device, error){}
	if mac != "" {
		lookups = append(lookups, func() (dbgen.Device, error) { return q.GetDeviceByMAC(ctx, mac) })
	}
	if ip != "" {
		lookups = append(lookups, func() (dbgen.Device, error) { return q.GetDeviceByIPWithoutMAC(ctx, ip) })
		if mac == "" {
			lookups = append(lookups, func() (dbgen.Device, error) { return q.GetDeviceByIP(ctx, ip) })
		}
	}
	if ip6 != "" && mac == "" && ip == "" {
		lookups = append(lookups, func() (dbgen.Device, error) { return q.GetDeviceByIP6(ctx, ip6) })
	}
	for _, lookup := range lookups {
		d, err := lookup()
		if err == nil {
			return d, true, nil
		}
		if !errors.Is(err, sql.ErrNoRows) {
			return dbgen.Device{}, false, fmt.Errorf("find device: %w", err)
		}
	}
	// Last of all, what a merged device used to be called: its MAC and addresses now belong
	// to the device it was merged into.
	for _, alias := range []string{mac, ip, ip6} {
		if alias == "" {
			continue
		}
		id, err := q.GetDeviceAlias(ctx, alias)
		if errors.Is(err, sql.ErrNoRows) {
			continue
		}
		if err != nil {
			return dbgen.Device{}, false, fmt.Errorf("find device by alias: %w", err)
		}
		d, err := q.GetDeviceByID(ctx, id)
		if err != nil {
			return dbgen.Device{}, false, fmt.Errorf("find device by alias: %w", err)
		}
		return d, true, nil
	}
	return dbgen.Device{}, false, nil
}

// maxTextRunes is the longest text taken from the network (section 9.5 of the spec).
const maxTextRunes = 255

// cleanText removes control characters, trims the ends and cuts s to maxTextRunes characters.
func cleanText(s string) string {
	s = strings.TrimSpace(strings.Map(func(r rune) rune {
		if model.UnsafeRune(r) {
			return -1
		}
		return r
	}, s))
	if utf8.RuneCountInString(s) <= maxTextRunes {
		return s
	}
	return string([]rune(s)[:maxTextRunes])
}

// maxBannerRunes is the longest service banner that is stored.
const maxBannerRunes = 200

// maxOSGuessRunes is the longest operating system guess that is stored.
const maxOSGuessRunes = 100

// cleanBanner cleans a banner like any other text from the network and cuts it shorter.
func cleanBanner(s string) string {
	s = cleanText(s)
	if utf8.RuneCountInString(s) <= maxBannerRunes {
		return s
	}
	return string([]rune(s)[:maxBannerRunes])
}

func firstNonEmpty(preferred, fallback string) string {
	if preferred != "" {
		return preferred
	}
	return fallback
}

// sourceRank orders the sources of a device: a person beats ssh, ssh beats snmp, snmp
// beats arp and probe (section 5.2 of the spec). Unknown sources rank lowest.
func sourceRank(source string) int {
	switch source {
	case "manual":
		return 4
	case "ssh":
		return 3
	case "snmp":
		return 2
	case "arp", "probe":
		return 1
	case "ndp", "dhcp":
		return 1
	}
	return 0
}

// betterSource keeps the source with the higher rank, the current one on a tie.
func betterSource(cur, in string) string {
	if sourceRank(in) > sourceRank(cur) {
		return in
	}
	return cur
}

// applyInterfaces replaces the interfaces of every device that reported some. A device
// that reported none keeps what it had, so a failed SNMP read does not empty the panel.
func applyInterfaces(ctx context.Context, q *dbgen.Queries, in []model.InterfaceInput) error {
	type ifKey struct{ name, ip string }
	var order []int64
	groups := map[int64][]model.InterfaceInput{}
	for _, i := range in {
		dev, found, err := findDevice(ctx, q, strings.ToLower(strings.TrimSpace(i.Device.MAC)), strings.TrimSpace(i.Device.IP))
		if err != nil {
			return err
		}
		if !found {
			continue
		}
		if _, ok := groups[dev.ID]; !ok {
			order = append(order, dev.ID)
		}
		groups[dev.ID] = append(groups[dev.ID], i)
	}
	for _, id := range order {
		if err := q.DeleteDeviceInterfaces(ctx, id); err != nil {
			return fmt.Errorf("replace interfaces of device %d: %w", id, err)
		}
		done := map[ifKey]struct{}{}
		for _, i := range groups[id] {
			name := cleanText(i.Name)
			if name == "" {
				continue
			}
			ip := strings.TrimSpace(i.IP)
			if _, dup := done[ifKey{name, ip}]; dup {
				continue
			}
			done[ifKey{name, ip}] = struct{}{}
			up := int64(0)
			if i.Up {
				up = 1
			}
			err := q.InsertInterface(ctx, dbgen.InsertInterfaceParams{
				DeviceID: id, Name: name, Mac: strings.ToLower(strings.TrimSpace(i.MAC)), Ip: ip, Up: up,
			})
			if err != nil {
				return fmt.Errorf("insert interface of device %d: %w", id, err)
			}
		}
	}
	return nil
}

// applyLinks stores the links a scan found and removes the lldp links that disappeared.
//
// A link is one row: the pair is kept in id order, so the same cable reported from both
// ends is one link. A link drawn by a person keeps its source. Only links that touch a
// device whose LLDP table was read in this scan can disappear, a device that did not
// answer never loses its links.
func applyLinks(ctx context.Context, q *dbgen.Queries, r collector.Result, ts string) error {
	seen := map[int64]struct{}{}
	for _, l := range r.Links {
		a, okA, err := findDevice(ctx, q, strings.ToLower(strings.TrimSpace(l.A.MAC)), strings.TrimSpace(l.A.IP))
		if err != nil {
			return err
		}
		b, okB, err := findDevice(ctx, q, strings.ToLower(strings.TrimSpace(l.B.MAC)), strings.TrimSpace(l.B.IP))
		if err != nil {
			return err
		}
		if !okA || !okB || a.ID == b.ID {
			continue
		}
		aID, bID, aPort, bPort := a.ID, b.ID, cleanText(l.APort), cleanText(l.BPort)
		if aID > bID {
			aID, bID, aPort, bPort = bID, aID, bPort, aPort
		}
		cur, err := q.GetLinkByKey(ctx, dbgen.GetLinkByKeyParams{ADeviceID: aID, APort: aPort, BDeviceID: bID, BPort: bPort})
		switch {
		case err == nil:
			if err := q.TouchLink(ctx, dbgen.TouchLinkParams{LastSeenAt: ts, ID: cur.ID}); err != nil {
				return fmt.Errorf("touch link %d: %w", cur.ID, err)
			}
			seen[cur.ID] = struct{}{}
		case errors.Is(err, sql.ErrNoRows):
			row, err := q.InsertLink(ctx, dbgen.InsertLinkParams{
				ADeviceID: aID, APort: aPort, BDeviceID: bID, BPort: bPort, Source: l.Source, LastSeenAt: ts,
			})
			if err != nil {
				return fmt.Errorf("insert link: %w", err)
			}
			seen[row.ID] = struct{}{}
		default:
			return fmt.Errorf("find link: %w", err)
		}
	}

	// A link can only vanish when the device that would have reported it was asked: the
	// ends of an lldp link are asked over LLDP, the ends of an fdb link over their FDB.
	polled := map[string]map[int64]struct{}{"lldp": {}, "fdb": {}}
	for source, keys := range map[string][]model.DeviceKey{"lldp": r.LinksPolled, "fdb": r.FDBPolled} {
		for _, k := range keys {
			d, found, err := findDevice(ctx, q, strings.ToLower(strings.TrimSpace(k.MAC)), strings.TrimSpace(k.IP))
			if err != nil {
				return err
			}
			if found {
				polled[source][d.ID] = struct{}{}
			}
		}
	}
	if len(polled["lldp"]) == 0 && len(polled["fdb"]) == 0 {
		return nil
	}
	all, err := q.ListLinks(ctx)
	if err != nil {
		return fmt.Errorf("list links: %w", err)
	}
	for _, l := range all {
		set, ok := polled[l.Source]
		if !ok {
			continue // manual links stay
		}
		if _, ok := seen[l.ID]; ok {
			continue
		}
		_, a := set[l.ADeviceID]
		_, b := set[l.BDeviceID]
		if !a && !b {
			continue
		}
		if _, err := q.DeleteLink(ctx, l.ID); err != nil {
			return fmt.Errorf("delete link %d: %w", l.ID, err)
		}
	}
	return nil
}

// applyServices stores the open ports a scan found. A device whose ports were scanned
// loses the services that did not answer this time, a device that was not scanned keeps
// what it had.
func applyServices(ctx context.Context, q *dbgen.Queries, r collector.Result, ts string) error {
	resolve := func(k model.DeviceKey) (int64, bool, error) {
		d, found, err := findDevice(ctx, q, strings.ToLower(strings.TrimSpace(k.MAC)), strings.TrimSpace(k.IP))
		return d.ID, found, err
	}
	for _, in := range r.Services {
		proto := strings.ToLower(strings.TrimSpace(in.Proto))
		if in.Port < 1 || in.Port > 65535 || (proto != "tcp" && proto != "udp") {
			continue
		}
		id, found, err := resolve(in.Device)
		if err != nil {
			return err
		}
		if !found {
			continue
		}
		name, banner := cleanText(in.Name), cleanBanner(in.Banner)
		svcIP := normalizeIP6(in.IP)
		cur, err := q.GetServiceByKey(ctx, dbgen.GetServiceByKeyParams{DeviceID: id, Ip: svcIP, Port: int64(in.Port), Proto: proto})
		serviceID := cur.ID
		switch {
		case err == nil:
			if err := q.TouchService(ctx, dbgen.TouchServiceParams{Name: name, Banner: banner, LastSeenAt: ts, ID: cur.ID}); err != nil {
				return fmt.Errorf("touch service %d: %w", cur.ID, err)
			}
		case errors.Is(err, sql.ErrNoRows):
			err := q.InsertService(ctx, dbgen.InsertServiceParams{
				DeviceID: id, Ip: svcIP, Port: int64(in.Port), Proto: proto, Name: name, Banner: banner, FirstSeenAt: ts, LastSeenAt: ts,
			})
			if err != nil {
				return fmt.Errorf("insert service: %w", err)
			}
			added, err := q.GetServiceByKey(ctx, dbgen.GetServiceByKeyParams{DeviceID: id, Ip: svcIP, Port: int64(in.Port), Proto: proto})
			if err != nil {
				return fmt.Errorf("find new service: %w", err)
			}
			serviceID = added.ID
		default:
			return fmt.Errorf("find service: %w", err)
		}
		if params, ok := cleanTLS(in.TLS); ok {
			params.ID = serviceID
			if err := q.SetServiceTLS(ctx, params); err != nil {
				return fmt.Errorf("store certificate of service %d: %w", serviceID, err)
			}
		}
	}
	for _, k := range r.ServicesPolled {
		id, found, err := resolve(k)
		if err != nil {
			return err
		}
		if !found {
			continue
		}
		if err := q.DeleteDeviceServicesBefore(ctx, dbgen.DeleteDeviceServicesBeforeParams{DeviceID: id, LastSeenAt: ts}); err != nil {
			return fmt.Errorf("delete closed services of device %d: %w", id, err)
		}
	}
	return nil
}

// normalizeIP6 returns the canonical form of an IPv6 address, or "" for anything else: an
// IPv4 address, an IPv4-mapped one, a bare zone, or text that is not an address. The zone of
// a link local address (fe80::1%eth0) is dropped, because it names the interface of the
// scanning host and means nothing anywhere else.
func normalizeIP6(s string) string {
	a, err := netip.ParseAddr(strings.TrimSpace(s))
	if err != nil || !a.Is6() || a.Is4In6() {
		return ""
	}
	return a.WithZone("").String()
}
