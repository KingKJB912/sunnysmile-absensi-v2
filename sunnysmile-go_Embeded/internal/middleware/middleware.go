// Package middleware berisi auth sesi, proteksi device key, dan cek Origin.
package middleware

import (
	"context"
	"crypto/sha256"
	"crypto/subtle"
	"encoding/hex"
	"net/http"
	"net/url"

	"sunnysmile/internal/repo"
)

const CookieName = "sunnysmile_sid"

type ctxKey struct{}

type Admin struct {
	ID          int64
	Username    string
	DisplayName string
	Role        string
}

func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func TokenFromRequest(r *http.Request) string {
	c, err := r.Cookie(CookieName)
	if err != nil {
		return ""
	}
	return c.Value
}

func AdminFrom(r *http.Request) *Admin {
	a, _ := r.Context().Value(ctxKey{}).(*Admin)
	return a
}

// RequireAdmin memvalidasi cookie sesi ke database dan menaruh admin di context.
func RequireAdmin(store *repo.Store) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token := TokenFromRequest(r)
			if token == "" {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			admin, err := store.AdminBySession(r.Context(), HashToken(token))
			if err != nil || admin == nil {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
			ctx := context.WithValue(r.Context(), ctxKey{}, &Admin{
				ID: admin.ID, Username: admin.Username,
				DisplayName: admin.DisplayName, Role: admin.Role,
			})
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// HeaderAdmin membaca sesi tanpa redirect; dipakai endpoint JSON/SSE.
func HeaderAdmin(store *repo.Store, r *http.Request) *Admin {
	token := TokenFromRequest(r)
	if token == "" {
		return nil
	}
	admin, err := store.AdminBySession(r.Context(), HashToken(token))
	if err != nil || admin == nil {
		return nil
	}
	return &Admin{
		ID: admin.ID, Username: admin.Username,
		DisplayName: admin.DisplayName, Role: admin.Role,
	}
}

// DeviceKey memeriksa X-Device-Key (atau X-Device-Secret untuk firmware lama).
// Beberapa key diterima agar firmware lama tidak perlu di-flash ulang.
func DeviceKey(expected ...string) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			key := r.Header.Get("X-Device-Key")
			if key == "" {
				key = r.Header.Get("X-Device-Secret")
			}
			valid := false
			for _, want := range expected {
				if want != "" && subtle.ConstantTimeCompare([]byte(key), []byte(want)) == 1 {
					valid = true
					break
				}
			}
			if !valid {
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusUnauthorized)
				_, _ = w.Write([]byte(`{"error":"device key salah"}`))
				return
			}
			next.ServeHTTP(w, r)
		})
	}
}

// SecureHeaders memasang header keamanan dasar.
func SecureHeaders(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("X-Frame-Options", "DENY")
		w.Header().Set("Referrer-Policy", "same-origin")
		next.ServeHTTP(w, r)
	})
}

// CheckOrigin menolak POST lintas origin sebagai proteksi CSRF sederhana.
func CheckOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			origin := r.Header.Get("Origin")
			if origin != "" {
				u, err := url.Parse(origin)
				if err != nil || u.Host != r.Host {
					http.Error(w, "Origin tidak diizinkan", http.StatusForbidden)
					return
				}
			}
		}
		next.ServeHTTP(w, r)
	})
}
