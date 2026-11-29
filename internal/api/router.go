// Package api serves the HTTP API and the embedded web interface.
package api

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/netip"
	"path"
	"strings"
	"sync"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/FlexEbat/Netscribe/internal/auth"
	"github.com/FlexEbat/Netscribe/internal/collector"
	"github.com/FlexEbat/Netscribe/internal/events"
	"github.com/FlexEbat/Netscribe/internal/health"
	"github.com/FlexEbat/Netscribe/internal/model"
	"github.com/FlexEbat/Netscribe/internal/render"
	"github.com/FlexEbat/Netscribe/internal/store"
	"github.com/FlexEbat/Netscribe/internal/totp"
	"github.com/FlexEbat/Netscribe/internal/update"
)

const (
	// permPublic marks a route that needs no sign-in.
	permPublic model.Permission = "public"
	// permSession marks a route that needs a signed-in user but no particular right.
	permSession model.Permission = "session"
)

// Route is one row of the route table. The table is the only way to register a handler.
type Route struct {
	Method     string
	Path       string
	Permission model.Permission
	Handler    http.HandlerFunc
}

func route(method, path string, perm model.Permission, h http.HandlerFunc) Route {
	return Route{Method: method, Path: path, Permission: perm, Handler: h}
}

// Auditor writes entries of the audit log.
type Auditor interface {
	AddAudit(ctx context.Context, e model.AuditEntry) error
}

// AuditReader reads the audit log. *store.Store implements it.
type AuditReader interface {
	ListAudit(ctx context.Context, f store.AuditFilter) ([]model.AuditEntry, error)
}

// ContainerReader lists the stored containers. *store.Store implements it.
type ContainerReader interface {
	ListContainers(ctx context.Context) ([]model.Container, error)
}

// DockerStatus tells whether the Docker daemon can be read. *collector.Docker
// implements it.
type DockerStatus interface {
	State() collector.DockerState
}

// NmapStatus tells whether nmap is switched on and can be found. *collector.Scanner
// implements it.
type NmapStatus interface {
	NmapState() collector.NmapState
}

// NmapScanner is a Scanner that can also run one scan with nmap switched on. A POST
// /api/scans that asks for nmap needs it. *scanStarter in cmd/netscribe implements it.
type NmapScanner interface {
	Scanner
	StartWithNmap() (model.Scan, error)
}

// ScanCanceller is a Scanner that can stop the scan that runs. Cancel returns
// collector.ErrNotRunning when that scan is not the one that runs.
type ScanCanceller interface {
	Scanner
	Cancel(id int64) error
}

// DeviceIdentifier asks nmap about one device in the background. Identify returns at once:
// model.ErrNotFound for an unknown device, collector.ErrBusy while a scan or another
// identification runs, collector.ErrNmapUnavailable, collector.ErrNoAddress or collector.ErrOutOfScope
// when it cannot start. *deviceIdentifier in cmd/netscribe implements it.
type DeviceIdentifier interface {
	Identify(id int64) error
}

// DeviceWaker sends the Wake on LAN packet of one device. Wake returns collector.ErrNoMAC,
// collector.ErrNoLocalSubnet or collector.ErrPublicBroadcast when it refuses to send.
// *collector.Waker implements it.
type DeviceWaker interface {
	Wake(ctx context.Context, ip, mac string) error
}

// Scanner starts scans. The scanner behind it is told which targets to use.
type Scanner interface {
	// Start records a scan and returns it while it continues in the background.
	// collector.ErrBusy means a scan is already running.
	Start() (model.Scan, error)
}

