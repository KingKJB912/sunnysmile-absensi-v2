// Package repo adalah akses data PostgreSQL via pgx.
package repo

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"sunnysmile/internal/domain"
)

type Store struct {
	pool *pgxpool.Pool
}

func New(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) InTx(ctx context.Context, fn func(pgx.Tx) error) error {
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return err
	}
	if err := fn(tx); err != nil {
		_ = tx.Rollback(ctx)
		return err
	}
	return tx.Commit(ctx)
}

func (s *Store) LockUID(ctx context.Context, tx pgx.Tx, uid string) error {
	_, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(hashtext($1))", uid)
	return err
}

// ── PENGATURAN ──
func (s *Store) GetSettings(ctx context.Context) (domain.Settings, error) {
	var st domain.Settings
	err := s.pool.QueryRow(ctx, `
		SELECT jam_masuk, toleransi_menit, jam_pulang, cooldown_seconds,
		       COALESCE(clinic_name, ''), COALESCE(address, ''),
		       COALESCE(phone, ''), COALESCE(report_signature, ''),
		       COALESCE(public_welcome, ''), COALESCE(public_tagline, ''),
		       COALESCE(public_show_name, true), COALESCE(public_note, '')
		FROM clinic_settings WHERE id = 1`).
		Scan(&st.JamMasuk, &st.ToleransiMenit, &st.JamPulang, &st.CooldownSeconds,
			&st.ClinicName, &st.Address, &st.Phone, &st.ReportSignature,
			&st.PublicWelcome, &st.PublicTagline, &st.PublicShowName, &st.PublicNote)
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.Settings{
			JamMasuk: "07:30", ToleransiMenit: 30, JamPulang: "17:00",
			CooldownSeconds: 60, ClinicName: "SunnySmile",
			PublicWelcome:  "Selamat datang di SunnySmile",
			PublicTagline:  "Klinik Gigi & Perawatan Mulut",
			PublicShowName: true,
			PublicNote:     "Data absensi hanya digunakan untuk internal klinik.",
		}, nil
	}
	return st, err
}

func (s *Store) UpdateSettings(ctx context.Context, st domain.Settings) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO clinic_settings
			(id, jam_masuk, toleransi_menit, jam_pulang, cooldown_seconds,
			 clinic_name, address, phone, report_signature,
			 public_welcome, public_tagline, public_show_name, public_note, updated_at)
		VALUES (1, $1, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, now())
		ON CONFLICT (id) DO UPDATE SET
			jam_masuk = EXCLUDED.jam_masuk,
			toleransi_menit = EXCLUDED.toleransi_menit,
			jam_pulang = EXCLUDED.jam_pulang,
			cooldown_seconds = EXCLUDED.cooldown_seconds,
			clinic_name = EXCLUDED.clinic_name,
			address = EXCLUDED.address,
			phone = EXCLUDED.phone,
			report_signature = EXCLUDED.report_signature,
			public_welcome = EXCLUDED.public_welcome,
			public_tagline = EXCLUDED.public_tagline,
			public_show_name = EXCLUDED.public_show_name,
			public_note = EXCLUDED.public_note,
			updated_at = now()`,
		st.JamMasuk, st.ToleransiMenit, st.JamPulang, st.CooldownSeconds,
		st.ClinicName, st.Address, st.Phone, st.ReportSignature,
		st.PublicWelcome, st.PublicTagline, st.PublicShowName, st.PublicNote)
	return err
}

// ── STAF ──
func (s *Store) ListStaff(ctx context.Context) ([]domain.Staff, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, uid, name, phone, employee_code, position, active, join_date
		FROM staff WHERE deleted_at IS NULL ORDER BY name`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanStaff(rows)
}

