package handler

import (
	"crypto/subtle"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"sunnysmile/internal/middleware"
	"sunnysmile/internal/service"
	"sunnysmile/internal/sse"
)

// scan menerima payload baru {uid, mode} maupun payload firmware lama
// {uid, arah, waktu, device_id}.
func (a *App) scan(w http.ResponseWriter, r *http.Request) {
	body, ok := decodeScanBody(w, r)
	if !ok {
		return
	}

	uid := service.NormalizeUID(body.UID)
	if len(uid) < 4 || len(uid) > 32 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "uid wajib 4-32 karakter"})
		return
	}
	device := r.Header.Get("X-Device-Id")
	if device == "" {
		device = body.DeviceID
	}

	mode := strings.ToLower(body.Mode)
	if mode == "register" || mode == "enroll" {
		a.store.TouchDeviceSeen(r.Context(), device)
		a.registerCard(w, uid, device)
		return
	}

	in := service.ScanInput{UID: uid, Arah: strings.ToLower(body.Arah), Device: device}
	if body.Waktu != "" {
		if t, err := time.Parse(time.RFC3339, body.Waktu); err == nil {
			in.At = t
		}
	}

	res, err := a.svc.Scan(r.Context(), in)
	if errors.Is(err, service.ErrUnknownCard) {
		writeJSON(w, http.StatusNotFound, map[string]any{
			"error": "kartu belum terdaftar",
			"line1": "Kartu belum",
			"line2": "terdaftar",
		})
		return
	}
	if err != nil {
		slog.Error("scan", "uid", uid, "err", err)
		writeJSON(w, http.StatusInternalServerError, map[string]any{
			"error": "gagal mencatat absensi",
			"line1": "Server error",
			"line2": "Coba lagi",
		})
		return
	}

	a.store.TouchDeviceSeen(r.Context(), device)
	// Arah pulang dari landing/long press bersifat one-shot.
	if device != "" {
		_ = a.store.SetDeviceDirection(r.Context(), device, "masuk")
	}
	a.hub.PublishEvent("tap", map[string]any{
		"uid": uid, "nama": res.Name, "status": res.Status, "kind": res.Kind,
		"line1": res.Line1, "line2": res.Line2, "device_id": device,
		"waktu": res.RecordedAt.In(a.cfg.Loc).Format(time.RFC3339),
	})

	writeJSON(w, http.StatusOK, map[string]any{
		"ok":                 true,
		"line1":              res.Line1,
		"line2":              res.Line2,
		"kind":               res.Kind,
		"nama":               res.Name,
		"name":               res.Name,
		"status":             res.Status,
		"terlambat_menit":    res.Late,
		"pulang_cepat_menit": res.Early,
		"late_minutes":       res.Late,
		"early_minutes":      res.Early,
		"waktu_tercatat":     res.RecordedAt.In(a.cfg.Loc).Format(time.RFC3339),
	})
}

func (a *App) deviceKeyOK(r *http.Request) bool {
	key := r.Header.Get("X-Device-Key")
	if key == "" {
		key = r.Header.Get("X-Device-Secret")
	}
	for _, want := range []string{a.cfg.DeviceKey, a.cfg.DeviceKeyLegacy} {
		if want != "" && subtle.ConstantTimeCompare([]byte(key), []byte(want)) == 1 {
			return true
		}
	}
	return false
}

// enroll adalah endpoint lama firmware (mode register tanpa field mode).
func (a *App) enroll(w http.ResponseWriter, r *http.Request) {
	// Kompatibilitas: firmware lama hanya mengirim X-Device-Id. Tanpa header itu wajib key.
	if r.Header.Get("X-Device-Id") == "" && !a.deviceKeyOK(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "device key salah"})
		return
	}
	body, ok := decodeScanBody(w, r)
	if !ok {
		return
	}
	uid := service.NormalizeUID(body.UID)
	if len(uid) < 4 || len(uid) > 32 {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "uid wajib 4-32 karakter"})
		return
	}
	device := r.Header.Get("X-Device-Id")
	if device == "" {
		device = body.DeviceID
	}
	a.registerCard(w, uid, device)
}

func (a *App) registerCard(w http.ResponseWriter, uid, device string) {
	if device == "" {
		device = "unknown"
	}
	p := a.hub.Publish(uid, device)
	writeJSON(w, http.StatusOK, map[string]any{
		"ok":     true,
		"uid":    p.UID,
		"line1":  "UID baru:",
		"line2":  service.Truncate(p.UID, 16),
		"device": p.Device,
	})
}

func (a *App) enrollPending(w http.ResponseWriter, _ *http.Request) {
	list := a.hub.Pending()
	if list == nil {
		list = []sse.Pending{}
	}
	writeJSON(w, http.StatusOK, list)
}

func (a *App) registerPending(w http.ResponseWriter, _ *http.Request) {
	list := a.hub.Pending()
	if list == nil {
		list = []sse.Pending{}
	}
	writeJSON(w, http.StatusOK, map[string]any{"pending": list})
}

