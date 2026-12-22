package handler

import (
	"fmt"
	"log/slog"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"sunnysmile/internal/domain"
	"sunnysmile/internal/middleware"
	"sunnysmile/internal/service"
)

func (a *App) dashboard(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	today := a.today()

	// Polling 5 detik dari app.js hanya meminta blok "Mode alat".
	if r.URL.Query().Get("frag") == "devices" {
		devices, err := a.store.ListDevices(ctx)
		if err != nil {
			http.Error(w, "gagal memuat data", http.StatusInternalServerError)
			return
		}
		a.render.fragment(w, "dashboard", "devices", map[string]any{"Devices": devices})
		return
	}

	st, err := a.store.GetSettings(ctx)
	if err != nil {
		slog.Error("dashboard: settings", "err", err)
	}
	overview, err := a.store.TodayOverview(ctx, today)
	if err != nil {
		http.Error(w, "gagal memuat data", http.StatusInternalServerError)
		return
	}
	recent, err := a.store.RecentToday(ctx, today, 8)
	if err != nil {
		slog.Error("dashboard: recent", "err", err)
	}
	pending := a.hub.Pending()
	devices, err := a.store.ListDevices(ctx)
	if err != nil {
		slog.Error("dashboard: devices", "err", err)
	}

	counts := map[string]int{}
	for _, o := range overview {
		counts[o.Status]++
	}

	data := a.base(r, "Dashboard", "dashboard")
	data["Today"] = today
	data["TodayLabel"] = dateLong(time.Now())
	data["Settings"] = st
	data["Overview"] = overview
	data["Recent"] = recent
	data["Pending"] = pending
	data["PendingCount"] = len(pending)
	data["Devices"] = devices
	data["TotalStaff"] = len(overview)
	data["Hadir"] = counts["hadir"]
	data["Sakit"] = counts["sakit"]
	data["Izin"] = counts["izin"]
	data["Cuti"] = counts["cuti"]
	data["Belum"] = counts[""]
	a.render.page(w, "dashboard", data)
}

func (a *App) staffPage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	// Polling 5 detik dari app.js hanya meminta blok kartu pending.
	if r.URL.Query().Get("frag") == "pending" {
		a.render.fragment(w, "staff", "pending", map[string]any{"Pending": a.hub.Pending()})
		return
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	status := r.URL.Query().Get("status")
	if status != "all" && status != "inactive" {
		status = "active"
	}
	page := parseIntDefault(r.URL.Query().Get("page"), 1)
	if page < 1 {
		page = 1
	}
	const perPage = 10

	total, err := a.store.CountStaff(ctx, q, status)
	if err != nil {
		http.Error(w, "gagal menghitung staf", http.StatusInternalServerError)
		return
	}
	totalPages := (total + perPage - 1) / perPage
	if totalPages > 0 && page > totalPages {
		page = totalPages
	}
	list, err := a.store.ListStaffPage(ctx, q, status, perPage, (page-1)*perPage)
	if err != nil {
		http.Error(w, "gagal memuat staf", http.StatusInternalServerError)
		return
	}

	var edit *domain.Staff
	if id := parseIntDefault(r.URL.Query().Get("edit"), 0); id > 0 {
		edit, _ = a.store.GetStaff(ctx, int64(id))
	}

	data := a.base(r, "Staf", "staff")
	data["Staff"] = list
	data["Total"] = total
	data["Page"] = page
	data["TotalPages"] = totalPages
	data["PrevPage"] = page - 1
	data["NextPage"] = page + 1
	data["Q"] = q
	data["Status"] = status
	data["Edit"] = edit
	data["UIDPrefill"] = service.NormalizeUID(r.URL.Query().Get("uid"))
	data["Pending"] = a.hub.Pending()
	data["Today"] = a.today()
	a.render.page(w, "staff", data)
}

