package handler

import (
	"bytes"
	"testing"
	"time"

	"sunnysmile/internal/domain"
	"sunnysmile/internal/sse"
	"sunnysmile/web"
)

func TestTemplatesRender(t *testing.T) {
	r, err := newRenderer(web.Templates())
	if err != nil {
		t.Fatalf("parse template: %v", err)
	}

	now := time.Now()
	st := domain.Settings{JamMasuk: "07:30", ToleransiMenit: 30, JamPulang: "17:00", CooldownSeconds: 60}
	staff := domain.Staff{ID: 1, UID: "A1B2C3D4", Name: "Aisyah Putri", Phone: "0812", Active: true, JoinDate: now}
	att := domain.Attendance{
		ID: 1, StaffID: 1, WorkDate: now, Status: "hadir",
		CheckIn: &now, CheckOut: &now, LateMinutes: 20, EarlyMinutes: 30, Note: "koreksi",
	}

	base := func(title, active string) map[string]any {
		return map[string]any{
			"Title": title, "Active": active, "Admin": "admin",
			"Flash": "ok", "FlashKind": "ok",
		}
	}

	dashboard := base("Dashboard", "dashboard")
	dashboard["Settings"] = st
	dashboard["TodayLabel"] = "Kamis, 18 Desember 2026"
	dashboard["Overview"] = []domain.StaffStatus{{StaffID: 1, Name: "Aisyah", UID: "A1", Status: "hadir", CheckIn: &now, LateMinutes: 5}}
	dashboard["Recent"] = []domain.AttendanceRow{{Attendance: att, StaffName: "Aisyah", UID: "A1"}}
	dashboard["Pending"] = []sse.Pending{{UID: "A1B2C3D4", Device: "pintu", At: now}}
	dashboard["PendingCount"] = 1
	dashboard["TotalStaff"] = 1
	dashboard["Hadir"] = 1
	dashboard["Sakit"] = 0
	dashboard["Izin"] = 0
	dashboard["Cuti"] = 0
	dashboard["Belum"] = 0

	staffData := base("Staf", "staff")
	staffData["Staff"] = []domain.Staff{staff}
	staffData["Edit"] = &staff
	staffData["UIDPrefill"] = ""
	staffData["Pending"] = []sse.Pending{{UID: "A1B2", Device: "pintu", At: now}}
	staffData["Today"] = "2026-12-18"
	staffData["Total"] = 1
	staffData["Page"] = 1
	staffData["TotalPages"] = 1
	staffData["PrevPage"] = 0
	staffData["NextPage"] = 2
	staffData["Q"] = ""
	staffData["Status"] = "active"

	attendance := base("Absensi", "attendance")
	attendance["Date"] = "2026-12-18"
	attendance["DateLabel"] = "Kamis, 18 Desember 2026"
	attendance["Rows"] = []domain.AttendanceRow{{Attendance: att, StaffName: "Aisyah", UID: "A1"}}
	attendance["Staff"] = []domain.Staff{staff}
	attendance["Settings"] = st
	attendance["Selected"] = nil
	attendance["SelectedStaffID"] = int64(0)
	attendance["SelectedName"] = ""
	attendance["SelectedStatus"] = "hadir"
	attendance["Q"] = ""
	attendance["StatusFilter"] = ""
	attendance["Missing"] = []domain.StaffStatus{}

	attendanceSelected := base("Absensi", "attendance")
	for k, v := range attendance {
		attendanceSelected[k] = v
	}
	attendanceSelected["Selected"] = &att
	attendanceSelected["SelectedStaffID"] = int64(1)
	attendanceSelected["SelectedName"] = "Aisyah Putri"
	attendanceSelected["SelectedStatus"] = "hadir"

	settingsData := base("Pengaturan", "settings")
	settingsData["Settings"] = st

	report := base("Rekap", "report")
	report["Month"] = "2026-12"
	report["MonthLabel"] = "Desember 2026"
	report["Rows"] = []domain.ReportRow{{
		StaffID: 1, Name: "Aisyah", Hadir: 10, LateDays: 2, LateMinutes: 40,
		TotalHours: 80.5, ScheduledDays: 12, Alpha: 2, Rate: 83.3,
	}}
	report["Totals"] = domain.ReportRow{
		Hadir: 10, LateDays: 2, LateMinutes: 40, TotalHours: 80.5,
		ScheduledDays: 12, Alpha: 2, Rate: 83.3,
	}
	report["Settings"] = st

	security := base("Akun & Keamanan", "security")
	security["AdminDetail"] = &domain.Admin{
		ID: 1, Username: "admin", DisplayName: "Admin SunnySmile", Role: "superadmin",
		Active: true, CreatedAt: now, LastLoginAt: &now,
	}
	security["Sessions"] = []domain.Session{{
		ID: 1, UserAgent: "Test Browser", IP: "127.0.0.1",
		CreatedAt: now, ExpiresAt: now.Add(time.Hour), Current: true,
	}}
	security["SessionCount"] = 1
	security["MinPasswordLen"] = 12

	placeholder := base("Kartu RFID", "cards")
	placeholder["Phase"] = "Fase B"
	placeholder["Message"] = "Modul ini disiapkan pada Fase B."

	cases := []struct {
		name string
		data map[string]any
	}{
		{"dashboard", dashboard},
		{"staff", staffData},
		{"attendance", attendance},
		{"attendance", attendanceSelected},
		{"settings", settingsData},
		{"report", report},
		{"security", security},
		{"placeholder", placeholder},
	}
	for _, c := range cases {
		var buf bytes.Buffer
		if err := r.pages[c.name].ExecuteTemplate(&buf, "layout", c.data); err != nil {
			t.Errorf("render %s: %v", c.name, err)
		}
		if buf.Len() == 0 {
			t.Errorf("render %s kosong", c.name)
		}
	}

	var buf bytes.Buffer
	if err := r.login.ExecuteTemplate(&buf, "login", map[string]any{"Err": "salah"}); err != nil {
		t.Fatalf("render login: %v", err)
	}

	landingData := map[string]any{
		"Title":         "SunnySmile",
		"ClinicName":    "SunnySmile",
		"Welcome":       "Selamat datang di SunnySmile",
		"Tagline":       "Klinik Gigi & Perawatan Mulut",
		"Note":          "Data internal.",
		"ShowName":      true,
		"JamMasuk":      "07:30",
		"JamPulang":     "17:00",
		"Now":           now,
		"Open":          true,
		"Device":        &domain.Device{ID: "pintu-utama", Name: "Pintu Utama", Mode: "absen", LastSeen: &now},
		"Online":        true,
		"TodayTaps":     3,
		"LastTap":       &domain.PublicTap{ID: 1, Name: "Aisyah", Position: "Dokter Gigi", At: now},
		"Kiosk":         false,
		"AdminLoggedIn": false,
	}
	if err := r.landing.ExecuteTemplate(&buf, "landing", landingData); err != nil {
		t.Fatalf("render landing: %v", err)
	}
}
