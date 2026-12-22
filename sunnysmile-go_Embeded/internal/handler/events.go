package handler

import (
	"fmt"
	"net/http"
	"time"
)

// eventsStream mengirim event tap/register/device ke dashboard.
func (a *App) eventsStream(w http.ResponseWriter, r *http.Request) {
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

	write := func(event string, data any) bool {
		_, err := fmt.Fprintf(w, "event: %s\ndata: %s\n\n", event, mustJSON(data))
		flusher.Flush()
		return err == nil
	}

	if !write("hello", map[string]any{
		"today": a.today(),
		"time":  time.Now().In(a.cfg.Loc).Format(time.RFC3339),
	}) {
		return
	}

	ch, cancel := a.hub.SubscribeEvents()
	defer cancel()

	ticker := time.NewTicker(15 * time.Second)
	defer ticker.Stop()
	for {
		select {
		case <-r.Context().Done():
			return
		case event := <-ch:
			if !write(event.Type, event) {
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