func (a *App) staffDetail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	staff, err := a.store.GetStaff(r.Context(), id)
	if err != nil || staff == nil {
		http.NotFound(w, r)
		return
	}
	history, err := a.store.StaffHistory(r.Context(), id, 100)
	if err != nil {
		slog.Error("detail staf", "err", err)
	}
	data := a.base(r, staff.Name, "staff")
	data["StaffDetail"] = staff
	data["History"] = history
	a.render.page(w, "staff_detail", data)
}

func (a *App) staffAssignCard(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.PathValue("id"), 10, 64)
	if err != nil || id <= 0 {
		http.NotFound(w, r)
		return
	}
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/staff", "err", "Form tidak valid.")
		return
	}
	uid := service.NormalizeUID(r.FormValue("uid"))
	if len(uid) < 4 || len(uid) > 32 {
		redirectMsg(w, r, fmt.Sprintf("/admin/staff/%d", id), "err", "UID harus 4-32 karakter.")
		return
	}
	if err := a.store.AssignCard(r.Context(), id, uid); err != nil {
		slog.Error("ganti kartu", "err", err)
		redirectMsg(w, r, fmt.Sprintf("/admin/staff/%d", id), "err", "Gagal mengganti kartu. Pastikan UID unik.")
		return
	}
	a.hub.Remove(uid)
	a.auditRequest(r, "staff.card", "staff", strconv.FormatInt(id, 10), "UID="+uid)
	redirectMsg(w, r, fmt.Sprintf("/admin/staff/%d", id), "msg", "Kartu RFID diperbarui.")
}

// staffPendingDismiss membuang kartu dari daftar pending ENROLL (halaman Karyawan & RFID).
func (a *App) staffPendingDismiss(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/staff", "err", "Form tidak valid.")
		return
	}
	uid := service.NormalizeUID(r.FormValue("uid"))
	if uid == "" {
		redirectMsg(w, r, "/admin/staff", "err", "UID tidak valid.")
		return
	}
	a.hub.Remove(uid)
	a.auditRequest(r, "card.dismiss", "card", uid, "pending dibuang")
	redirectMsg(w, r, "/admin/staff", "msg", "Kartu pending "+uid+" dibuang.")
}

func (a *App) staffSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/staff", "err", "Form tidak valid.")
		return
	}
	id := int64(parseIntDefault(r.FormValue("id"), 0))
	name := strings.TrimSpace(r.FormValue("name"))
	uid := service.NormalizeUID(r.FormValue("uid"))
	phone := strings.TrimSpace(r.FormValue("phone"))
	employeeCode := strings.TrimSpace(r.FormValue("employee_code"))
	position := strings.TrimSpace(r.FormValue("position"))
	joinDate := strings.TrimSpace(r.FormValue("join_date"))
	active := r.FormValue("active") != "0"

	if len(name) < 2 {
		redirectMsg(w, r, "/admin/staff", "err", "Nama minimal 2 karakter.")
		return
	}
	if len(uid) < 4 || len(uid) > 32 {
		redirectMsg(w, r, "/admin/staff", "err", "UID kartu harus 4-32 karakter.")
		return
	}

	var err error
	staffID := id
	if id > 0 {
		err = a.store.UpdateStaff(r.Context(), id, uid, name, phone, employeeCode, position, joinDate, active)
	} else {
		staffID, err = a.store.CreateStaff(r.Context(), uid, name, phone, employeeCode, position, joinDate)
	}
	if err != nil {
		slog.Error("simpan staf", "err", err)
		redirectMsg(w, r, "/admin/staff", "err", "Gagal menyimpan staf. Pastikan UID belum dipakai.")
		return
	}

	a.hub.Remove(uid)
	action := "staff.create"
	if id > 0 {
		action = "staff.update"
	}
	detail := name + " (" + uid + ")"
	if position != "" {
		detail += " · " + position
	}
	a.auditRequest(r, action, "staff", strconv.FormatInt(staffID, 10), detail)
	redirectMsg(w, r, "/admin/staff", "msg", "Staf "+name+" tersimpan.")
}

