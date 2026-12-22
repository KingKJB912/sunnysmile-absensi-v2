package handler

import (
	"html/template"
	"io/fs"
	"net/http"
	"time"
)

var wib, _ = time.LoadLocation("Asia/Jakarta")

type renderer struct {
	pages   map[string]*template.Template
	login   *template.Template
	landing *template.Template
}

func newRenderer(fsys fs.FS) (*renderer, error) {
	funcs := template.FuncMap{
		"hhmm":        hhmm,
		"dt":          dt,
		"online":      online,
		"statusLabel": statusLabel,
		"statusClass": statusClass,
	}

	r := &renderer{pages: make(map[string]*template.Template)}
	for _, page := range []string{
		"dashboard", "staff", "staff_detail", "attendance", "settings", "report",
		"security", "placeholder", "devices", "schedule", "holidays", "audit", "system",
	} {
		t, err := template.New("layout").Funcs(funcs).ParseFS(fsys, "layout.html", page+".html")
		if err != nil {
			return nil, err
		}
		r.pages[page] = t
	}

	login, err := template.New("login").Funcs(funcs).ParseFS(fsys, "login.html")
	if err != nil {
		return nil, err
	}
	r.login = login

	landing, err := template.New("landing").Funcs(funcs).ParseFS(fsys, "landing.html")
	if err != nil {
		return nil, err
	}
	r.landing = landing
	return r, nil
}

func (r *renderer) page(w http.ResponseWriter, name string, data map[string]any) {
	t, ok := r.pages[name]
	if !ok {
		http.Error(w, "template tidak ditemukan", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, "layout", data); err != nil {
		http.Error(w, "render gagal", http.StatusInternalServerError)
	}
}

// fragment hanya merender satu blok {{define}} dari halaman, untuk polling JS.
func (r *renderer) fragment(w http.ResponseWriter, name, block string, data map[string]any) {
	t, ok := r.pages[name]
	if !ok {
		http.Error(w, "template tidak ditemukan", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := t.ExecuteTemplate(w, block, data); err != nil {
		http.Error(w, "render gagal", http.StatusInternalServerError)
	}
}

func (r *renderer) landingPage(w http.ResponseWriter, data map[string]any) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := r.landing.ExecuteTemplate(w, "landing", data); err != nil {
		http.Error(w, "render gagal", http.StatusInternalServerError)
	}
}

func (r *renderer) loginPage(w http.ResponseWriter, data map[string]any, status int) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	if err := r.login.ExecuteTemplate(w, "login", data); err != nil {
		http.Error(w, "render gagal", http.StatusInternalServerError)
	}
}

func hhmm(v any) string {
	switch t := v.(type) {
	case *time.Time:
		if t == nil || t.IsZero() {
			return "—"
		}
		return t.In(wib).Format("15:04")
	case time.Time:
		if t.IsZero() {
			return "—"
		}
		return t.In(wib).Format("15:04")
	default:
		return "—"
	}
}

func online(v any) bool {
	var t *time.Time
	switch x := v.(type) {
	case *time.Time:
		t = x
	case time.Time:
		t = &x
	}
	if t == nil || t.IsZero() {
		return false
	}
	return time.Since(t.In(wib)) < 30*time.Second
}

func dt(v any) string {
	switch t := v.(type) {
	case *time.Time:
		if t == nil || t.IsZero() {
			return "—"
		}
		return t.In(wib).Format("02 Jan 2006 15:04")
	case time.Time:
		if t.IsZero() {
			return "—"
		}
		return t.In(wib).Format("02 Jan 2006 15:04")
	default:
		return "—"
	}
}

func statusLabel(s string) string {
	switch s {
	case "hadir":
		return "Hadir"
	case "sakit":
		return "Sakit"
	case "izin":
		return "Izin"
	case "cuti":
		return "Cuti"
	default:
		return "Belum absen"
	}
}

func statusClass(s string) string {
	switch s {
	case "hadir", "sakit", "izin", "cuti":
		return s
	default:
		return "belum"
	}
}