func (s *Store) ListStaffPage(ctx context.Context, q, status string, limit, offset int) ([]domain.Staff, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, uid, name, phone, employee_code, position, active, join_date FROM staff
		WHERE deleted_at IS NULL
		  AND ($1 = '' OR name ILIKE '%' || $1 || '%' OR uid ILIKE '%' || $1 || '%'
		       OR position ILIKE '%' || $1 || '%')
		  AND ($2 = 'all' OR ($2 = 'active' AND active) OR ($2 = 'inactive' AND NOT active))
		ORDER BY name LIMIT $3 OFFSET $4`, q, status, limit, offset)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	return scanStaff(rows)
}

func (s *Store) CountStaff(ctx context.Context, q, status string) (int, error) {
	var total int
	err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM staff
		WHERE deleted_at IS NULL
		  AND ($1 = '' OR name ILIKE '%' || $1 || '%' OR uid ILIKE '%' || $1 || '%'
		       OR position ILIKE '%' || $1 || '%')
		  AND ($2 = 'all' OR ($2 = 'active' AND active) OR ($2 = 'inactive' AND NOT active))`,
		q, status).Scan(&total)
	return total, err
}

func scanStaff(rows pgx.Rows) ([]domain.Staff, error) {
	var out []domain.Staff
	for rows.Next() {
		var st domain.Staff
		if err := rows.Scan(&st.ID, &st.UID, &st.Name, &st.Phone,
			&st.EmployeeCode, &st.Position, &st.Active, &st.JoinDate); err != nil {
			return nil, err
		}
		out = append(out, st)
	}
	return out, rows.Err()
}

func (s *Store) GetStaff(ctx context.Context, id int64) (*domain.Staff, error) {
	var st domain.Staff
	err := s.pool.QueryRow(ctx, `
		SELECT id, uid, name, phone, employee_code, position, active, join_date FROM staff
		WHERE id=$1 AND deleted_at IS NULL`, id).
		Scan(&st.ID, &st.UID, &st.Name, &st.Phone, &st.EmployeeCode,
			&st.Position, &st.Active, &st.JoinDate)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &st, nil
}

func (s *Store) GetStaffByUID(ctx context.Context, uid string) (*domain.Staff, error) {
	var st domain.Staff
	err := s.pool.QueryRow(ctx, `
		SELECT id, uid, name, phone, employee_code, position, active, join_date FROM staff
		WHERE uid=$1 AND active AND deleted_at IS NULL`, uid).
		Scan(&st.ID, &st.UID, &st.Name, &st.Phone, &st.EmployeeCode,
			&st.Position, &st.Active, &st.JoinDate)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &st, nil
}

func (s *Store) CreateStaff(ctx context.Context, uid, name, phone, employeeCode, position, joinDate string) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `
		INSERT INTO staff (uid, name, phone, employee_code, position, join_date)
		VALUES ($1, $2, $3, $4, $5, COALESCE(NULLIF($6, '')::date, CURRENT_DATE))
		RETURNING id`, uid, name, phone, employeeCode, position, joinDate).Scan(&id)
	return id, err
}

func (s *Store) UpdateStaff(ctx context.Context, id int64, uid, name, phone, employeeCode, position, joinDate string, active bool) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE staff SET uid=$2, name=$3, phone=$4,
			employee_code=$5, position=$6,
			join_date=COALESCE(NULLIF($7, '')::date, join_date), active=$8
		WHERE id=$1`, id, uid, name, phone, employeeCode, position, joinDate, active)
	return err
}

// DeleteStaff menghapus permanen staf. FK ON DELETE CASCADE ikut menghapus
// attendance_logs & work_schedules staf tersebut. Kembalikan jumlah baris
// riwayat yang ikut hilang untuk dicatat di audit.
func (s *Store) DeleteStaff(ctx context.Context, id int64) (attendance, schedules int, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT (SELECT count(*) FROM attendance_logs WHERE staff_id=$1),
		       (SELECT count(*) FROM work_schedules WHERE staff_id=$1)`, id).
		Scan(&attendance, &schedules)
	if err != nil {
		return 0, 0, err
	}
	_, err = s.pool.Exec(ctx, `DELETE FROM staff WHERE id=$1`, id)
	return attendance, schedules, err
}

