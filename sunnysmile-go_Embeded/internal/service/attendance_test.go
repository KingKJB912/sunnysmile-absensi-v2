package service

import (
	"testing"
	"time"

	"sunnysmile/internal/domain"
)

func TestLateMinutes(t *testing.T) {
	st := settings("07:30", 30, "17:00")
	cases := []struct {
		clock string
		want  int
	}{
		{"07:00", 0}, // lebih awal
		{"07:52", 0}, // tepat waktu
		{"08:00", 0}, // batas toleransi
		{"08:20", 20},
		{"09:15", 75},
	}
	for _, c := range cases {
		at := mustTime(t, c.clock)
		if got := LateMinutes(at, st); got != c.want {
			t.Errorf("LateMinutes(%s) = %d, want %d", c.clock, got, c.want)
		}
	}
}

func TestEarlyMinutes(t *testing.T) {
	st := settings("07:30", 30, "17:00")
	cases := []struct {
		clock string
		want  int
	}{
		{"16:30", 30},
		{"17:00", 0},
		{"17:30", 0},
	}
	for _, c := range cases {
		at := mustTime(t, c.clock)
		if got := EarlyMinutes(at, st); got != c.want {
			t.Errorf("EarlyMinutes(%s) = %d, want %d", c.clock, got, c.want)
		}
	}
}

func TestShouldCheckOut(t *testing.T) {
	st := settings("07:30", 30, "17:00")
	in := mustTime(t, "07:00")

	if !ShouldCheckOut("pulang", mustTime(t, "07:10"), in, st) {
		t.Error("arah=pulang harus selalu pulang")
	}
	if ShouldCheckOut("pulang", mustTime(t, "05:00"), in, st) {
		t.Error("pulang sebelum jam masuk harus ditolak")
	}
	if !ShouldCheckOut("masuk", mustTime(t, "18:00"), in, st) {
		t.Error("arah=masuk dari firmware lama tetap harus bisa jadi pulang setelah jam pulang")
	}
	if !ShouldCheckOut("", mustTime(t, "11:30"), in, st) {
		t.Error("4 jam setelah masuk harus dianggap pulang")
	}
	if ShouldCheckOut("", mustTime(t, "09:00"), in, st) {
		t.Error("tap 2 jam setelah masuk masih double-tap, bukan pulang")
	}
	if !ShouldCheckOut("", mustTime(t, "17:05"), in, st) {
		t.Error("setelah jam pulang harus dianggap pulang")
	}
}

func TestNormalizeUID(t *testing.T) {
	cases := map[string]string{
		"a1:b2:c3:d4": "A1B2C3D4",
		" A1B2C3D4 ":  "A1B2C3D4",
		"1234 5678":   "12345678",
	}
	for in, want := range cases {
		if got := NormalizeUID(in); got != want {
			t.Errorf("NormalizeUID(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestTruncate(t *testing.T) {
	if got := Truncate("Aisyah Putri", 16); got != "Aisyah Putri" {
		t.Errorf("nama pendek berubah: %q", got)
	}
	if got := Truncate("Nama Karyawan Sangat Panjang", 16); got != "Nama Karyawan Sa" {
		t.Errorf("truncate = %q", got)
	}
	if got := Truncate("ABCDEFGHIJKLMNOPQRSTUVWXYZ", 16); len(got) != 16 {
		t.Errorf("panjang = %d", len(got))
	}
}

func TestParseHHMM(t *testing.T) {
	got, err := ParseHHMM("07:30")
	if err != nil || got != 450 {
		t.Errorf("ParseHHMM(07:30) = %d, %v", got, err)
	}
	for _, bad := range []string{"", "7.30", "24:00", "07:60", "abc"} {
		if _, err := ParseHHMM(bad); err == nil {
			t.Errorf("ParseHHMM(%q) seharusnya error", bad)
		}
	}
}

func settings(masuk string, tol int, pulang string) domain.Settings {
	return domain.Settings{
		JamMasuk:        masuk,
		ToleransiMenit:  tol,
		JamPulang:       pulang,
		CooldownSeconds: 60,
	}
}

func mustTime(t *testing.T, clock string) time.Time {
	t.Helper()
	tt, err := time.ParseInLocation("2006-01-02 15:04", "2026-12-18 "+clock, wibTest)
	if err != nil {
		t.Fatal(err)
	}
	return tt
}

var wibTest = func() *time.Location {
	loc, err := time.LoadLocation("Asia/Jakarta")
	if err != nil {
		return time.UTC
	}
	return loc
}()