// Options configures NewRouter.
type Options struct {
	// Static is the built web interface with index.html at its root.
	Static fs.FS
	// Auth checks sign-ins and sessions. Required.
	Auth *auth.Service
	// Audit receives security events. Required.
	Audit Auditor
	// AuditLog serves GET /api/audit. Without it that route is not registered.
	AuditLog AuditReader
	// Repo serves devices and scans. Without it those routes are not registered.
	Repo store.Repo
	// ExportOptions tunes the exports: the Chrome that prints PDFs. It is read on every
	// export, so a reloaded config applies. Nil means the defaults.
	ExportOptions func() render.Options
	// Containers serves GET /api/containers. Without it that route is not registered.
	Containers ContainerReader
	// Identifier serves POST /api/devices/{id}/identify. Without it that route is not registered.
	Identifier DeviceIdentifier
	// Waker serves POST /api/devices/{id}/wake. Without it that route is not registered.
	Waker DeviceWaker
	// Nmap serves GET /api/nmap. Without it that route is not registered.
	Nmap NmapStatus
	// Docker reports whether the daemon can be read. Without it the daemon counts as available.
	Docker DockerStatus
	// Scanner runs scans for POST /api/scans. Without it that route is not registered.
	Scanner Scanner
	// Events feeds GET /api/events. Without it that route is not registered.
	Events *events.Hub
	// TrustedProxies are the addresses whose X-Forwarded-For and X-Forwarded-Proto are believed.
	TrustedProxies []netip.Prefix
	// Logger receives server-side errors. Nil discards them.
	Logger *slog.Logger
	// Now is the clock. Nil means time.Now.
	Now func() time.Time
	// Version is the running version, shown in the corner of the panel. Empty means dev.
	Version string
	// Updates holds what is known about the newest release. Nil means there is no check.
	Updates *update.Checker
	// UpdatesEnabled tells whether the check is switched on in the config. Nil means it is.
	UpdatesEnabled func() bool
	// MFA and Sealer switch on the second factor: both must be set, or neither.
	MFA    MFAStore
	Sealer *totp.Sealer
	// Sessions lists and ends the sessions of the caller. Without it the routes under
	// /api/auth/sessions are not registered.
	Sessions SessionStore
	// OIDC is the single sign-on of the config. Without it the two routes under
	// /api/auth/oidc are not registered and /api/auth/providers answers an empty object.
	OIDC OIDCService
	// Health runs the health checks. Without it the health routes are not registered.
	Health HealthRunner
	// MetricsEnabled tells whether GET /metrics answers. Nil means it does not.
	MetricsEnabled func() bool
	// Backup makes and checks backups. Without it GET /api/backup and POST /api/backup/restore
	// are not registered.
	Backup BackupService
	// TLS reads and makes the self-signed certificate. Without it GET /api/tls and
	// POST /api/tls/self-signed are not registered.
	TLS TLSService
	// Auto serves the automatic update status and its resume route. Without it neither exists.
	Auto AutoUpdates
	// Helper takes the update and restart requests. Without it POST /api/update and
	// POST /api/system/restart are not registered.
	Helper SystemHelper
	// Settings serves GET and PUT /api/settings. Without it those routes are not registered.
	Settings SettingsEditor
	// Notifications serves GET /api/notifications and POST /api/notifications/test. Without
	// it those routes are not registered.
	Notifications Notifications

	// heartbeat is the keep-alive interval of the event streams. Zero means defaultHeartbeat.
	// Only tests set it.
	heartbeat time.Duration
}

type server struct {
	auth       *auth.Service
	audit      Auditor
	repo       store.Repo
	now        func() time.Time
	exportOpts func() render.Options
	containers ContainerReader
	docker     DockerStatus
	nmap       NmapStatus
	identifier DeviceIdentifier
	waker      DeviceWaker
	auditLog   AuditReader
	scanner    Scanner
	hub        *events.Hub
	streams    *streamCounter
	trusted    []netip.Prefix
	log        *slog.Logger
	heartbeat  time.Duration // time between keep-alive comments on an event stream
	limiter    *auth.Limiter // sign-in attempts per client address

	version        string
	updates        *update.Checker
	updatesEnabled func() bool
	helper         SystemHelper
	auto           AutoUpdates
	settings       SettingsEditor
	notifier       Notifications
	backup         BackupService
	tls            TLSService
	tlsMu          sync.Mutex // one certificate is made at a time
	backupMu       sync.Mutex // one backup or restore at a time
	metricsOn      func() bool
	health         HealthRunner
	sessions       SessionStore
	mfa            MFAStore
	oidc           OIDCService
	sealer         *totp.Sealer
	challenges     challenges
	healthMu       sync.Mutex
	healthRan      time.Time
	healthLast     []health.Check
	metricsMu      sync.Mutex
	metricsAt      time.Time
	metricsText    []byte
	settingsMu     sync.Mutex // one change of the config file at a time
	recheckMu      sync.Mutex
	lastRecheck    time.Time
	wakeMu         sync.Mutex
	wakeAt         map[int64]time.Time // device id to the time of its last wake
}

const (
	loginAttemptsPerMinute = 10
)