func (s *Store) AssignCard(ctx context.Context, staffID int64, uid string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE staff SET uid=$2, updated_at=now()
		WHERE id=$1 AND deleted_at IS NULL`, staffID, uid)
	return err
}

// ── ABSENSI ──
func (s *Store) LockAttendance(ctx context.Context, tx pgx.Tx, staffID int64, workDate string) (*domain.Attendance, error) {
	var a domain.Attendance
	err := tx.QueryRow(ctx, `
		SELECT id, staff_id, work_date, status, check_in, check_out,
		       late_minutes, early_minutes, COALESCE(note, '')
		FROM attendance_logs
		WHERE staff_id=$1 AND work_date=$2::date
		FOR UPDATE`, staffID, workDate).
		Scan(&a.ID, &a.StaffID, &a.WorkDate, &a.Status, &a.CheckIn, &a.CheckOut,
			&a.LateMinutes, &a.EarlyMinutes, &a.Note)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) InsertCheckIn(ctx context.Context, tx pgx.Tx, staffID int64, workDate string, at time.Time, late int, device string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO attendance_logs
			(staff_id, work_date, status, check_in, late_minutes, check_in_device)
		VALUES ($1, $2::date, 'hadir', $3, $4, $5)`,
		staffID, workDate, at, late, device)
	return err
}

func (s *Store) UpdateCheckOut(ctx context.Context, tx pgx.Tx, id int64, at time.Time, early int, device string) error {
	_, err := tx.Exec(ctx, `
		UPDATE attendance_logs
		SET check_out=$2, early_minutes=$3, check_out_device=$4, updated_at=now()
		WHERE id=$1`, id, at, early, device)
	return err
}

func (s *Store) GetAttendance(ctx context.Context, staffID int64, workDate string) (*domain.Attendance, error) {
	var a domain.Attendance
	err := s.pool.QueryRow(ctx, `
		SELECT id, staff_id, work_date, status, check_in, check_out,
		       late_minutes, early_minutes, COALESCE(note, '')
		FROM attendance_logs WHERE staff_id=$1 AND work_date=$2::date`, staffID, workDate).
		Scan(&a.ID, &a.StaffID, &a.WorkDate, &a.Status, &a.CheckIn, &a.CheckOut,
			&a.LateMinutes, &a.EarlyMinutes, &a.Note)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) ListAttendanceByDate(ctx context.Context, workDate string) ([]domain.AttendanceRow, error) {
	return s.ListAttendanceFiltered(ctx, workDate, "", "")
}

