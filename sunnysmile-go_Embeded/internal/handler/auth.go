package handler

import (
	"crypto/rand"
	"encoding/base64"
	"encoding/json"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"golang.org/x/crypto/bcrypt"

	"sunnysmile/internal/middleware"
)

// Hash dummy dengan cost sama seperti hash admin (bcrypt cost 12).
var dummyPasswordHash = func() []byte {
	h, err := bcrypt.GenerateFromPassword([]byte("dummy-timing-password"), 12)
	if err != nil {
		return []byte("$2a$12$invalidinvalidinvalidinvalidinvalidinvalidinvalidinvalidinv")
	}
	return h
}()

func newSessionToken() (string, error) {
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(raw), nil
}

func (a *App) setSessionCookie(w http.ResponseWriter, r *http.Request, token string) {
	secure := r.TLS != nil || strings.EqualFold(r.Header.Get("X-Forwarded-Proto"), "https")
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.CookieName,
		Value:    token,
		Path:     "/",
		HttpOnly: true,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
		MaxAge:   int(a.cfg.SessionTTL.Seconds()),
	})
}

func clearSessionCookie(w http.ResponseWriter) {
	http.SetCookie(w, &http.Cookie{
		Name:     middleware.CookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		MaxAge:   -1,
		SameSite: http.SameSiteLaxMode,
	})
}

func mustJSON(v any) string {
	b, err := json.Marshal(v)
	if err != nil {
		return `{"error":"encode gagal"}`
	}
	return string(b)
}

func (a *App) loginPage(w http.ResponseWriter, r *http.Request) {
	if middleware.HeaderAdmin(a.store, r) != nil {
		http.Redirect(w, r, "/admin", http.StatusSeeOther)
		return
	}
	a.render.loginPage(w, map[string]any{"Err": ""}, http.StatusOK)
}

func (a *App) login(w http.ResponseWriter, r *http.Request) {
	ip := remoteHost(r)
	if !a.attempts.allow(ip) {
		a.render.loginPage(w, map[string]any{"Err": "Terlalu banyak percobaan. Coba lagi dalam 1 menit."}, http.StatusTooManyRequests)
		return
	}

	if err := r.ParseForm(); err != nil {
		a.render.loginPage(w, map[string]any{"Err": "Form tidak valid."}, http.StatusBadRequest)
		return
	}
	username := strings.ToLower(strings.TrimSpace(r.FormValue("username")))
	password := r.FormValue("password")

	admin, err := a.store.AdminByUsername(r.Context(), username)
	if err != nil {
		slog.Error("login: baca admin", "err", err)
		a.render.loginPage(w, map[string]any{"Err": "Server sedang bermasalah."}, http.StatusInternalServerError)
		return
	}

	// Selalu jalankan bcrypt agar waktu respons tidak membocorkan username mana yang ada.
	hash := dummyPasswordHash
	if admin != nil {
		hash = []byte(admin.PasswordHash)
	}
	matchErr := bcrypt.CompareHashAndPassword(hash, []byte(password))
	if admin == nil || matchErr != nil || !admin.Active {
		a.render.loginPage(w, map[string]any{"Err": "Username atau password salah."}, http.StatusUnauthorized)
		return
	}

	token, err := newSessionToken()
	if err != nil {
		a.render.loginPage(w, map[string]any{"Err": "Gagal membuat sesi."}, http.StatusInternalServerError)
		return
	}
	expires := time.Now().Add(a.cfg.SessionTTL)
	if err := a.store.CreateSession(r.Context(), middleware.HashToken(token), admin.ID,
		expires, ip, r.UserAgent()); err != nil {
		slog.Error("login: simpan sesi", "err", err)
		a.render.loginPage(w, map[string]any{"Err": "Gagal menyimpan sesi."}, http.StatusInternalServerError)
		return
	}
	a.store.TouchAdminLogin(r.Context(), admin.ID)
	a.attempts.reset(ip)
	if err := a.store.AddAudit(r.Context(), &admin.ID, "login", "admin",
		strconv.FormatInt(admin.ID, 10), "login berhasil", ip); err != nil {
		slog.Warn("audit login", "err", err)
	}

	a.setSessionCookie(w, r, token)
	http.Redirect(w, r, "/admin", http.StatusSeeOther)
}

func (a *App) logout(w http.ResponseWriter, r *http.Request) {
	a.auditRequest(r, "logout", "admin", "", "logout")
	if token := middleware.TokenFromRequest(r); token != "" {
		_ = a.store.DeleteSession(r.Context(), middleware.HashToken(token))
	}
	clearSessionCookie(w)
	http.Redirect(w, r, "/login", http.StatusSeeOther)
}
