package handler

import (
	"log/slog"
	"net/http"
	"strings"

	"sunnysmile/internal/domain"
)

func (a *App) devicesPage(w http.ResponseWriter, r *http.Request) {
	devices, err := a.store.ListDevices(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat perangkat", http.StatusInternalServerError)
		return
	}
	// Polling 5 detik dari app.js hanya meminta tabel perangkat.
	if r.URL.Query().Get("frag") == "rows" {
		a.render.fragment(w, "devices", "rows", map[string]any{"Devices": devices})
		return
	}
	var edit *domain.Device
	if id := strings.TrimSpace(r.URL.Query().Get("edit")); id != "" {
		for i := range devices {
			if devices[i].ID == id {
				d := devices[i]
				edit = &d
				break
			}
		}
	}

	data := a.base(r, "Perangkat", "devices")
	data["Devices"] = devices
	data["EditDevice"] = edit
	a.render.page(w, "devices", data)
}

func (a *App) devicesSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/devices", "err", "Form tidak valid.")
		return
	}
	deviceID := strings.TrimSpace(r.FormValue("device_id"))
	name := strings.TrimSpace(r.FormValue("name"))
	location := strings.TrimSpace(r.FormValue("location"))
	active := r.FormValue("active") != "0"

	if deviceID == "" || len(deviceID) > 64 {
		redirectMsg(w, r, "/admin/devices", "err", "Device ID wajib 1-64 karakter.")
		return
	}
	if name == "" {
		redirectMsg(w, r, "/admin/devices", "err", "Nama perangkat wajib diisi.")
		return
	}
	if err := a.store.UpsertDevice(r.Context(), deviceID, name, location, active); err != nil {
		slog.Error("simpan device", "err", err)
		redirectMsg(w, r, "/admin/devices", "err", "Gagal menyimpan perangkat.")
		return
	}
	a.auditRequest(r, "device.save", "device", deviceID, name+" / "+location)
	redirectMsg(w, r, "/admin/devices", "msg", "Perangkat disimpan.")
}

// Mode switch cepat dari dashboard; alat polling ±1 detik.
func (a *App) dashboardMode(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin", "err", "Form tidak valid.")
		return
	}
	deviceID := strings.TrimSpace(r.FormValue("device_id"))
	mode := strings.ToLower(r.FormValue("mode"))
	if deviceID == "" || (mode != "absen" && mode != "enroll") {
		redirectMsg(w, r, "/admin", "err", "Device/mode tidak valid.")
		return
	}
	if err := a.store.SetDeviceMode(r.Context(), deviceID, mode); err != nil {
		slog.Error("dashboard mode", "err", err)
		redirectMsg(w, r, "/admin", "err", "Gagal mengubah mode.")
		return
	}
	a.auditRequest(r, "device.mode", "device", deviceID, "mode="+mode+" via dashboard")
	a.hub.PublishEvent("device", map[string]any{"device_id": deviceID, "mode": mode})
	redirectMsg(w, r, "/admin", "msg", "Mode "+deviceID+" diubah ke "+mode+". Alat menerapkan dalam ±1 detik.")
}

func (a *App) devicesMode(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/devices", "err", "Form tidak valid.")
		return
	}
	deviceID := strings.TrimSpace(r.FormValue("device_id"))
	mode := strings.ToLower(r.FormValue("mode"))
	if deviceID == "" || (mode != "absen" && mode != "enroll") {
		redirectMsg(w, r, "/admin/devices", "err", "Device/mode tidak valid.")
		return
	}
	if err := a.store.SetDeviceMode(r.Context(), deviceID, mode); err != nil {
		slog.Error("mode device", "err", err)
		redirectMsg(w, r, "/admin/devices", "err", "Gagal mengubah mode.")
		return
	}
	a.auditRequest(r, "device.mode", "device", deviceID, "mode="+mode)
	a.hub.PublishEvent("device", map[string]any{"device_id": deviceID, "mode": mode})
	redirectMsg(w, r, "/admin/devices", "msg", "Mode "+deviceID+" diubah ke "+mode+".")
}