func (s *server) routes() []Route {
	table := []Route{
		route(http.MethodGet, "/healthz", permPublic, s.healthz),
		route(http.MethodPost, "/api/auth/login", permPublic, s.login),
		route(http.MethodPost, "/api/auth/logout", permSession, s.logout),
		route(http.MethodGet, "/api/auth/me", permSession, s.me),
		route(http.MethodPut, "/api/auth/password", permSession, s.changePassword),
		route(http.MethodGet, "/api/auth/providers", permPublic, s.providers),
		route(http.MethodGet, "/api/version", permSession, s.getVersion),
		route(http.MethodGet, "/api/openapi.json", model.PermTopologyRead, s.getOpenAPI),
	}
	if s.mfa != nil && s.sealer != nil {
		table = append(table,
			route(http.MethodPost, "/api/auth/login/totp", permPublic, s.loginTOTP),
			route(http.MethodGet, "/api/auth/totp", permSession, s.totpStatus),
			route(http.MethodPost, "/api/auth/totp/setup", permSession, s.totpSetup),
			route(http.MethodPost, "/api/auth/totp/enable", permSession, s.totpEnable),
			route(http.MethodDelete, "/api/auth/totp", permSession, s.totpDisable),
			route(http.MethodPost, "/api/users/{id}/totp/reset", model.PermUsersManage, s.totpReset),
		)
	}
	if s.oidc != nil {
		table = append(table,
			route(http.MethodGet, "/api/auth/oidc/login", permPublic, s.oidcLogin),
			route(http.MethodGet, "/api/auth/oidc/callback", permPublic, s.oidcCallback),
		)
	}
	if s.sessions != nil {
		table = append(table,
			route(http.MethodGet, "/api/auth/sessions", permSession, s.listSessions),
			route(http.MethodDelete, "/api/auth/sessions/{id}", permSession, s.revokeSession),
			route(http.MethodDelete, "/api/auth/sessions", permSession, s.revokeOtherSessions),
		)
	}
	table = append(table,
		route(http.MethodGet, "/api/users", model.PermUsersManage, s.listUsers),
		route(http.MethodPost, "/api/users", model.PermUsersManage, s.createUser),
		route(http.MethodPatch, "/api/users/{id}", model.PermUsersManage, s.updateUser),
		route(http.MethodPut, "/api/users/{id}/password", model.PermUsersManage, s.resetPassword),
		route(http.MethodDelete, "/api/users/{id}", model.PermUsersManage, s.deleteUser),
		route(http.MethodGet, "/api/tokens", model.PermTokensManage, s.listTokens),
		route(http.MethodPost, "/api/tokens", model.PermTokensManage, s.createToken),
		route(http.MethodDelete, "/api/tokens/{id}", model.PermTokensManage, s.revokeToken),
	)
	if s.updates != nil {
		table = append(table, route(http.MethodPost, "/api/update/check", model.PermSystemManage, s.recheck))
	}
	if s.auto != nil {
		table = append(table, route(http.MethodPost, "/api/update/auto/resume", model.PermSystemManage, s.resumeAutoUpdates))
	}
	if s.helper != nil {
		table = append(table,
			route(http.MethodPost, "/api/update", model.PermSystemManage, s.startUpdate),
			route(http.MethodPost, "/api/system/restart", model.PermSystemManage, s.restartService),
		)
	}
	if s.health != nil {
		table = append(table,
			route(http.MethodGet, "/api/health", model.PermSystemManage, s.getHealth),
			route(http.MethodPost, "/api/health/run", model.PermSystemManage, s.runHealthNow),
		)
	}
	if s.backup != nil {
		table = append(table,
			route(http.MethodGet, "/api/backup", model.PermSystemManage, s.getBackup),
			route(http.MethodPost, "/api/backup/restore", model.PermSystemManage, s.restoreBackup),
		)
	}
	if s.tls != nil {
		table = append(table,
			route(http.MethodGet, "/api/tls", model.PermSystemManage, s.getTLS),
			route(http.MethodPost, "/api/tls/self-signed", model.PermSystemManage, s.postSelfSigned),
		)
	}
	if s.settings != nil {
		table = append(table,
			route(http.MethodGet, "/api/settings", model.PermSystemManage, s.getSettings),
			route(http.MethodPut, "/api/settings", model.PermSystemManage, s.putSettings),
		)
	}
	if s.notifier != nil {
		table = append(table,
			route(http.MethodGet, "/api/notifications", model.PermSystemManage, s.listNotifications),
			route(http.MethodPost, "/api/notifications/test", model.PermSystemManage, s.testNotification),
		)
	}
	if s.auditLog != nil {
		table = append(table, route(http.MethodGet, "/api/audit", model.PermAuditRead, s.listAudit))
	}
	if s.containers != nil {
		table = append(table, route(http.MethodGet, "/api/containers", model.PermTopologyRead, s.listContainers))
	}
	if s.repo != nil && s.metricsOn != nil {
		table = append(table, route(http.MethodGet, "/metrics", model.PermTopologyRead, s.getMetrics))
	}
	if s.repo != nil {
		table = append(table,
			route(http.MethodGet, "/api/export/{format}", model.PermExportRun, s.export),
			route(http.MethodGet, "/api/changes", model.PermTopologyRead, s.listChanges),
			route(http.MethodGet, "/api/devices", model.PermTopologyRead, s.listDevices),
			route(http.MethodPost, "/api/devices", model.PermDevicesWrite, s.createDevice),
			route(http.MethodGet, "/api/devices/{id}", model.PermTopologyRead, s.getDevice),
			route(http.MethodGet, "/api/devices/{id}/history", model.PermTopologyRead, s.getDeviceHistory),
			route(http.MethodGet, "/api/overview", model.PermTopologyRead, s.getOverview),
			route(http.MethodGet, "/api/groups", model.PermTopologyRead, s.listGroups),
			route(http.MethodGet, "/api/filters", model.PermTopologyRead, s.listFilters),
			route(http.MethodPost, "/api/filters", model.PermTopologyRead, s.createFilter),
			route(http.MethodDelete, "/api/filters/{id}", model.PermTopologyRead, s.deleteFilter),
			route(http.MethodPatch, "/api/devices/{id}", model.PermDevicesWrite, s.updateDevice),
			route(http.MethodPost, "/api/devices/bulk", model.PermDevicesWrite, s.bulkEdit),
			route(http.MethodPost, "/api/devices/import", model.PermDevicesWrite, s.importDevices),
			route(http.MethodPost, "/api/groups", model.PermDevicesWrite, s.createGroup),
			route(http.MethodPatch, "/api/groups/{id}", model.PermDevicesWrite, s.updateGroup),
			route(http.MethodDelete, "/api/groups/{id}", model.PermDevicesWrite, s.deleteGroup),
			route(http.MethodDelete, "/api/devices/{id}", model.PermDevicesWrite, s.deleteDevice),
			route(http.MethodPatch, "/api/links/{id}", model.PermDevicesWrite, s.updateLink),
			route(http.MethodPost, "/api/devices/{id}/merge", model.PermDevicesWrite, s.mergeDevice),
			route(http.MethodPost, "/api/links", model.PermDevicesWrite, s.createLink),
			route(http.MethodDelete, "/api/links/{id}", model.PermDevicesWrite, s.deleteLink),
			route(http.MethodPut, "/api/devices/{id}/position", model.PermDevicesWrite, s.setPosition),
			route(http.MethodGet, "/api/topology", model.PermTopologyRead, s.getTopology),
			route(http.MethodGet, "/api/services", model.PermTopologyRead, s.listServices),
			route(http.MethodGet, "/api/scans", model.PermTopologyRead, s.listScans),
			route(http.MethodGet, "/api/scans/{id}", model.PermTopologyRead, s.getScan),
		)
		if s.scanner != nil {
			table = append(table,
				route(http.MethodPost, "/api/scans", model.PermScansRun, s.startScan),
				route(http.MethodPost, "/api/scans/{id}/cancel", model.PermScansRun, s.cancelScan))
		}
		if s.nmap != nil {
			table = append(table, route(http.MethodGet, "/api/nmap", model.PermScansRun, s.getNmap))
		}
		if s.identifier != nil {
			table = append(table, route(http.MethodPost, "/api/devices/{id}/identify", model.PermScansRun, s.identifyDevice))
		}
		if s.waker != nil {
			table = append(table, route(http.MethodPost, "/api/devices/{id}/wake", model.PermScansRun, s.wakeDevice))
		}
	}
	if s.hub != nil {
		table = append(table, route(http.MethodGet, "/api/events", model.PermTopologyRead, s.streamEvents))
	}
	return table
}

