// Package handler menyusun HTTP route dan halaman admin.
package handler

import (
	"fmt"
	"net"
	"net/http"
	"os"
	"runtime"
	"strings"
	"sync"
	"time"

	"sunnysmile/internal/config"
	"sunnysmile/internal/middleware"
	"sunnysmile/internal/repo"
	"sunnysmile/internal/service"
	"sunnysmile/internal/sse"
	"sunnysmile/web"
)

type App struct {
	cfg       config.Config
	store     *repo.Store
	svc       *service.Service
	hub       *sse.Hub
	render    *renderer
	attempts  *limiter
	startedAt time.Time
}

func New(cfg config.Config, store *repo.Store, svc *service.Service, hub *sse.Hub) (*App, error) {
	r, err := newRenderer(web.Templates())
	if err != nil {
		return nil, err
	}
	return &App{
		cfg:       cfg,
		store:     store,
		svc:       svc,
		hub:       hub,
		render:    r,
		attempts:  newLimiter(5, time.Minute),
		startedAt: time.Now(),
	}, nil
}

func (a *App) Routes() http.Handler {
	admin := middleware.RequireAdmin(a.store)
	device := middleware.DeviceKey(a.cfg.DeviceKey, a.cfg.DeviceKeyLegacy)

	mux := http.NewServeMux()
	mux.Handle("GET /static/", http.StripPrefix("/static/", http.FileServer(http.FS(web.Static()))))
	mux.HandleFunc("GET /healthz", a.health)
	mux.HandleFunc("GET /health", a.health) // alias firmware lama
	mux.HandleFunc("GET /api/public/status", a.publicStatus)
	mux.HandleFunc("GET /", a.root)
	mux.HandleFunc("GET /login", a.loginPage)
	mux.HandleFunc("POST /login", a.login)
	mux.Handle("POST /logout", admin(http.HandlerFunc(a.logout)))

	// Endpoint firmware (kompatibel penuh dengan ESP32 yang sudah berjalan).
	mux.Handle("POST /scan", device(http.HandlerFunc(a.scan)))
	mux.Handle("POST /api/scan", device(http.HandlerFunc(a.scan)))
	// Firmware lama mengirim enroll tanpa secret (hanya X-Device-Id) — tetap diterima.
	mux.HandleFunc("POST /enroll", a.enroll)
	mux.Handle("GET /enroll/pending", admin(http.HandlerFunc(a.enrollPending)))
	mux.HandleFunc("GET /device/{id}/mode", a.deviceModeGet)
	mux.HandleFunc("POST /device/{id}/mode", a.deviceModeSet)
	mux.HandleFunc("POST /device/{id}/direction", a.deviceDirectionSet)
	mux.HandleFunc("POST /api/public/direction", a.publicDirection)

	// SSE dashboard & mode register (hanya admin).
	mux.Handle("GET /api/events", admin(http.HandlerFunc(a.eventsStream)))
	mux.Handle("GET /api/register/stream", admin(http.HandlerFunc(a.registerStream)))
	mux.Handle("GET /api/register/pending", admin(http.HandlerFunc(a.registerPending)))

	// Halaman admin.
	mux.Handle("GET /admin", admin(http.HandlerFunc(a.dashboard)))
	mux.Handle("GET /admin/staff", admin(http.HandlerFunc(a.staffPage)))
	mux.Handle("GET /admin/staff/{id}", admin(http.HandlerFunc(a.staffDetail)))
	mux.Handle("POST /admin/staff/save", admin(http.HandlerFunc(a.staffSave)))
	mux.Handle("POST /admin/staff/delete", admin(http.HandlerFunc(a.staffDelete)))
	mux.Handle("POST /admin/staff/{id}/card", admin(http.HandlerFunc(a.staffAssignCard)))
	mux.Handle("GET /admin/attendance", admin(http.HandlerFunc(a.attendancePage)))
	mux.Handle("POST /admin/attendance/save", admin(http.HandlerFunc(a.attendanceSave)))
	mux.Handle("POST /admin/attendance/delete", admin(http.HandlerFunc(a.attendanceDelete)))
	mux.Handle("GET /admin/settings", admin(http.HandlerFunc(a.settingsPage)))
	mux.Handle("POST /admin/settings", admin(http.HandlerFunc(a.settingsSave)))
	mux.Handle("GET /admin/report", admin(http.HandlerFunc(a.reportPage)))
	mux.Handle("GET /admin/report.csv", admin(http.HandlerFunc(a.reportCSV)))
	mux.Handle("GET /admin/report.xlsx", admin(http.HandlerFunc(a.reportXLSX)))
	mux.Handle("POST /admin/report/delete", admin(http.HandlerFunc(a.reportDelete)))

	// Fase A: keamanan akun.
	mux.Handle("GET /admin/security", admin(http.HandlerFunc(a.securityPage)))
	mux.Handle("POST /admin/security/password", admin(http.HandlerFunc(a.securityPassword)))
	mux.Handle("POST /admin/security/profile", admin(http.HandlerFunc(a.securityProfile)))
	mux.Handle("POST /admin/security/sessions/{id}/revoke", admin(http.HandlerFunc(a.securityRevokeSession)))
	mux.Handle("POST /admin/security/sessions/revoke-others", admin(http.HandlerFunc(a.securityRevokeOthers)))

	// Karyawan & kartu RFID digabung di /admin/staff.
	mux.HandleFunc("GET /admin/cards", func(w http.ResponseWriter, r *http.Request) {
		http.Redirect(w, r, "/admin/staff", http.StatusMovedPermanently)
	})
	mux.Handle("POST /admin/staff/pending/dismiss", admin(http.HandlerFunc(a.staffPendingDismiss)))

	// Perangkat.
	mux.Handle("GET /admin/devices", admin(http.HandlerFunc(a.devicesPage)))
	mux.Handle("POST /admin/devices/save", admin(http.HandlerFunc(a.devicesSave)))
	mux.Handle("POST /admin/devices/mode", admin(http.HandlerFunc(a.devicesMode)))
	mux.Handle("POST /admin/mode", admin(http.HandlerFunc(a.dashboardMode)))

	// Jadwal & hari libur.
	mux.Handle("GET /admin/schedule", admin(http.HandlerFunc(a.schedulePage)))
	mux.Handle("POST /admin/schedule/save", admin(http.HandlerFunc(a.scheduleSave)))
	mux.Handle("POST /admin/schedule/delete", admin(http.HandlerFunc(a.scheduleDelete)))
	mux.Handle("GET /admin/holidays", admin(http.HandlerFunc(a.holidaysPage)))
	mux.Handle("POST /admin/holidays/save", admin(http.HandlerFunc(a.holidaysSave)))
	mux.Handle("POST /admin/holidays/delete", admin(http.HandlerFunc(a.holidaysDelete)))

	// Audit & status sistem.
	mux.Handle("GET /admin/audit", admin(http.HandlerFunc(a.auditPage)))
	mux.Handle("GET /admin/system", admin(http.HandlerFunc(a.systemPage)))

	return middleware.CheckOrigin(middleware.SecureHeaders(mux))
}

