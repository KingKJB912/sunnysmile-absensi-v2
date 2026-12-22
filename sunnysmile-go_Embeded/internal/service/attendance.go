// Package service berisi aturan bisnis absensi (server = sumber kebenaran).
package service

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"

	"sunnysmile/internal/domain"
	"sunnysmile/internal/repo"
)

var ErrUnknownCard = errors.New("kartu belum terdaftar")

// Batas minimal sejak check-in sebelum tap berikutnya dianggap pulang
// (bila payload tidak membawa arah).
const minWorkDuration = 4 * time.Hour

type Service struct {
	store *repo.Store
	loc   *time.Location
}

func New(store *repo.Store, loc *time.Location) *Service {
	return &Service{store: store, loc: loc}
}

type ScanInput struct {
	UID    string
	Arah   string // "masuk" | "pulang" | "" (inferensi)
	Device string
	At     time.Time
}

type ScanResult struct {
	Kind       string // masuk | pulang | dup | done | manual
	Line1      string
	Line2      string
	Name       string
	Status     string
	Late       int
	Early      int
	RecordedAt time.Time
	CheckIn    *time.Time
	CheckOut   *time.Time
}

func (s *Service) Scan(ctx context.Context, in ScanInput) (*ScanResult, error) {
	uid := NormalizeUID(in.UID)
	if uid == "" {
		return nil, errors.New("uid wajib diisi")
	}

	staff, err := s.store.GetStaffByUID(ctx, uid)
	if err != nil {
		return nil, err
	}
	if staff == nil {
		return nil, ErrUnknownCard
	}

	st, err := s.store.GetSettings(ctx)
	if err != nil {
		return nil, err
	}

	at := in.At
	if at.IsZero() {
		at = time.Now()
	}
	at = at.In(s.loc)
	workDate := at.Format("2006-01-02")

	// Jadwal per tanggal menang atas jam klinik default.
	effective := st
	if sc, err := s.store.GetSchedule(ctx, staff.ID, workDate); err == nil && sc != nil && sc.Kind == "kerja" {
		effective.JamMasuk = sc.StartTime
		effective.JamPulang = sc.EndTime
	}

	res := &ScanResult{Name: staff.Name, Status: "hadir", RecordedAt: at}
	err = s.store.InTx(ctx, func(tx pgx.Tx) error {
		if err := s.store.LockUID(ctx, tx, uid); err != nil {
			return err
		}
		row, err := s.store.LockAttendance(ctx, tx, staff.ID, workDate)
		if err != nil {
			return err
		}

		if row == nil {
			late := LateMinutes(at, effective)
			if err := s.store.InsertCheckIn(ctx, tx, staff.ID, workDate, at, late, in.Device); err != nil {
				return err
			}
			res.Kind = "masuk"
			res.Late = late
			checkIn := at
			res.CheckIn = &checkIn
			return nil
		}

		res.CheckIn, res.CheckOut = row.CheckIn, row.CheckOut
		res.Late, res.Early = row.LateMinutes, row.EarlyMinutes

		// Status manual admin (sakit/izin/cuti) tidak boleh ditimpa tap kartu.
		if row.Status != "hadir" {
			res.Kind = "manual"
			res.Status = row.Status
			return nil
		}

		last := row.CheckIn
		if row.CheckOut != nil {
			last = row.CheckOut
		}
		cooldown := time.Duration(st.CooldownSeconds) * time.Second
		if last != nil && absDuration(at.Sub(*last)) < cooldown {
			res.Kind = "dup"
			return nil
		}
		if row.CheckOut != nil {
			res.Kind = "done"
			return nil
		}
		if row.CheckIn == nil {
			// Baris hadir tanpa jam masuk (data lama) — jangan crash, minta koreksi admin.
			res.Kind = "dup"
			return nil
		}

		if ShouldCheckOut(in.Arah, at, *row.CheckIn, effective) {
			early := EarlyMinutes(at, effective)
			if err := s.store.UpdateCheckOut(ctx, tx, row.ID, at, early, in.Device); err != nil {
				return err
			}
			res.Kind = "pulang"
			res.Early = early
			checkOut := at
			res.CheckOut = &checkOut
			return nil
		}

		res.Kind = "dup-in"
		return nil
	})
	if err != nil {
		return nil, err
	}

	res.Line1 = Truncate(res.Name, 16)
	res.Line2 = resultLine(res, at)
	return res, nil
}

// ── Aturan bisnis murni (diuji unit) ──

func LateMinutes(at time.Time, st domain.Settings) int {
	start, err := ParseHHMM(st.JamMasuk)
	if err != nil {
		start = 7*60 + 30
	}
	now := at.Hour()*60 + at.Minute()
	return max(0, now-(start+st.ToleransiMenit))
}

func EarlyMinutes(at time.Time, st domain.Settings) int {
	end, err := ParseHHMM(st.JamPulang)
	if err != nil {
		end = 17 * 60
	}
	now := at.Hour()*60 + at.Minute()
	return max(0, end-now)
}

// Hanya arah "pulang" yang eksplisit. Firmware lama selalu mengirim "masuk",
// jadi nilai itu diperlakukan sama dengan kosong dan tetap diinferensi.
func ShouldCheckOut(arah string, at, checkIn time.Time, st domain.Settings) bool {
	// Jam pulang tidak boleh mendahului jam masuk (mencegah total jam negatif).
	if !at.After(checkIn) {
		return false
	}
	if arah == "pulang" {
		return true
	}
	if at.Sub(checkIn) >= minWorkDuration {
		return true
	}
	end, err := ParseHHMM(st.JamPulang)
	if err != nil {
		end = 17 * 60
	}
	return at.Hour()*60+at.Minute() >= end
}

func ParseHHMM(s string) (int, error) {
	h, m, ok := strings.Cut(strings.TrimSpace(s), ":")
	if !ok {
		return 0, fmt.Errorf("format jam tidak valid: %q", s)
	}
	hh, err1 := strconv.Atoi(h)
	mm, err2 := strconv.Atoi(m)
	if err1 != nil || err2 != nil || hh < 0 || hh > 23 || mm < 0 || mm > 59 {
		return 0, fmt.Errorf("format jam tidak valid: %q", s)
	}
	return hh*60 + mm, nil
}

func NormalizeUID(uid string) string {
	return strings.Map(func(r rune) rune {
		switch {
		case r >= '0' && r <= '9', r >= 'A' && r <= 'Z', r >= 'a' && r <= 'z':
			return r
		default:
			return -1
		}
	}, strings.ToUpper(strings.TrimSpace(uid)))
}

func Truncate(s string, n int) string {
	r := []rune(s)
	if len(r) <= n {
		return s
	}
	return string(r[:n])
}

func resultLine(res *ScanResult, at time.Time) string {
	switch res.Kind {
	case "masuk":
		line := "Masuk " + at.Format("15:04")
		if res.Late > 0 {
			line += fmt.Sprintf(" +%d", res.Late)
		}
		return Truncate(line, 16)
	case "pulang":
		line := "Pulang " + at.Format("15:04")
		if res.Early > 0 {
			line += fmt.Sprintf(" -%d", res.Early)
		}
		return Truncate(line, 16)
	case "dup":
		return "Sudah absen"
	case "dup-in":
		return "Sudah masuk"
	case "done":
		return "Pulang tercatat"
	case "manual":
		return "Status: " + strings.ToUpper(res.Status)
	}
	return "Tercatat"
}

func absDuration(d time.Duration) time.Duration {
	if d < 0 {
		return -d
	}
	return d
}