func (a *App) staffDelete(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/staff", "err", "Form tidak valid.")
		return
	}
	id := int64(parseIntDefault(r.FormValue("id"), 0))
	if id <= 0 {
		redirectMsg(w, r, "/admin/staff", "err", "Staf tidak ditemukan.")
		return
	}
	staff, err := a.store.GetStaff(r.Context(), id)
	if err != nil || staff == nil {
		redirectMsg(w, r, "/admin/staff", "err", "Staf tidak ditemukan.")
		return
	}
	// Hapus permanen: wajib ketik ulang UID kartu sebagai konfirmasi.
	if !confirmMatchesUID(r.FormValue("confirm"), staff.UID) {
		redirectMsg(w, r, fmt.Sprintf("/admin/staff?edit=%d", id), "err",
			"Ketik UID kartu ("+staff.UID+") untuk konfirmasi hapus permanen.")
		return
	}
	attendance, schedules, err := a.store.DeleteStaff(r.Context(), id)
	if err != nil {
		slog.Error("hapus staf", "err", err)
		redirectMsg(w, r, "/admin/staff", "err", "Gagal menghapus staf.")
		return
	}
	a.auditRequest(r, "staff.delete", "staff", strconv.FormatInt(id, 10),
		fmt.Sprintf("hapus permanen %s (%s); absensi=%d jadwal=%d",
			staff.Name, staff.UID, attendance, schedules))
	redirectMsg(w, r, "/admin/staff", "msg", "Staf "+staff.Name+" dihapus permanen.")
}

func (a *App) attendancePage(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	date := normalizeDate(r.URL.Query().Get("date"))
	day, _ := time.Parse("2006-01-02", date)

	status := r.URL.Query().Get("status")
	switch status {
	case "hadir", "sakit", "izin", "cuti":
	default:
		status = ""
	}
	q := strings.TrimSpace(r.URL.Query().Get("q"))
	rows, err := a.store.ListAttendanceFiltered(ctx, date, status, q)
	if err != nil {
		http.Error(w, "gagal memuat absensi", http.StatusInternalServerError)
		return
	}
	overview, _ := a.store.TodayOverview(ctx, date)
	var missing []domain.StaffStatus
	for _, o := range overview {
		if o.Status == "" {
			missing = append(missing, o)
		}
	}
	// Polling 5 detik dari app.js hanya meminta tabel catatan + daftar belum tercatat.
	if r.URL.Query().Get("frag") == "rows" {
		a.render.fragment(w, "attendance", "rows", map[string]any{
			"Date": date, "DateLabel": dateLong(day), "Rows": rows, "Missing": missing,
		})
		return
	}
	staff, err := a.store.ListStaff(ctx)
	if err != nil {
		http.Error(w, "gagal memuat staf", http.StatusInternalServerError)
		return
	}
	st, err := a.store.GetSettings(ctx)
	if err != nil {
		slog.Error("absensi: settings", "err", err)
	}

	staffID := int64(parseIntDefault(r.URL.Query().Get("staff"), 0))
	var selected *domain.Attendance
	var selectedName string
	if staffID > 0 {
		selected, _ = a.store.GetAttendance(ctx, staffID, date)
		for _, s := range staff {
			if s.ID == staffID {
				selectedName = s.Name
				break
			}
		}
	}

	data := a.base(r, "Absensi", "attendance")
	data["Date"] = date
	data["DateLabel"] = dateLong(day)
	data["Rows"] = rows
	data["Staff"] = staff
	data["Settings"] = st
	data["Q"] = q
	data["StatusFilter"] = status
	data["Missing"] = missing
	data["Selected"] = selected
	data["SelectedStaffID"] = staffID
	data["SelectedName"] = selectedName
	data["SelectedStatus"] = "hadir"
	if selected != nil {
		data["SelectedStatus"] = selected.Status
	}
	a.render.page(w, "attendance", data)
}

