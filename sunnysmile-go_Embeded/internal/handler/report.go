package handler

import (
	"encoding/csv"
	"fmt"
	"log/slog"
	"math"
	"net/http"
	"strconv"
	"strings"

	"github.com/xuri/excelize/v2"

	"sunnysmile/internal/domain"
)

func (a *App) monthData(r *http.Request) (string, []domain.ReportRow, domain.ReportRow, error) {
	month := normalizeMonth(r.URL.Query().Get("month"))
	from, to := monthRange(month)
	rows, err := a.store.MonthReport(r.Context(), from, to, a.today())
	if err != nil {
		return month, nil, domain.ReportRow{}, err
	}

	var total domain.ReportRow
	for i := range rows {
		row := &rows[i]
		present := row.Hadir + row.Sakit + row.Izin + row.Cuti
		row.Alpha = row.ScheduledDays - present
		if row.Alpha < 0 {
			row.Alpha = 0
		}
		if row.ScheduledDays > 0 {
			row.Rate = math.Round(float64(row.Hadir)/float64(row.ScheduledDays)*1000) / 10
			if row.Rate > 100 {
				row.Rate = 100
			}
		}

		total.Hadir += row.Hadir
		total.Sakit += row.Sakit
		total.Izin += row.Izin
		total.Cuti += row.Cuti
		total.LateDays += row.LateDays
		total.LateMinutes += row.LateMinutes
		total.EarlyDays += row.EarlyDays
		total.EarlyMinutes += row.EarlyMinutes
		total.TotalHours += row.TotalHours
		total.ScheduledDays += row.ScheduledDays
		total.Alpha += row.Alpha
	}
	total.TotalHours = math.Round(total.TotalHours*100) / 100
	if total.ScheduledDays > 0 {
		total.Rate = math.Round(float64(total.Hadir)/float64(total.ScheduledDays)*1000) / 10
		if total.Rate > 100 {
			total.Rate = 100
		}
	}
	return month, rows, total, nil
}

func (a *App) reportPage(w http.ResponseWriter, r *http.Request) {
	month, rows, total, err := a.monthData(r)
	if err != nil {
		slog.Error("rekap", "err", err)
		http.Error(w, "gagal memuat rekap", http.StatusInternalServerError)
		return
	}
	settings, _ := a.store.GetSettings(r.Context())
	data := a.base(r, "Rekap", "report")
	data["Month"] = month
	data["MonthLabel"] = monthLong(month)
	data["Rows"] = rows
	data["Totals"] = total
	data["Settings"] = settings
	a.render.page(w, "report", data)
}

