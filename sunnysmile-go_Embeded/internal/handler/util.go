package handler

import (
	"fmt"
	"strconv"
	"strings"
	"time"
)

func dateLong(t time.Time) string {
	hari := [...]string{"Minggu", "Senin", "Selasa", "Rabu", "Kamis", "Jumat", "Sabtu"}
	bulan := [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	t = t.In(wib)
	return fmt.Sprintf("%s, %d %s %d", hari[t.Weekday()], t.Day(), bulan[t.Month()-1], t.Year())
}

func monthLong(month string) string {
	bulan := [...]string{"Januari", "Februari", "Maret", "April", "Mei", "Juni",
		"Juli", "Agustus", "September", "Oktober", "November", "Desember"}
	t, err := time.Parse("2006-01", month)
	if err != nil {
		return month
	}
	return fmt.Sprintf("%s %d", bulan[t.Month()-1], t.Year())
}

func normalizeMonth(s string) string {
	t, err := time.Parse("2006-01", strings.TrimSpace(s))
	if err != nil {
		return time.Now().In(wib).Format("2006-01")
	}
	return t.Format("2006-01")
}

func monthRange(month string) (from, to string) {
	t, err := time.Parse("2006-01", month)
	if err != nil {
		t = time.Now().In(wib)
	}
	return t.Format("2006-01-01"), t.AddDate(0, 1, 0).Format("2006-01-01")
}

func normalizeDate(s string) string {
	if _, err := time.Parse("2006-01-02", s); err != nil {
		return time.Now().In(wib).Format("2006-01-02")
	}
	return s
}

// atDate membentuk timestamptz dari tanggal (YYYY-MM-DD) dan jam (HH:MM) WIB.
func atDate(date, hhmm string, loc *time.Location) (time.Time, error) {
	return time.ParseInLocation("2006-01-02 15:04", date+" "+hhmm, loc)
}

func weekStartFrom(s string, loc *time.Location) time.Time {
	if t, err := time.ParseInLocation("2006-01-02", s, loc); err == nil {
		offset := (int(t.Weekday()) + 6) % 7 // Senin = 0
		return t.AddDate(0, 0, -offset)
	}
	now := time.Now().In(loc)
	offset := (int(now.Weekday()) + 6) % 7
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, loc).AddDate(0, 0, -offset)
}

func sectionFor(active string) string {
	switch active {
	case "dashboard", "attendance", "staff":
		return "Utama"
	case "cards", "devices":
		return "RFID & Perangkat"
	case "schedule", "holidays", "report":
		return "Operasional"
	default:
		return "Sistem"
	}
}

func initialOf(name string) string {
	r := []rune(strings.TrimSpace(name))
	if len(r) == 0 {
		return "A"
	}
	return strings.ToUpper(string(r[0]))
}

func parseIntDefault(s string, def int) int {
	n, err := strconv.Atoi(strings.TrimSpace(s))
	if err != nil {
		return def
	}
	return n
}