func (a *App) attendanceSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/attendance", "err", "Form tidak valid.")
		return
	}
	ctx := r.Context()
	date := normalizeDate(r.FormValue("date"))
	staffID := int64(parseIntDefault(r.FormValue("staff_id"), 0))
	status := strings.ToLower(strings.TrimSpace(r.FormValue("status")))
	note := strings.TrimSpace(r.FormValue("note"))
	back := "/admin/attendance?" + url.Values{"date": {date}, "staff": {strconv.FormatInt(staffID, 10)}}.Encode()

	if staffID <= 0 {
		redirectMsg(w, r, "/admin/attendance?"+url.Values{"date": {date}}.Encode(), "err", "Pilih staf terlebih dahulu.")
		return
	}
	switch status {
	case "hadir", "sakit", "izin", "cuti":
	default:
		redirectMsg(w, r, back, "err", "Status tidak dikenal.")
		return
	}

	var checkIn, checkOut *time.Time
	late, early := 0, 0

	if status == "hadir" {
		jamMasuk := strings.TrimSpace(r.FormValue("check_in"))
		if jamMasuk == "" {
			redirectMsg(w, r, back, "err", "Jam masuk wajib untuk status hadir.")
			return
		}
		in, err := atDate(date, jamMasuk, a.cfg.Loc)
		if err != nil {
			redirectMsg(w, r, back, "err", "Jam masuk tidak valid.")
			return
		}
		checkIn = &in

		if jamPulang := strings.TrimSpace(r.FormValue("check_out")); jamPulang != "" {
			out, err := atDate(date, jamPulang, a.cfg.Loc)
			if err != nil {
				redirectMsg(w, r, back, "err", "Jam pulang tidak valid.")
				return
			}
			if !out.After(in) {
				redirectMsg(w, r, back, "err", "Jam pulang harus setelah jam masuk.")
				return
			}
			checkOut = &out
		}

		st, err := a.store.GetSettings(ctx)
		if err != nil {
			redirectMsg(w, r, back, "err", "Gagal membaca pengaturan jam kerja.")
			return
		}
		if sc, err := a.store.GetSchedule(ctx, staffID, date); err == nil && sc != nil && sc.Kind == "kerja" {
			st.JamMasuk = sc.StartTime
			st.JamPulang = sc.EndTime
		}
		late = service.LateMinutes(in, st)
		if checkOut != nil {
			early = service.EarlyMinutes(*checkOut, st)
		}
	}

	admin := middleware.AdminFrom(r)
	if err := a.store.UpsertManual(ctx, staffID, date, status, checkIn, checkOut, late, early, note, &admin.ID); err != nil {
		slog.Error("simpan absensi manual", "err", err)
		redirectMsg(w, r, back, "err", "Gagal menyimpan absensi.")
		return
	}
	a.auditRequest(r, "attendance.manual", "attendance", strconv.FormatInt(staffID, 10),
		date+" "+status+" note="+note)
	redirectMsg(w, r, back, "msg", "Absensi tersimpan.")
}

func (a *App) attendanceDelete(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/attendance", "err", "Form tidak valid.")
		return
	}
	date := normalizeDate(r.FormValue("date"))
	staffID := int64(parseIntDefault(r.FormValue("staff_id"), 0))
	if staffID > 0 {
		if err := a.store.DeleteAttendance(r.Context(), staffID, date); err != nil {
			slog.Error("hapus absensi", "err", err)
			redirectMsg(w, r, "/admin/attendance?date="+date, "err", "Gagal menghapus catatan.")
			return
		}
		a.auditRequest(r, "attendance.delete", "attendance", strconv.FormatInt(staffID, 10), date)
	}
	redirectMsg(w, r, "/admin/attendance?date="+date, "msg", "Catatan absensi dihapus.")
}

func (a *App) settingsPage(w http.ResponseWriter, r *http.Request) {
	st, err := a.store.GetSettings(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat pengaturan", http.StatusInternalServerError)
		return
	}
	data := a.base(r, "Pengaturan", "settings")
	data["Settings"] = st
	a.render.page(w, "settings", data)
}