func (s *Store) ListAttendanceFiltered(ctx context.Context, workDate, status, q string) ([]domain.AttendanceRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT a.id, a.staff_id, a.work_date, a.status, a.check_in, a.check_out,
		       a.late_minutes, a.early_minutes, COALESCE(a.note, ''),
		       st.name, st.uid
		FROM attendance_logs a
		JOIN staff st ON st.id = a.staff_id
		WHERE a.work_date = $1::date
		  AND ($2 = '' OR a.status = $2)
		  AND ($3 = '' OR st.name ILIKE '%' || $3 || '%' OR st.uid ILIKE '%' || $3 || '%')
		ORDER BY st.name`, workDate, status, q)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.AttendanceRow
	for rows.Next() {
		var r domain.AttendanceRow
		if err := rows.Scan(&r.ID, &r.StaffID, &r.WorkDate, &r.Status, &r.CheckIn,
			&r.CheckOut, &r.LateMinutes, &r.EarlyMinutes, &r.Note,
			&r.StaffName, &r.UID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) StaffHistory(ctx context.Context, staffID int64, limit int) ([]domain.AttendanceRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT a.id, a.staff_id, a.work_date, a.status, a.check_in, a.check_out,
		       a.late_minutes, a.early_minutes, COALESCE(a.note, ''),
		       st.name, st.uid
		FROM attendance_logs a
		JOIN staff st ON st.id = a.staff_id
		WHERE a.staff_id = $1
		ORDER BY a.work_date DESC LIMIT $2`, staffID, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.AttendanceRow
	for rows.Next() {
		var r domain.AttendanceRow
		if err := rows.Scan(&r.ID, &r.StaffID, &r.WorkDate, &r.Status, &r.CheckIn,
			&r.CheckOut, &r.LateMinutes, &r.EarlyMinutes, &r.Note,
			&r.StaffName, &r.UID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) TodayOverview(ctx context.Context, workDate string) ([]domain.StaffStatus, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT st.id, st.name, st.uid, COALESCE(a.status, ''),
		       a.check_in, a.check_out, COALESCE(a.late_minutes, 0), COALESCE(a.early_minutes, 0)
		FROM staff st
		LEFT JOIN attendance_logs a ON a.staff_id = st.id AND a.work_date = $1::date
		WHERE st.active
		ORDER BY st.name`, workDate)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.StaffStatus
	for rows.Next() {
		var r domain.StaffStatus
		if err := rows.Scan(&r.StaffID, &r.Name, &r.UID, &r.Status,
			&r.CheckIn, &r.CheckOut, &r.LateMinutes, &r.EarlyMinutes); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) RecentToday(ctx context.Context, workDate string, limit int) ([]domain.AttendanceRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT a.id, a.staff_id, a.work_date, a.status, a.check_in, a.check_out,
		       a.late_minutes, a.early_minutes, COALESCE(a.note, ''),
		       st.name, st.uid
		FROM attendance_logs a
		JOIN staff st ON st.id = a.staff_id
		WHERE a.work_date = $1::date
		ORDER BY COALESCE(a.check_out, a.check_in) DESC
		LIMIT $2`, workDate, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.AttendanceRow
	for rows.Next() {
		var r domain.AttendanceRow
		if err := rows.Scan(&r.ID, &r.StaffID, &r.WorkDate, &r.Status, &r.CheckIn,
			&r.CheckOut, &r.LateMinutes, &r.EarlyMinutes, &r.Note,
			&r.StaffName, &r.UID); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) UpsertManual(ctx context.Context, staffID int64, workDate, status string,
	checkIn, checkOut *time.Time, late, early int, note string, updatedBy *int64) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO attendance_logs
			(staff_id, work_date, status, check_in, check_out, late_minutes, early_minutes, note, source, updated_by)
		VALUES ($1, $2::date, $3, $4, $5, $6, $7, $8, 'manual', $9)
		ON CONFLICT (staff_id, work_date) DO UPDATE SET
			status = EXCLUDED.status,
			check_in = EXCLUDED.check_in,
			check_out = EXCLUDED.check_out,
			late_minutes = EXCLUDED.late_minutes,
			early_minutes = EXCLUDED.early_minutes,
			note = EXCLUDED.note,
			source = 'manual',
			updated_by = EXCLUDED.updated_by,
			updated_at = now()`,
		staffID, workDate, status, checkIn, checkOut, late, early, note, updatedBy)
	return err
}

func (s *Store) DeleteAttendance(ctx context.Context, staffID int64, workDate string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM attendance_logs WHERE staff_id=$1 AND work_date=$2::date`, staffID, workDate)
	return err
}

func (s *Store) MonthReport(ctx context.Context, from, to, today string) ([]domain.ReportRow, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT st.id, st.name, COALESCE(st.position, ''),
		       COUNT(*) FILTER (WHERE a.status='hadir'),
		       COUNT(*) FILTER (WHERE a.status='sakit'),
		       COUNT(*) FILTER (WHERE a.status='izin'),
		       COUNT(*) FILTER (WHERE a.status='cuti'),
		       COUNT(*) FILTER (WHERE a.status='hadir' AND a.late_minutes > 0),
		       COALESCE(SUM(a.late_minutes) FILTER (WHERE a.status='hadir'), 0)::int,
		       COUNT(*) FILTER (WHERE a.status='hadir' AND a.early_minutes > 0),
		       COALESCE(SUM(a.early_minutes) FILTER (WHERE a.status='hadir'), 0)::int,
		       COALESCE(SUM(EXTRACT(EPOCH FROM (a.check_out - a.check_in)))
		            FILTER (WHERE a.status='hadir' AND a.check_out IS NOT NULL), 0)::float8 / 3600.0,
		       (SELECT count(*) FROM work_schedules ws
		         WHERE ws.staff_id = st.id AND ws.kind = 'kerja'
		           AND ws.work_date >= $1::date AND ws.work_date < $2::date
		           AND ws.work_date <= $3::date
		           AND NOT EXISTS (SELECT 1 FROM holidays h WHERE h.date = ws.work_date))::int
		FROM staff st
		LEFT JOIN attendance_logs a
		       ON a.staff_id = st.id
		      AND a.work_date >= $1::date
		      AND a.work_date <  $2::date
		WHERE st.deleted_at IS NULL
		   OR EXISTS (SELECT 1 FROM attendance_logs a2
		               WHERE a2.staff_id = st.id
		                 AND a2.work_date >= $1::date AND a2.work_date < $2::date)
		   OR EXISTS (SELECT 1 FROM work_schedules w2
		               WHERE w2.staff_id = st.id
		                 AND w2.work_date >= $1::date AND w2.work_date < $2::date)
		GROUP BY st.id, st.name
		ORDER BY st.name`, from, to, today)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.ReportRow
	for rows.Next() {
		var r domain.ReportRow
		if err := rows.Scan(&r.StaffID, &r.Name, &r.Position, &r.Hadir, &r.Sakit, &r.Izin, &r.Cuti,
			&r.LateDays, &r.LateMinutes, &r.EarlyDays, &r.EarlyMinutes, &r.TotalHours,
			&r.ScheduledDays); err != nil {
			return nil, err
		}
		out = append(out, r)
	}
	return out, rows.Err()
}

func (s *Store) TodayTapStats(ctx context.Context, workDate string) (int, *domain.PublicTap, error) {
	var count int
	if err := s.pool.QueryRow(ctx, `
		SELECT count(*) FROM attendance_logs
		WHERE work_date=$1::date AND source='rfid'`, workDate).Scan(&count); err != nil {
		return 0, nil, err
	}

	var tap domain.PublicTap
	err := s.pool.QueryRow(ctx, `
		SELECT a.id, st.name, COALESCE(st.position, ''),
		       COALESCE(a.check_out, a.check_in)
		FROM attendance_logs a
		JOIN staff st ON st.id = a.staff_id
		WHERE a.work_date=$1::date AND a.source='rfid'
		ORDER BY COALESCE(a.check_out, a.check_in) DESC
		LIMIT 1`, workDate).
		Scan(&tap.ID, &tap.Name, &tap.Position, &tap.At)
	if errors.Is(err, pgx.ErrNoRows) {
		return count, nil, nil
	}
	if err != nil {
		return 0, nil, err
	}
	return count, &tap, nil
}

func (s *Store) DeleteAttendanceMonth(ctx context.Context, from, to string) (int64, error) {
	tag, err := s.pool.Exec(ctx, `
		DELETE FROM attendance_logs
		WHERE work_date >= $1::date AND work_date < $2::date`, from, to)
	if err != nil {
		return 0, err
	}
	return tag.RowsAffected(), nil
}

// ── ADMIN & SESI ──
func scanAdmin(row pgx.Row) (*domain.Admin, error) {
	var a domain.Admin
	err := row.Scan(&a.ID, &a.Username, &a.DisplayName, &a.Role, &a.Active,
		&a.PasswordHash, &a.PasswordChangedAt, &a.CreatedAt, &a.LastLoginAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

const adminCols = `id, username, COALESCE(display_name, ''), role, active,
	password_hash, password_changed_at, created_at, last_login_at`

func (s *Store) AdminByUsername(ctx context.Context, username string) (*domain.Admin, error) {
	return scanAdmin(s.pool.QueryRow(ctx, `SELECT `+adminCols+` FROM admins WHERE username=$1`, username))
}

func (s *Store) AdminByID(ctx context.Context, id int64) (*domain.Admin, error) {
	return scanAdmin(s.pool.QueryRow(ctx, `SELECT `+adminCols+` FROM admins WHERE id=$1`, id))
}

func (s *Store) UpsertAdmin(ctx context.Context, username, hash string) (int64, error) {
	var id int64
	err := s.pool.QueryRow(ctx, `
		INSERT INTO admins (username, password_hash, display_name) VALUES ($1, $2, $1)
		ON CONFLICT (username) DO UPDATE SET password_hash = EXCLUDED.password_hash
		RETURNING id`, username, hash).Scan(&id)
	return id, err
}

func (s *Store) TouchAdminLogin(ctx context.Context, id int64) {
	_, _ = s.pool.Exec(ctx, `UPDATE admins SET last_login_at=now() WHERE id=$1`, id)
}

func (s *Store) UpdateAdminProfile(ctx context.Context, id int64, displayName string) error {
	_, err := s.pool.Exec(ctx, `UPDATE admins SET display_name=$2 WHERE id=$1`, id, displayName)
	return err
}

func (s *Store) CreateSession(ctx context.Context, tokenHash string, adminID int64, expires time.Time, ip, userAgent string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO sessions (token_hash, admin_id, expires_at, ip, user_agent)
		VALUES ($1, $2, $3, $4, $5)`, tokenHash, adminID, expires, ip, userAgent)
	return err
}