// NewRouter builds the HTTP handler for the whole service.
func NewRouter(opts Options) http.Handler {
	s := newServer(opts)
	return s.handler(opts.Static, s.routes())
}

func newServer(opts Options) *server {
	if opts.Auth == nil || opts.Audit == nil {
		panic("api: Options.Auth and Options.Audit are required")
	}
	now := opts.Now
	if now == nil {
		now = time.Now
	}
	log := opts.Logger
	if log == nil {
		log = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	heartbeat := opts.heartbeat
	if heartbeat <= 0 {
		heartbeat = defaultHeartbeat
	}
	return &server{
		auth:       opts.Auth,
		audit:      opts.Audit,
		repo:       opts.Repo,
		now:        now,
		exportOpts: opts.ExportOptions,
		containers: opts.Containers,
		docker:     opts.Docker,
		nmap:       opts.Nmap,
		identifier: opts.Identifier,
		waker:      opts.Waker,
		auditLog:   opts.AuditLog,
		scanner:    opts.Scanner,
		hub:        opts.Events,
		streams:    newStreamCounter(),
		trusted:    opts.TrustedProxies,
		log:        log,
		heartbeat:  heartbeat,
		limiter:    auth.NewLimiter(loginAttemptsPerMinute, time.Minute, opts.Now),

		version:        versionOrDev(opts.Version),
		updates:        opts.Updates,
		updatesEnabled: opts.UpdatesEnabled,
		helper:         opts.Helper,
		auto:           opts.Auto,
		backup:         opts.Backup,
		tls:            opts.TLS,
		metricsOn:      opts.MetricsEnabled,
		health:         opts.Health,
		sessions:       opts.Sessions,
		mfa:            opts.MFA,
		oidc:           opts.OIDC,
		sealer:         opts.Sealer,
		settings:       opts.Settings,
		notifier:       opts.Notifications,
	}
}

// handler assembles the chain: security headers, body limit, the no-users gate, then
// per route: authentication, CSRF, permission check, handler.
func (s *server) handler(static fs.FS, table []Route) http.Handler {
	r := chi.NewRouter()
	r.Use(s.securityHeaders, limitBody, s.requireUsers)
	s.register(r, table)
	r.NotFound(notFound(static))
	return r
}

// register adds the routes to r and panics on a route without a permission.
// Failing at startup keeps "deny by default" from depending on code review.
func (s *server) register(r chi.Router, table []Route) {
	for _, rt := range table {
		if rt.Permission == "" {
			panic(fmt.Sprintf("api: route %s %s has no permission", rt.Method, rt.Path))
		}
		var h http.Handler = rt.Handler
		if rt.Permission != permPublic {
			h = s.authenticate(s.csrf(s.authorize(rt, h)))
		}
		r.Method(rt.Method, rt.Path, h)
	}
}

func (s *server) healthz(w http.ResponseWriter, r *http.Request) {
	if s.version != "" && localProbe(r) {
		w.Header().Set(update.VersionHeader, s.version) // for the helper, see update.VersionHeader
	}
	w.Header().Set("Content-Type", "text/plain; charset=utf-8")
	_, _ = w.Write([]byte("ok\n")) // a failed write to the client has no recovery
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(v) // a failed write to the client has no recovery
}

func writeError(w http.ResponseWriter, status int, msg string) {
	writeJSON(w, status, map[string]string{"error": msg})
}

// notFound answers unknown API paths with JSON and everything else with the web
// interface, so React Router can resolve client-side routes.
func notFound(static fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if isAPIPath(r.URL.Path) || (r.Method != http.MethodGet && r.Method != http.MethodHead) {
			writeError(w, http.StatusNotFound, "not found")
			return
		}
		// path.Clean on a rooted path removes every ".." segment, and fs.ValidPath
		// refuses anything that could still leave the embedded tree.
		name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
		if name != "" && name != "index.html" && fs.ValidPath(name) {
			if info, err := fs.Stat(static, name); err == nil && !info.IsDir() {
				http.ServeFileFS(w, r, static, name) //nolint:gosec // name is cleaned and checked with fs.ValidPath above
				return
			}
		}
		serveIndex(w, r, static)
	}
}

func isAPIPath(p string) bool { return p == "/api" || strings.HasPrefix(p, "/api/") }

// serveIndex writes index.html without the redirect http.ServeFileFS applies to /index.html URLs.
func serveIndex(w http.ResponseWriter, r *http.Request, static fs.FS) {
	data, err := fs.ReadFile(static, "index.html")
	if err != nil {
		http.Error(w, "web interface is not built: run make build", http.StatusServiceUnavailable)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if r.Method == http.MethodHead {
		return
	}
	_, _ = w.Write(data) // a failed write to the client has no recovery
}

func versionOrDev(v string) string {
	if v = strings.TrimSpace(v); v == "" {
		return "dev"
	}
	return v
}

// localProbe reports whether the request came straight from this host: a loopback address
// and none of the headers a proxy adds.
func localProbe(r *http.Request) bool {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		return false
	}
	ip, err := netip.ParseAddr(host)
	if err != nil || !ip.Unmap().IsLoopback() {
		return false
	}
	for _, h := range []string{"X-Forwarded-For", "X-Forwarded-Host", "X-Real-Ip", "Forwarded", "Via"} {
		if r.Header.Get(h) != "" {
			return false
		}
	}
	return true
}