func (a *App) settingsSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/settings", "err", "Form tidak valid.")
		return
	}
	st := domain.Settings{
		JamMasuk:        strings.TrimSpace(r.FormValue("jam_masuk")),
		ToleransiMenit:  parseIntDefault(r.FormValue("toleransi"), -1),
		JamPulang:       strings.TrimSpace(r.FormValue("jam_pulang")),
		CooldownSeconds: parseIntDefault(r.FormValue("cooldown"), -1),
		ClinicName:      strings.TrimSpace(r.FormValue("clinic_name")),
		Address:         strings.TrimSpace(r.FormValue("address")),
		Phone:           strings.TrimSpace(r.FormValue("phone")),
		ReportSignature: strings.TrimSpace(r.FormValue("report_signature")),
		PublicWelcome:   strings.TrimSpace(r.FormValue("public_welcome")),
		PublicTagline:   strings.TrimSpace(r.FormValue("public_tagline")),
		PublicShowName:  r.FormValue("public_show_name") != "",
		PublicNote:      strings.TrimSpace(r.FormValue("public_note")),
	}
	if len(st.ClinicName) < 2 {
		redirectMsg(w, r, "/admin/settings", "err", "Nama klinik minimal 2 karakter.")
		return
	}
	if st.PublicWelcome == "" {
		st.PublicWelcome = "Selamat datang di " + st.ClinicName
	}
	if st.PublicTagline == "" {
		st.PublicTagline = "Klinik Gigi & Perawatan Mulut"
	}
	if st.PublicNote == "" {
		st.PublicNote = "Data absensi hanya digunakan untuk internal klinik."
	}
	masuk, err := service.ParseHHMM(st.JamMasuk)
	if err != nil {
		redirectMsg(w, r, "/admin/settings", "err", "Jam masuk tidak valid.")
		return
	}
	pulang, err := service.ParseHHMM(st.JamPulang)
	if err != nil {
		redirectMsg(w, r, "/admin/settings", "err", "Jam pulang tidak valid.")
		return
	}
	if pulang <= masuk {
		redirectMsg(w, r, "/admin/settings", "err", "Jam pulang harus setelah jam masuk.")
		return
	}
	if st.ToleransiMenit < 0 || st.ToleransiMenit > 240 {
		redirectMsg(w, r, "/admin/settings", "err", "Toleransi harus 0-240 menit.")
		return
	}
	if st.CooldownSeconds < 10 || st.CooldownSeconds > 600 {
		redirectMsg(w, r, "/admin/settings", "err", "Cooldown harus 10-600 detik.")
		return
	}
	if err := a.store.UpdateSettings(r.Context(), st); err != nil {
		slog.Error("simpan pengaturan", "err", err)
		redirectMsg(w, r, "/admin/settings", "err", "Gagal menyimpan pengaturan.")
		return
	}
	a.auditRequest(r, "settings.update", "clinic_settings", "1",
		"klinik "+st.ClinicName+"; masuk "+st.JamMasuk+" toleransi "+strconv.Itoa(st.ToleransiMenit)+
			" pulang "+st.JamPulang+" cooldown "+strconv.Itoa(st.CooldownSeconds))
	redirectMsg(w, r, "/admin/settings", "msg", "Pengaturan jam kerja tersimpan.")
}

// Dipakai tombol hapus permanen staf: ketik ulang UID kartu sebagai konfirmasi.
func confirmMatchesUID(input, uid string) bool {
	return strings.EqualFold(strings.TrimSpace(input), uid)
}

func redirectMsg(w http.ResponseWriter, r *http.Request, path, key, msg string) {
	sep := "?"
	if strings.Contains(path, "?") {
		sep = "&"
	}
	http.Redirect(w, r, path+sep+url.Values{key: {msg}}.Encode(), http.StatusSeeOther)
}