func (s *Store) AdminBySession(ctx context.Context, tokenHash string) (*domain.Admin, error) {
	var a domain.Admin
	err := s.pool.QueryRow(ctx, `
		SELECT ad.id, ad.username, COALESCE(ad.display_name, ''), ad.role, ad.active,
		       ad.password_changed_at, ad.created_at, ad.last_login_at
		FROM sessions s
		JOIN admins ad ON ad.id = s.admin_id
		WHERE s.token_hash=$1 AND s.expires_at > now() AND ad.active`, tokenHash).
		Scan(&a.ID, &a.Username, &a.DisplayName, &a.Role, &a.Active,
			&a.PasswordChangedAt, &a.CreatedAt, &a.LastLoginAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &a, nil
}

func (s *Store) DeleteSession(ctx context.Context, tokenHash string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE token_hash=$1`, tokenHash)
	return err
}

// Ganti password: sesi lama dicabut semua, sesi baru dibuat dalam satu transaksi.
func (s *Store) ChangePassword(ctx context.Context, adminID int64, hash, tokenHash string,
	expires time.Time, ip, userAgent string) error {
	return s.InTx(ctx, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `
			UPDATE admins SET password_hash=$2, password_changed_at=now() WHERE id=$1`,
			adminID, hash); err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, `DELETE FROM sessions WHERE admin_id=$1`, adminID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO sessions (token_hash, admin_id, expires_at, ip, user_agent)
			VALUES ($1, $2, $3, $4, $5)`, tokenHash, adminID, expires, ip, userAgent)
		return err
	})
}

