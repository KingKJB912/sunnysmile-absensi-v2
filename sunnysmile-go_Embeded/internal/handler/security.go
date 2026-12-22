package handler

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"sunnysmile/internal/middleware"
)

const minPasswordLen = 12

func (a *App) securityPage(w http.ResponseWriter, r *http.Request) {
	admin := middleware.AdminFrom(r)
	if admin == nil {
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	full, err := a.store.AdminByID(r.Context(), admin.ID)
	if err != nil || full == nil {
		http.Error(w, "gagal memuat akun", http.StatusInternalServerError)
		return
	}
	sessions, err := a.store.ListSessions(r.Context(), admin.ID,
		middleware.HashToken(middleware.TokenFromRequest(r)))
	if err != nil {
		slog.Error("security: sesi", "err", err)
	}

	data := a.base(r, "Akun & Keamanan", "security")
	data["AdminDetail"] = full
	data["Sessions"] = sessions
	data["SessionCount"] = len(sessions)
	data["MinPasswordLen"] = minPasswordLen
	a.render.page(w, "security", data)
}

func (a *App) securityProfile(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/security", "err", "Form tidak valid.")
		return
	}
	displayName := strings.TrimSpace(r.FormValue("display_name"))
	if len([]rune(displayName)) < 2 || len([]rune(displayName)) > 60 {
		redirectMsg(w, r, "/admin/security", "err", "Nama tampilan harus 2-60 karakter.")
		return
	}

	admin := middleware.AdminFrom(r)
	if err := a.store.UpdateAdminProfile(r.Context(), admin.ID, displayName); err != nil {
		slog.Error("security: profil", "err", err)
		redirectMsg(w, r, "/admin/security", "err", "Gagal menyimpan profil.")
		return
	}
	a.auditRequest(r, "security.profile", "admin", strconv.FormatInt(admin.ID, 10), "nama tampilan: "+displayName)
	redirectMsg(w, r, "/admin/security", "msg", "Profil diperbarui.")
}

func (a *App) securityPassword(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/security", "err", "Form tidak valid.")
		return
	}

	ip := remoteHost(r)
	if !a.attempts.allow("pw:" + ip) {
		redirectMsg(w, r, "/admin/security", "err", "Terlalu banyak percobaan. Coba lagi nanti.")
		return
	}

	admin := middleware.AdminFrom(r)
	full, err := a.store.AdminByID(r.Context(), admin.ID)
	if err != nil || full == nil {
		redirectMsg(w, r, "/admin/security", "err", "Gagal memuat akun.")
		return
	}

	current := r.FormValue("current_password")
	next := r.FormValue("new_password")
	confirm := r.FormValue("confirm_password")

	if bcrypt.CompareHashAndPassword([]byte(full.PasswordHash), []byte(current)) != nil {
		a.auditRequest(r, "security.password_fail", "admin", strconv.FormatInt(admin.ID, 10), "password lama salah")
		redirectMsg(w, r, "/admin/security", "err", "Password lama salah.")
		return
	}
	if msg := validateNewPassword(next, confirm, full.PasswordHash); msg != "" {
		redirectMsg(w, r, "/admin/security", "err", msg)
		return
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(next), 12)
	if err != nil {
		redirectMsg(w, r, "/admin/security", "err", "Gagal membuat hash password.")
		return
	}
	token, err := newSessionToken()
	if err != nil {
		redirectMsg(w, r, "/admin/security", "err", "Gagal membuat sesi baru.")
		return
	}
	expires := time.Now().Add(a.cfg.SessionTTL)
	if err := a.store.ChangePassword(r.Context(), admin.ID, string(hash),
		middleware.HashToken(token), expires, ip, r.UserAgent()); err != nil {
		slog.Error("security: ganti password", "err", err)
		redirectMsg(w, r, "/admin/security", "err", "Gagal mengganti password.")
		return
	}

	a.setSessionCookie(w, r, token)
	a.attempts.reset("pw:" + ip)
	a.auditRequest(r, "security.password", "admin", strconv.FormatInt(admin.ID, 10),
		"password diganti, semua sesi lama dicabut")
	redirectMsg(w, r, "/admin/security", "msg", "Password diganti. Semua sesi lain sudah dicabut.")
}

func validateNewPassword(next, confirm, currentHash string) string {
	if len([]byte(next)) < minPasswordLen {
		return "Password baru minimal 12 karakter."
	}
	if len([]byte(next)) > 72 {
		return "Password baru maksimal 72 karakter."
	}
	if next != confirm {
		return "Konfirmasi password tidak sama."
	}
	if bcrypt.CompareHashAndPassword([]byte(currentHash), []byte(next)) == nil {
		return "Password baru tidak boleh sama dengan password lama."
	}
	return ""
}

func (a *App) securityRevokeSession(w http.ResponseWriter, r *http.Request) {
	admin := middleware.AdminFrom(r)
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		redirectMsg(w, r, "/admin/security", "err", "Sesi tidak valid.")
		return
	}
	if err := a.store.RevokeSession(r.Context(), admin.ID, id); err != nil {
		slog.Error("security: cabut sesi", "err", err)
		redirectMsg(w, r, "/admin/security", "err", "Gagal mencabut sesi.")
		return
	}
	a.auditRequest(r, "security.session_revoke", "session", strconv.FormatInt(id, 10), "sesi dicabut")

	// Kalau yang dicabut adalah sesi ini sendiri, paksa login ulang.
	if middleware.HeaderAdmin(a.store, r) == nil {
		clearSessionCookie(w)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}
	redirectMsg(w, r, "/admin/security", "msg", "Sesi dicabut.")
}

func (a *App) securityRevokeOthers(w http.ResponseWriter, r *http.Request) {
	admin := middleware.AdminFrom(r)
	tokenHash := middleware.HashToken(middleware.TokenFromRequest(r))
	if err := a.store.RevokeOtherSessions(r.Context(), admin.ID, tokenHash); err != nil {
		slog.Error("security: cabut sesi lain", "err", err)
		redirectMsg(w, r, "/admin/security", "err", "Gagal mencabut sesi lain.")
		return
	}
	a.auditRequest(r, "security.session_revoke_others", "admin", strconv.FormatInt(admin.ID, 10),
		"semua sesi lain dicabut")
	redirectMsg(w, r, "/admin/security", "msg", "Sesi lain dicabut.")
}