func (a *App) registerStream(w http.ResponseWriter, r *http.Request) {
	flusher, ok := w.(http.Flusher)
	if !ok {
		http.Error(w, "streaming tidak didukung", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("Connection", "keep-alive")
	w.Header().Set("X-Accel-Buffering", "no")
	w.WriteHeader(http.StatusOK)
	flusher.Flush()

	ch, cancel := a.hub.Subscribe()
	defer cancel()

	writeCard := func(p sse.Pending) bool {
		_, err := fmt.Fprintf(w, "event: card\ndata: %s\n\n", mustJSON(p))
		flusher.Flush()
		return err == nil
	}

	for _, p := range a.hub.Pending() {
		if !writeCard(p) {
			return
		}
	}

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case p, ok := <-ch:
			if !ok || !writeCard(p) {
				return
			}
		case <-ticker.C:
			if _, err := fmt.Fprint(w, ": ping\n\n"); err != nil {
				return
			}
			flusher.Flush()
		}
	}
}

// ── Kompatibilitas mode device (polling firmware tiap 5 detik) ──
func (a *App) deviceModeGet(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	a.store.TouchDeviceSeen(r.Context(), id)
	mode, direction, err := a.store.GetDeviceState(r.Context(), id)
	if err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "gagal baca mode"})
		return
	}
	writeJSON(w, http.StatusOK, map[string]any{
		"device_id": id, "mode": mode, "direction": direction,
	})
}

func (a *App) deviceModeSet(w http.ResponseWriter, r *http.Request) {
	// Dashboard admin boleh; firmware lama (X-Device-Id) juga boleh tanpa key.
	if middleware.HeaderAdmin(a.store, r) == nil && r.Header.Get("X-Device-Id") == "" && !a.deviceKeyOK(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
		return
	}

	var body struct {
		Mode string `json:"mode"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "body tidak valid"})
		return
	}
	mode := strings.ToLower(body.Mode)
	if mode != "absen" && mode != "enroll" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "mode harus 'absen' atau 'enroll'"})
		return
	}
	id := r.PathValue("id")
	if err := a.store.SetDeviceMode(r.Context(), id, mode); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "gagal simpan mode"})
		return
	}
	a.auditRequest(r, "device.mode", "device", id, "mode="+mode)
	a.hub.PublishEvent("device", map[string]any{"device_id": id, "mode": mode, "direction": "masuk"})
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "device_id": id, "mode": mode, "direction": "masuk",
	})
}

// Dipakai firmware saat long press D13, agar arah tersimpan di server.
func (a *App) deviceDirectionSet(w http.ResponseWriter, r *http.Request) {
	if middleware.HeaderAdmin(a.store, r) == nil && r.Header.Get("X-Device-Id") == "" && !a.deviceKeyOK(r) {
		writeJSON(w, http.StatusUnauthorized, map[string]any{"error": "unauthorized"})
		return
	}

	var body struct {
		Direction string `json:"direction"`
	}
	if err := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4<<10)).Decode(&body); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "body tidak valid"})
		return
	}
	direction := strings.ToLower(body.Direction)
	if direction != "masuk" && direction != "pulang" {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "direction harus 'masuk' atau 'pulang'"})
		return
	}

	id := r.PathValue("id")
	device, err := a.store.GetDevice(r.Context(), id)
	if err != nil || device == nil {
		writeJSON(w, http.StatusNotFound, map[string]any{"error": "device tidak ditemukan"})
		return
	}
	if direction == "pulang" && device.Mode != "absen" {
		writeJSON(w, http.StatusConflict, map[string]any{"error": "mode harus absen"})
		return
	}
	if err := a.store.SetDeviceDirection(r.Context(), id, direction); err != nil {
		writeJSON(w, http.StatusInternalServerError, map[string]any{"error": "gagal simpan arah"})
		return
	}
	a.auditRequest(r, "device.direction", "device", id, "direction="+direction)
	a.hub.PublishEvent("device", map[string]any{
		"device_id": id, "mode": device.Mode, "direction": direction,
	})
	writeJSON(w, http.StatusOK, map[string]any{
		"ok": true, "device_id": id, "mode": device.Mode, "direction": direction,
	})
}

type scanBody struct {
	UID      string `json:"uid"`
	Mode     string `json:"mode"`
	Arah     string `json:"arah"`
	Waktu    string `json:"waktu"`
	DeviceID string `json:"device_id"`
}

// decodeScanBody menerima uid string maupun angka (beberapa firmware lama mengirim number).
func decodeScanBody(w http.ResponseWriter, r *http.Request) (scanBody, bool) {
	var out scanBody
	dec := json.NewDecoder(http.MaxBytesReader(w, r.Body, 8<<10))
	dec.UseNumber()
	var raw map[string]any
	if err := dec.Decode(&raw); err != nil {
		writeJSON(w, http.StatusBadRequest, map[string]any{"error": "body JSON tidak valid"})
		return out, false
	}
	out.UID = anyToString(raw["uid"])
	out.Mode = anyToString(raw["mode"])
	out.Arah = anyToString(raw["arah"])
	out.Waktu = anyToString(raw["waktu"])
	out.DeviceID = anyToString(raw["device_id"])
	return out, true
}

func anyToString(v any) string {
	switch x := v.(type) {
	case string:
		return x
	case json.Number:
		return x.String()
	case float64:
		return strconv.FormatInt(int64(x), 10)
	case nil:
		return ""
	default:
		return fmt.Sprint(x)
	}
}