func (s *Store) ListSessions(ctx context.Context, adminID int64, currentTokenHash string) ([]domain.Session, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, COALESCE(user_agent, ''), COALESCE(ip, ''), created_at, expires_at,
		       (token_hash = $2)
		FROM sessions WHERE admin_id=$1 ORDER BY created_at DESC`, adminID, currentTokenHash)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Session
	for rows.Next() {
		var session domain.Session
		if err := rows.Scan(&session.ID, &session.UserAgent, &session.IP,
			&session.CreatedAt, &session.ExpiresAt, &session.Current); err != nil {
			return nil, err
		}
		out = append(out, session)
	}
	return out, rows.Err()
}

func (s *Store) RevokeSession(ctx context.Context, adminID, sessionID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE id=$1 AND admin_id=$2`, sessionID, adminID)
	return err
}

func (s *Store) RevokeOtherSessions(ctx context.Context, adminID int64, keepTokenHash string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE admin_id=$1 AND token_hash<>$2`, adminID, keepTokenHash)
	return err
}

// Dipakai saat seed ulang admin: password berubah → sesi lama harus gugur.
func (s *Store) DeleteSessionsForAdmin(ctx context.Context, adminID int64) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM sessions WHERE admin_id=$1`, adminID)
	return err
}

func (s *Store) DeleteExpiredSessions(ctx context.Context) {
	_, _ = s.pool.Exec(ctx, `DELETE FROM sessions WHERE expires_at <= now()`)
}

