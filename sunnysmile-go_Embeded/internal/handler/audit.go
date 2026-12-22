package handler

import (
	"context"
	"log/slog"
	"net/http"

	"sunnysmile/internal/middleware"
)

// auditRequest mencatat aksi admin pada request yang sudah melewati RequireAdmin.
func (a *App) auditRequest(r *http.Request, action, entity, entityID, detail string) {
	admin := middleware.AdminFrom(r)
	var adminID *int64
	if admin != nil {
		adminID = &admin.ID
	}
	if err := a.store.AddAudit(r.Context(), adminID, action, entity, entityID, detail, remoteHost(r)); err != nil {
		slog.Warn("audit gagal", "action", action, "err", err)
	}
}

// auditAs dipakai untuk aksi sebelum context admin tersedia (mis. login sukses).
func (a *App) auditAs(ctx context.Context, adminID int64, action, entity, entityID, detail string) {
	if err := a.store.AddAudit(ctx, &adminID, action, entity, entityID, detail, ""); err != nil {
		slog.Warn("audit gagal", "action", action, "err", err)
	}
}