func (a *App) reportCSV(w http.ResponseWriter, r *http.Request) {
	month, rows, total, err := a.monthData(r)
	if err != nil {
		http.Error(w, "gagal memuat rekap", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/csv; charset=utf-8")
	w.Header().Set("Content-Disposition", `attachment; filename="rekap-sunnysmile-`+month+`.csv"`)
	_, _ = w.Write([]byte{0xEF, 0xBB, 0xBF}) // BOM agar Excel membaca UTF-8

	cw := csv.NewWriter(w)
	_ = cw.Write([]string{
		"Nama", "Jabatan", "Jadwal", "Hadir", "Sakit", "Izin", "Cuti", "Alpha", "Kehadiran (%)",
		"Terlambat (hari)", "Total terlambat (menit)",
		"Pulang cepat (hari)", "Total pulang cepat (menit)",
		"Total jam kerja",
	})
	for _, row := range rows {
		_ = cw.Write([]string{
			csvCell(row.Name),
			csvCell(row.Position),
			strconv.Itoa(row.ScheduledDays),
			strconv.Itoa(row.Hadir),
			strconv.Itoa(row.Sakit),
			strconv.Itoa(row.Izin),
			strconv.Itoa(row.Cuti),
			strconv.Itoa(row.Alpha),
			fmt.Sprintf("%.1f", row.Rate),
			strconv.Itoa(row.LateDays),
			strconv.Itoa(row.LateMinutes),
			strconv.Itoa(row.EarlyDays),
			strconv.Itoa(row.EarlyMinutes),
			fmt.Sprintf("%.2f", row.TotalHours),
		})
	}
	_ = cw.Write([]string{
		"Total", "",
		strconv.Itoa(total.ScheduledDays),
		strconv.Itoa(total.Hadir),
		strconv.Itoa(total.Sakit),
		strconv.Itoa(total.Izin),
		strconv.Itoa(total.Cuti),
		strconv.Itoa(total.Alpha),
		fmt.Sprintf("%.1f", total.Rate),
		strconv.Itoa(total.LateDays),
		strconv.Itoa(total.LateMinutes),
		strconv.Itoa(total.EarlyDays),
		strconv.Itoa(total.EarlyMinutes),
		fmt.Sprintf("%.2f", total.TotalHours),
	})
	cw.Flush()
}

func (a *App) reportXLSX(w http.ResponseWriter, r *http.Request) {
	month, rows, total, err := a.monthData(r)
	if err != nil {
		http.Error(w, "gagal memuat rekap", http.StatusInternalServerError)
		return
	}

	f := excelize.NewFile()
	const sheet = "Rekap"
	if err := f.SetSheetName("Sheet1", sheet); err != nil {
		http.Error(w, "gagal membuat Excel", http.StatusInternalServerError)
		return
	}
	f.SetActiveSheet(0)

	header := []interface{}{
		"Nama", "Jabatan", "Jadwal", "Hadir", "Sakit", "Izin", "Cuti", "Alpha",
		"Kehadiran (%)", "Terlambat (hari)", "Total terlambat (menit)",
		"Pulang cepat (hari)", "Total pulang cepat (menit)", "Total jam kerja",
	}
	_ = f.SetSheetRow(sheet, "A1", &header)

	for i, row := range rows {
		values := []interface{}{
			row.Name, row.Position, row.ScheduledDays, row.Hadir, row.Sakit,
			row.Izin, row.Cuti, row.Alpha, row.Rate, row.LateDays, row.LateMinutes,
			row.EarlyDays, row.EarlyMinutes, row.TotalHours,
		}
		cell, _ := excelize.CoordinatesToCellName(1, i+2)
		_ = f.SetSheetRow(sheet, cell, &values)
	}

	totalRow := len(rows) + 2
	totals := []interface{}{
		"Total", "", total.ScheduledDays, total.Hadir, total.Sakit, total.Izin,
		total.Cuti, total.Alpha, total.Rate, total.LateDays, total.LateMinutes,
		total.EarlyDays, total.EarlyMinutes, total.TotalHours,
	}
	totalCell, _ := excelize.CoordinatesToCellName(1, totalRow)
	_ = f.SetSheetRow(sheet, totalCell, &totals)

	headerStyle, _ := f.NewStyle(&excelize.Style{
		Font:      &excelize.Font{Bold: true, Color: "FFFFFF"},
		Fill:      excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"0F8A5F"}},
		Alignment: &excelize.Alignment{Horizontal: "center", Vertical: "center"},
	})
	totalStyle, _ := f.NewStyle(&excelize.Style{
		Font: &excelize.Font{Bold: true},
		Fill: excelize.Fill{Type: "pattern", Pattern: 1, Color: []string{"E8F5EF"}},
	})
	_ = f.SetRowStyle(sheet, 1, 1, headerStyle)
	_ = f.SetRowStyle(sheet, totalRow, totalRow, totalStyle)
	_ = f.SetColWidth(sheet, "A", "A", 24)
	_ = f.SetColWidth(sheet, "B", "B", 22)
	_ = f.SetColWidth(sheet, "C", "N", 13)
	_ = f.SetPanes(sheet, &excelize.Panes{Freeze: true, YSplit: 1, TopLeftCell: "A2", ActivePane: "bottomLeft"})

	buf, err := f.WriteToBuffer()
	if err != nil {
		http.Error(w, "gagal membuat Excel", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/vnd.openxmlformats-officedocument.spreadsheetml.sheet")
	w.Header().Set("Content-Disposition", `attachment; filename="rekap-sunnysmile-`+month+`.xlsx"`)
	_, _ = w.Write(buf.Bytes())
}

func (a *App) reportDelete(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		redirectMsg(w, r, "/admin/report", "err", "Form tidak valid.")
		return
	}
	month := normalizeMonth(r.FormValue("month"))
	from, to := monthRange(month)
	count, err := a.store.DeleteAttendanceMonth(r.Context(), from, to)
	if err != nil {
		slog.Error("hapus rekap", "err", err)
		redirectMsg(w, r, "/admin/report?month="+month, "err", "Gagal menghapus rekap.")
		return
	}
	a.auditRequest(r, "report.delete", "report", month,
		fmt.Sprintf("%d baris absensi dihapus", count))
	redirectMsg(w, r, "/admin/report?month="+month, "msg",
		fmt.Sprintf("Rekap %s dihapus (%d baris).", month, count))
}

// csvCell mencegah formula injection saat CSV dibuka di Excel/Sheets.
func csvCell(s string) string {
	if s == "" {
		return s
	}
	if strings.ContainsRune("=+-@\t\r", rune(s[0])) {
		return "'" + s
	}
	return s
}