func (s *Store) AddAudit(ctx context.Context, adminID *int64, action, entity, entityID, detail, ip string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO audit_logs (admin_id, action, entity, entity_id, detail, ip)
		VALUES ($1, $2, $3, $4, $5, $6)`, adminID, action, entity, entityID, detail, ip)
	return err
}

func (s *Store) ListAudit(ctx context.Context, limit int) ([]domain.AuditLog, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT l.id, l.admin_id, COALESCE(ad.username, 'sistem'),
		       l.action, l.entity, l.entity_id, l.detail, l.ip, l.created_at
		FROM audit_logs l
		LEFT JOIN admins ad ON ad.id = l.admin_id
		ORDER BY l.created_at DESC LIMIT $1`, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.AuditLog
	for rows.Next() {
		var log domain.AuditLog
		if err := rows.Scan(&log.ID, &log.AdminID, &log.AdminName, &log.Action,
			&log.Entity, &log.EntityID, &log.Detail, &log.IP, &log.CreatedAt); err != nil {
			return nil, err
		}
		out = append(out, log)
	}
	return out, rows.Err()
}

// ── DEVICE (kompatibilitas firmware) ──
func (s *Store) GetDeviceMode(ctx context.Context, deviceID string) (string, error) {
	mode, _, err := s.GetDeviceState(ctx, deviceID)
	return mode, err
}

func (s *Store) GetDeviceState(ctx context.Context, deviceID string) (string, string, error) {
	var mode, direction string
	err := s.pool.QueryRow(ctx,
		`SELECT mode, COALESCE(direction, 'masuk') FROM devices WHERE device_id=$1`, deviceID).
		Scan(&mode, &direction)
	if errors.Is(err, pgx.ErrNoRows) {
		return "absen", "masuk", nil
	}
	return mode, direction, err
}

func (s *Store) SetDeviceMode(ctx context.Context, deviceID, mode string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO devices (device_id, mode, direction, updated_at) VALUES ($1, $2, 'masuk', now())
		ON CONFLICT (device_id) DO UPDATE SET
			mode=EXCLUDED.mode, direction='masuk', updated_at=now()`,
		deviceID, mode)
	return err
}

func (s *Store) SetDeviceDirection(ctx context.Context, deviceID, direction string) error {
	_, err := s.pool.Exec(ctx, `
		UPDATE devices SET direction=$2, updated_at=now() WHERE device_id=$1`,
		deviceID, direction)
	return err
}

func (s *Store) ListDevices(ctx context.Context) ([]domain.Device, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT device_id, COALESCE(name, ''), COALESCE(location, ''), mode,
		       COALESCE(direction, 'masuk'), last_seen, active, COALESCE(firmware_version, ''),
		       last_seen IS NOT NULL AND last_seen > now() - ($1::int * interval '1 second')
		FROM devices ORDER BY name, device_id`, int(domain.DeviceOnlineWindow.Seconds()))
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Device
	for rows.Next() {
		var d domain.Device
		if err := rows.Scan(&d.ID, &d.Name, &d.Location, &d.Mode,
			&d.Direction, &d.LastSeen, &d.Active, &d.FirmwareVersion, &d.Online); err != nil {
			return nil, err
		}
		out = append(out, d)
	}
	return out, rows.Err()
}

func (s *Store) GetDevice(ctx context.Context, deviceID string) (*domain.Device, error) {
	var d domain.Device
	err := s.pool.QueryRow(ctx, `
		SELECT device_id, COALESCE(name, ''), COALESCE(location, ''), mode,
		       COALESCE(direction, 'masuk'), last_seen, active, COALESCE(firmware_version, ''),
		       last_seen IS NOT NULL AND last_seen > now() - ($2::int * interval '1 second')
		FROM devices WHERE device_id=$1`, deviceID, int(domain.DeviceOnlineWindow.Seconds())).
		Scan(&d.ID, &d.Name, &d.Location, &d.Mode, &d.Direction,
			&d.LastSeen, &d.Active, &d.FirmwareVersion, &d.Online)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &d, nil
}

