-- Skema awal SunnySmile (Go + Supabase Postgres).
-- Waktu disimpan timestamptz; tanggal kerja dihitung di aplikasi dengan Asia/Jakarta.

CREATE TABLE IF NOT EXISTS admins (
    id            bigserial PRIMARY KEY,
    username      text NOT NULL UNIQUE,
    password_hash text NOT NULL,
    created_at    timestamptz NOT NULL DEFAULT now(),
    last_login_at timestamptz
);

CREATE TABLE IF NOT EXISTS sessions (
    token_hash text PRIMARY KEY,
    admin_id   bigint NOT NULL REFERENCES admins(id) ON DELETE CASCADE,
    expires_at timestamptz NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_sessions_expires ON sessions (expires_at);

CREATE TABLE IF NOT EXISTS staff (
    id         bigserial PRIMARY KEY,
    uid        text NOT NULL UNIQUE,
    name       text NOT NULL,
    phone      text NOT NULL DEFAULT '',
    active     boolean NOT NULL DEFAULT true,
    join_date  date NOT NULL DEFAULT CURRENT_DATE,
    created_at timestamptz NOT NULL DEFAULT now()
);

CREATE TABLE IF NOT EXISTS attendance_logs (
    id               bigserial PRIMARY KEY,
    staff_id         bigint NOT NULL REFERENCES staff(id) ON DELETE CASCADE,
    work_date        date NOT NULL,
    status           text NOT NULL DEFAULT 'hadir'
                     CHECK (status IN ('hadir', 'sakit', 'izin', 'cuti')),
    check_in         timestamptz,
    check_out        timestamptz,
    late_minutes     integer NOT NULL DEFAULT 0 CHECK (late_minutes >= 0),
    early_minutes    integer NOT NULL DEFAULT 0 CHECK (early_minutes >= 0),
    check_in_device  text,
    check_out_device text,
    note             text,
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT attendance_logs_staff_day UNIQUE (staff_id, work_date),
    CONSTRAINT attendance_hadir_checkin CHECK (status <> 'hadir' OR check_in IS NOT NULL),
    CONSTRAINT attendance_time_order CHECK (check_out IS NULL OR check_in IS NULL OR check_out > check_in)
);
CREATE INDEX IF NOT EXISTS idx_attendance_work_date ON attendance_logs (work_date);

CREATE TABLE IF NOT EXISTS clinic_settings (
    id               smallint PRIMARY KEY DEFAULT 1 CHECK (id = 1),
    jam_masuk        text NOT NULL DEFAULT '07:30' CHECK (jam_masuk ~ '^[0-2][0-9]:[0-5][0-9]$'),
    toleransi_menit  integer NOT NULL DEFAULT 30 CHECK (toleransi_menit BETWEEN 0 AND 240),
    jam_pulang       text NOT NULL DEFAULT '17:00' CHECK (jam_pulang ~ '^[0-2][0-9]:[0-5][0-9]$'),
    cooldown_seconds integer NOT NULL DEFAULT 60 CHECK (cooldown_seconds BETWEEN 10 AND 600),
    updated_at       timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT clinic_jam_order CHECK (jam_masuk < jam_pulang)
);

INSERT INTO clinic_settings (id) VALUES (1) ON CONFLICT (id) DO NOTHING;

-- Diperlukan endpoint kompatibilitas firmware (GET/POST /device/:id/mode).
CREATE TABLE IF NOT EXISTS devices (
    device_id text PRIMARY KEY,
    mode      text NOT NULL DEFAULT 'absen' CHECK (mode IN ('absen', 'enroll')),
    updated_at timestamptz NOT NULL DEFAULT now()
);

INSERT INTO devices (device_id) VALUES ('pintu-utama') ON CONFLICT DO NOTHING;
