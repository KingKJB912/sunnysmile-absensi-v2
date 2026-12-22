package handler

import (
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	"sunnysmile/internal/domain"
	"sunnysmile/internal/service"
)

func (a *App) schedulePage(w http.ResponseWriter, r *http.Request) {
	start := weekStartFrom(r.URL.Query().Get("week"), a.cfg.Loc)
	end := start.AddDate(0, 0, 7)
	startStr := start.Format("2006-01-02")
	endStr := end.Format("2006-01-02")

	schedules, err := a.store.ListSchedules(r.Context(), startStr, endStr)
	if err != nil {
		slog.Error("jadwal", "err", err)
	}
	allStaff, err := a.store.ListStaff(r.Context())
	if err != nil {
		http.Error(w, "gagal memuat staf", http.StatusInternalServerError)
		return
	}
	var staff []domain.Staff
	for _, s := range allStaff {
		if s.Active {
			staff = append(staff, s)
		}
	}
	holidays, _ := a.store.ListHolidays(r.Context(), startStr, endStr)

	data := a.base(r, "Jadwal Kerja", "schedule")
	data["WeekStart"] = startStr
	data["WeekEnd"] = endStr
	data["PrevWeek"] = start.AddDate(0, 0, -7).Format("2006-01-02")
	data["NextWeek"] = end.Format("2006-01-02")
	data["WeekLabel"] = start.Format("02 Jan") + " – " + end.AddDate(0, 0, -1).Format("02 Jan 2006")
	data["Schedules"] = schedules
	data["Staff"] = staff
	data["Holidays"] = holidays
	data["Today"] = a.today()
	a.render.page(w, "schedule", data)
}

func (a *App) scheduleSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/schedule", "err", "Form tidak valid.")
		return
	}
	staffID := int64(parseIntDefault(r.FormValue("staff_id"), 0))
	date := normalizeDate(r.FormValue("date"))
	start := strings.TrimSpace(r.FormValue("start_time"))
	end := strings.TrimSpace(r.FormValue("end_time"))
	kind := r.FormValue("kind")
	note := strings.TrimSpace(r.FormValue("note"))
	back := "/admin/schedule?week=" + weekStartFrom(date, a.cfg.Loc).Format("2006-01-02")

	if staffID <= 0 {
		redirectMsg(w, r, back, "err", "Pilih staf terlebih dahulu.")
		return
	}
	if kind != "kerja" && kind != "libur" {
		redirectMsg(w, r, back, "err", "Jenis jadwal tidak valid.")
		return
	}
	startMin, err1 := service.ParseHHMM(start)
	endMin, err2 := service.ParseHHMM(end)
	if err1 != nil || err2 != nil || endMin <= startMin {
		redirectMsg(w, r, back, "err", "Jam mulai/selesai tidak valid.")
		return
	}
	if err := a.store.UpsertSchedule(r.Context(), staffID, date, start, end, kind, note); err != nil {
		slog.Error("simpan jadwal", "err", err)
		redirectMsg(w, r, back, "err", "Gagal menyimpan jadwal.")
		return
	}
	a.auditRequest(r, "schedule.save", "schedule", strconv.FormatInt(staffID, 10), date+" "+kind+" "+start+"-"+end)
	redirectMsg(w, r, back, "msg", "Jadwal disimpan.")
}

func (a *App) scheduleDelete(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/schedule", "err", "Form tidak valid.")
		return
	}
	staffID := int64(parseIntDefault(r.FormValue("staff_id"), 0))
	date := normalizeDate(r.FormValue("date"))
	back := "/admin/schedule?week=" + weekStartFrom(date, a.cfg.Loc).Format("2006-01-02")
	if staffID > 0 {
		if err := a.store.DeleteSchedule(r.Context(), staffID, date); err != nil {
			redirectMsg(w, r, back, "err", "Gagal menghapus jadwal.")
			return
		}
		a.auditRequest(r, "schedule.delete", "schedule", strconv.FormatInt(staffID, 10), date)
	}
	redirectMsg(w, r, back, "msg", "Jadwal dihapus.")
}

func (a *App) holidaysPage(w http.ResponseWriter, r *http.Request) {
	year := parseIntDefault(r.URL.Query().Get("year"), time.Now().In(a.cfg.Loc).Year())
	if year < 2020 || year > 2100 {
		year = time.Now().In(a.cfg.Loc).Year()
	}
	from := time.Date(year, 1, 1, 0, 0, 0, 0, a.cfg.Loc)
	to := from.AddDate(1, 0, 0)
	list, err := a.store.ListHolidays(r.Context(), from.Format("2006-01-02"), to.Format("2006-01-02"))
	if err != nil {
		slog.Error("hari libur", "err", err)
	}
	data := a.base(r, "Hari Libur", "holidays")
	data["Holidays"] = list
	data["Year"] = year
	data["PrevYear"] = year - 1
	data["NextYear"] = year + 1
	a.render.page(w, "holidays", data)
}

func (a *App) holidaysSave(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/holidays", "err", "Form tidak valid.")
		return
	}
	date := normalizeDate(r.FormValue("date"))
	name := strings.TrimSpace(r.FormValue("name"))
	year := date[:4]
	if len(name) < 2 {
		redirectMsg(w, r, "/admin/holidays?year="+year, "err", "Nama hari libur minimal 2 karakter.")
		return
	}
	if err := a.store.UpsertHoliday(r.Context(), date, name); err != nil {
		slog.Error("simpan hari libur", "err", err)
		redirectMsg(w, r, "/admin/holidays?year="+year, "err", "Gagal menyimpan hari libur.")
		return
	}
	a.auditRequest(r, "holiday.save", "holiday", date, name)
	redirectMsg(w, r, "/admin/holidays?year="+year, "msg", "Hari libur disimpan.")
}

func (a *App) holidaysDelete(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/holidays", "err", "Form tidak valid.")
		return
	}
	date := normalizeDate(r.FormValue("date"))
	year := date[:4]
	if err := a.store.DeleteHoliday(r.Context(), date); err != nil {
		redirectMsg(w, r, "/admin/holidays?year="+year, "err", "Gagal menghapus hari libur.")
		return
	}
	a.auditRequest(r, "holiday.delete", "holiday", date, date)
	redirectMsg(w, r, "/admin/holidays?year="+year, "msg", "Hari libur dihapus.")
}