func (s *Store) UpsertDevice(ctx context.Context, deviceID, name, location string, active bool) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO devices (device_id, name, location, active)
		VALUES ($1, $2, $3, $4)
		ON CONFLICT (device_id) DO UPDATE SET
			name = EXCLUDED.name, location = EXCLUDED.location,
			active = EXCLUDED.active, updated_at = now()`,
		deviceID, name, location, active)
	return err
}

// Heartbeat murah: tulis maksimal sekali per DeviceHeartbeat (10 detik),
// jauh di bawah DeviceOnlineWindow (30 detik) agar badge tidak berkedip.
func (s *Store) TouchDeviceSeen(ctx context.Context, deviceID string) {
	if deviceID == "" {
		return
	}
	_, _ = s.pool.Exec(ctx, `
		UPDATE devices SET last_seen=now()
		WHERE device_id=$1 AND (last_seen IS NULL OR last_seen < now() - ($2::int * interval '1 second'))`,
		deviceID, int(domain.DeviceHeartbeat.Seconds()))
}

// ── JADWAL & HARI LIBUR ──
func (s *Store) ListSchedules(ctx context.Context, from, to string) ([]domain.Schedule, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT ws.id, ws.staff_id, st.name, st.uid, ws.work_date,
		       ws.start_time, ws.end_time, ws.kind, ws.note
		FROM work_schedules ws
		JOIN staff st ON st.id = ws.staff_id
		WHERE ws.work_date >= $1::date AND ws.work_date < $2::date
		ORDER BY ws.work_date, st.name`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Schedule
	for rows.Next() {
		var sc domain.Schedule
		if err := rows.Scan(&sc.ID, &sc.StaffID, &sc.StaffName, &sc.UID,
			&sc.WorkDate, &sc.StartTime, &sc.EndTime, &sc.Kind, &sc.Note); err != nil {
			return nil, err
		}
		out = append(out, sc)
	}
	return out, rows.Err()
}

func (s *Store) UpsertSchedule(ctx context.Context, staffID int64, date, start, end, kind, note string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO work_schedules (staff_id, work_date, start_time, end_time, kind, note)
		VALUES ($1, $2::date, $3, $4, $5, $6)
		ON CONFLICT (staff_id, work_date) DO UPDATE SET
			start_time=EXCLUDED.start_time, end_time=EXCLUDED.end_time,
			kind=EXCLUDED.kind, note=EXCLUDED.note`,
		staffID, date, start, end, kind, note)
	return err
}

func (s *Store) DeleteSchedule(ctx context.Context, staffID int64, date string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM work_schedules WHERE staff_id=$1 AND work_date=$2::date`, staffID, date)
	return err
}

func (s *Store) GetSchedule(ctx context.Context, staffID int64, date string) (*domain.Schedule, error) {
	var sc domain.Schedule
	err := s.pool.QueryRow(ctx, `
		SELECT ws.id, ws.staff_id, st.name, st.uid, ws.work_date,
		       ws.start_time, ws.end_time, ws.kind, ws.note
		FROM work_schedules ws
		JOIN staff st ON st.id = ws.staff_id
		WHERE ws.staff_id=$1 AND ws.work_date=$2::date`, staffID, date).
		Scan(&sc.ID, &sc.StaffID, &sc.StaffName, &sc.UID, &sc.WorkDate,
			&sc.StartTime, &sc.EndTime, &sc.Kind, &sc.Note)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &sc, nil
}

func (s *Store) ListHolidays(ctx context.Context, from, to string) ([]domain.Holiday, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT date, name FROM holidays
		WHERE date >= $1::date AND date < $2::date ORDER BY date`, from, to)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []domain.Holiday
	for rows.Next() {
		var h domain.Holiday
		if err := rows.Scan(&h.Date, &h.Name); err != nil {
			return nil, err
		}
		out = append(out, h)
	}
	return out, rows.Err()
}

func (s *Store) UpsertHoliday(ctx context.Context, date, name string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO holidays (date, name) VALUES ($1::date, $2)
		ON CONFLICT (date) DO UPDATE SET name=EXCLUDED.name`, date, name)
	return err
}

func (s *Store) DeleteHoliday(ctx context.Context, date string) error {
	_, err := s.pool.Exec(ctx, `DELETE FROM holidays WHERE date=$1::date`, date)
	return err
}

// ── SISTEM ──
func (s *Store) Ping(ctx context.Context) error {
	return s.pool.Ping(ctx)
}

func (s *Store) MigrationVersions(ctx context.Context) ([]string, error) {
	rows, err := s.pool.Query(ctx, `SELECT version FROM schema_migrations ORDER BY version`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var out []string
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		out = append(out, v)
	}
	return out, rows.Err()
}