func (a *App) today() string {
	return time.Now().In(a.cfg.Loc).Format("2006-01-02")
}

func (a *App) base(r *http.Request, title, active string) map[string]any {
	data := map[string]any{
		"Title":        title,
		"Active":       active,
		"Section":      sectionFor(active),
		"Admin":        "",
		"AdminRole":    "",
		"AdminInitial": "",
		"Flash":        "",
		"FlashKind":    "ok",
	}
	if admin := middleware.AdminFrom(r); admin != nil {
		display := admin.DisplayName
		if display == "" {
			display = admin.Username
		}
		data["Admin"] = display
		data["AdminUsername"] = admin.Username
		data["AdminRole"] = admin.Role
		data["AdminInitial"] = initialOf(display)
	}
	if msg := r.URL.Query().Get("msg"); msg != "" {
		data["Flash"] = msg
	}
	if msg := r.URL.Query().Get("err"); msg != "" {
		data["Flash"] = msg
		data["FlashKind"] = "err"
	}
	return data
}

func (a *App) placeholderPage(w http.ResponseWriter, r *http.Request, title, active, phase string) {
	data := a.base(r, title, active)
	data["Phase"] = phase
	data["Message"] = "Modul ini disiapkan pada " + phase + "."
	a.render.page(w, "placeholder", data)
}

func (a *App) root(w http.ResponseWriter, r *http.Request) {
	// Landing publik 200 — handshake firmware lama GET / tetap berhasil.
	a.landingPage(w, r)
}

func (a *App) health(w http.ResponseWriter, _ *http.Request) {
	data := map[string]any{
		"ok":      true,
		"service": "sunnysmile-go",
		"time":    time.Now().In(a.cfg.Loc).Format(time.RFC3339),
	}
	if os.Getenv("DEBUG_MEM") == "1" {
		var m runtime.MemStats
		runtime.ReadMemStats(&m)
		data["heap_alloc_mb"] = m.HeapAlloc >> 20
		data["heap_sys_mb"] = m.HeapSys >> 20
		data["heap_idle_mb"] = m.HeapIdle >> 20
		data["heap_inuse_mb"] = m.HeapInuse >> 20
		data["sys_mb"] = m.Sys >> 20
		data["num_gc"] = m.NumGC
	}
	writeJSON(w, http.StatusOK, data)
}

func writeJSON(w http.ResponseWriter, status int, v any) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = fmt.Fprintf(w, "%s", mustJSON(v))
}

// ── Rate limit login sederhana (per alamat IP, jendela 1 menit) ──
type limiter struct {
	mu     sync.Mutex
	max    int
	window time.Duration
	hits   map[string][]time.Time
}

func newLimiter(max int, window time.Duration) *limiter {
	return &limiter{max: max, window: window, hits: make(map[string][]time.Time)}
}

func (l *limiter) allow(key string) bool {
	l.mu.Lock()
	defer l.mu.Unlock()

	now := time.Now()
	kept := l.hits[key][:0]
	for _, t := range l.hits[key] {
		if now.Sub(t) < l.window {
			kept = append(kept, t)
		}
	}
	l.hits[key] = append(kept, now)
	return len(l.hits[key]) <= l.max
}

func (l *limiter) reset(key string) {
	l.mu.Lock()
	delete(l.hits, key)
	l.mu.Unlock()
}

func remoteHost(r *http.Request) string {
	host, _, err := net.SplitHostPort(r.RemoteAddr)
	if err != nil {
		host = r.RemoteAddr
	}
	// Hanya percaya X-Forwarded-For bila request datang dari reverse proxy lokal (Caddy).
	if host == "127.0.0.1" || host == "::1" {
		if xff := r.Header.Get("X-Forwarded-For"); xff != "" {
			if first := strings.TrimSpace(strings.Split(xff, ",")[0]); first != "" {
				return first
			}
		}
	}
	return host
}
