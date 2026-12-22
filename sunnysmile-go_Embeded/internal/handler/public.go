package handler

import (
	"context"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"sunnysmile/internal/domain"
	"sunnysmile/internal/middleware"
)

type publicSnapshot struct {
	Settings  domain.Settings
	Device    *domain.Device
	Online    bool
	TodayTaps int
	LastTap   *domain.PublicTap
	Now       time.Time
	Open      bool
}

func (a *App) buildPublicSnapshot(ctx context.Context) (publicSnapshot, error) {
	settings, err := a.store.GetSettings(ctx)
	if err != nil {
		return publicSnapshot{}, err
	}

	devices, err := a.store.ListDevices(ctx)
	if err != nil {
		return publicSnapshot{}, err
	}
	var device *domain.Device
	for i := range devices {
		if devices[i].Active {
			device = &devices[i]
			break
		}
	}
	if device == nil && len(devices) > 0 {
		device = &devices[0]
	}

	online := false
	if device != nil && device.LastSeen != nil {
		online = time.Since(*device.LastSeen) < 30*time.Second
		if time.Until(*device.LastSeen) > 0 {
			online = true
		}
	}

	today := a.today()
	count, lastTap, err := a.store.TodayTapStats(ctx, today)
	if err != nil {
		return publicSnapshot{}, err
	}

	now := time.Now().In(a.cfg.Loc)
	open := false
	if masuk, err := parseClock(settings.JamMasuk); err == nil {
		if pulang, err := parseClock(settings.JamPulang); err == nil {
			minutes := now.Hour()*60 + now.Minute()
			open = minutes >= masuk && minutes < pulang
		}
	}

	return publicSnapshot{
		Settings: settings, Device: device, Online: online,
		TodayTaps: count, LastTap: lastTap, Now: now, Open: open,
	}, nil
}

func parseClock(hhmm string) (int, error) {
	t, err := time.Parse("15:04", hhmm)
	if err != nil {
		return 0, err
	}
	return t.Hour()*60 + t.Minute(), nil
}

func (a *App) landingPage(w http.ResponseWriter, r *http.Request) {
	snap, err := a.buildPublicSnapshot(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat status", http.StatusInternalServerError)
		return
	}

	data := map[string]any{
		"Title":         snap.Settings.ClinicName,
		"ClinicName":    snap.Settings.ClinicName,
		"Welcome":       snap.Settings.PublicWelcome,
		"Tagline":       snap.Settings.PublicTagline,
		"Note":          snap.Settings.PublicNote,
		"ShowName":      snap.Settings.PublicShowName,
		"JamMasuk":      snap.Settings.JamMasuk,
		"JamPulang":     snap.Settings.JamPulang,
		"Now":           snap.Now,
		"Open":          snap.Open,
		"Device":        snap.Device,
		"Online":        snap.Online,
		"TodayTaps":     snap.TodayTaps,
		"LastTap":       snap.LastTap,
		"Kiosk":         r.URL.Query().Get("kiosk") == "1",
		"AdminLoggedIn": middleware.HeaderAdmin(a.store, r) != nil,
	}
	a.render.landingPage(w, data)
}

func (a *App) publicStatus(w http.ResponseWriter, r *http.Request) {
	snap, err := a.buildPublicSnapshot(r.Context())
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"error": "gagal memuat status",
		})
		return
	}

	var device any
	if snap.Device != nil {
		lastSeen := ""
		if snap.Device.LastSeen != nil {
			lastSeen = snap.Device.LastSeen.In(a.cfg.Loc).Format(time.RFC3339)
		}
		device = map[string]any{
			"id":        snap.Device.ID,
			"name":      snap.Device.Name,
			"location":  snap.Device.Location,
			"mode":      snap.Device.Mode,
			"direction": snap.Device.Direction,
			"online":    snap.Online,
			"last_seen": lastSeen,
		}
	}

	var lastTap any
	if snap.LastTap != nil {
		item := map[string]any{
			"at":   snap.LastTap.At.In(a.cfg.Loc).Format(time.RFC3339),
			"time": snap.LastTap.At.In(a.cfg.Loc).Format("15:04"),
		}
		if snap.Settings.PublicShowName {
			item["name"] = snap.LastTap.Name
			item["position"] = snap.LastTap.Position
		}
		lastTap = item
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"device": device,
		"clinic": map[string]any{
			"name":       snap.Settings.ClinicName,
			"welcome":    snap.Settings.PublicWelcome,
			"tagline":    snap.Settings.PublicTagline,
			"note":       snap.Settings.PublicNote,
			"open":       snap.Open,
			"jam_masuk":  snap.Settings.JamMasuk,
			"jam_pulang": snap.Settings.JamPulang,
			"now":        snap.Now.Format(time.RFC3339),
			"show_name":  snap.Settings.PublicShowName,
		},
		"today_taps": snap.TodayTaps,
		"last_tap":   lastTap,
	})
}

// publicDirection mengubah arah absensi dari landing (khusus absen).
func (a *App) publicDirection(w http.ResponseWriter, r *http.Request) {
	var body struct {
		DeviceID  string `json:"device_id"`
		Direction string `json:"direction"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "body tidak valid"})
		return
	}
	direction := strings.ToLower(strings.TrimSpace(body.Direction))
	deviceID := strings.TrimSpace(body.DeviceID)
	if deviceID == "" || (direction != "masuk" && direction != "pulang") {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "device/direction tidak valid"})
		return
	}

	device, err := a.store.GetDevice(r.Context(), deviceID)
	if err != nil || device == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "device tidak ditemukan"})
		return
	}
	if device.Mode != "absen" {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "mode harus absen"})
		return
	}
	if err := a.store.SetDeviceDirection(r.Context(), deviceID, direction); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "gagal simpan arah"})
		return
	}
	a.hub.PublishEvent("device", map[string]any{
		"device_id": deviceID, "mode": device.Mode, "direction": direction,
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "device_id": deviceID, "mode": device.Mode, "direction": direction,
	})
}
