package handler

import (
	"log/slog"
	"net/http"
	"net/url"
	"runtime"
	"time"
)

func (a *App) auditPage(w http.ResponseWriter, r *http.Request) {
	logs, err := a.store.ListAudit(r.Context(), 200)
	if err != nil {
		http.Error(w, "gagal memuat audit", http.StatusInternalServerError)
		return
	}
	data := a.base(r, "Audit Log", "audit")
	data["Logs"] = logs
	a.render.page(w, "audit", data)
}

func (a *App) systemPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	start := time.Now()
	pingErr := a.store.Ping(ctx)
	latency := time.Since(start)

	migrations, err := a.store.MigrationVersions(ctx)
	if err != nil {
		slog.Error("sistem: migrasi", "err", err)
	}
	devices, _ := a.store.ListDevices(ctx)
	onlineCount := 0
	for _, d := range devices {
		if d.Active && d.LastSeen != nil && time.Since(*d.LastSeen) < 30*time.Second {
			onlineCount++
		}
	}

	dbLabel := "—"
	if u, err := url.Parse(a.cfg.DatabaseURL); err == nil && u.Host != "" {
		dbLabel = u.Host + u.Path
	}

	data := a.base(r, "Status Sistem", "system")
	data["DBOK"] = pingErr == nil
	data["DBError"] = ""
	if pingErr != nil {
		data["DBError"] = pingErr.Error()
	}
	data["DBLatency"] = latency.Round(time.Millisecond).String()
	data["DBLabel"] = dbLabel
	data["GoVersion"] = runtime.Version()
	data["OS"] = runtime.GOOS + "/" + runtime.GOARCH
	data["Uptime"] = time.Since(a.startedAt).Round(time.Second).String()
	data["Migrations"] = migrations
	data["Devices"] = devices
	data["OnlineDevices"] = onlineCount
	data["PendingCards"] = len(a.hub.Pending())
	data["SessionTTL"] = a.cfg.SessionTTL.String()
	a.render.page(w, "system", data)
}
