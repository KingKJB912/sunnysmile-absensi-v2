-- ============================================================================
-- ARSIP: skema desain awal (stack TS/Bun, tabel employee/schedule/request).
-- Skema AKTIF ada di sunnysmile-go_Embeded/migrations/*.sql (staff,
-- attendance_logs, work_schedules, holidays, clinic_settings, devices, dll).
-- ============================================================================
-- SunSmile - Sistem Absensi Klinik Dokter Gigi
-- Skema Supabase v2 - CE631L Embedded System Design Lab
--
-- Revisi dari: SunSmile_supabase_schema_original.sql
-- Perubahan:
--   1. presency_status boolean -> enum presence_status (hadir/izin/libur/absen)
--   2. Tambah late_minutes & early_minutes (modifier pada status hadir)
--   3. Tambah check_in & check_out timestamp ISO
--   4. Tambah wage (tarif harian) di employee untuk payroll
--   5. Hapus kolom name redundan di schedule & request (JOIN via FK)
--   6. Tambah index pada foreign key
--   7. Tambah updated_at & created_at trigger
-- ============================================================================

-- ============================================================================
-- 1. ENUM
-- ============================================================================

-- Enum status kehadiran resmi (kontrak-status-kehadiran.md)
-- hadir  = scan tercatat (tepat waktu / terlambat / pulang cepat)
-- izin   = pengajuan disetujui, tidak scan
-- libur  = tidak terjadwal hari itu
-- absen  = terjadwal tapi tidak scan tanpa keterangan
CREATE TYPE public.presence_status AS ENUM ('hadir', 'izin', 'libur', 'absen');

-- Enum arah scan (masuk / pulang)
CREATE TYPE public.scan_direction AS ENUM ('masuk', 'pulang');

-- ============================================================================
-- 2. TABEL EMPLOYEE (D1)
-- ============================================================================

CREATE TABLE public.employee (
    uid             bigint       NOT NULL,
    name            text         NOT NULL,
    email           text         NOT NULL UNIQUE,           -- login kredensial
    password_hash   text         NOT NULL,                  -- argon2 hash (Bun.password)
    phone_number    text,
    wage            bigint       NOT NULL DEFAULT 120000,  -- tarif harian (Rp)
    card_exists     boolean      NOT NULL DEFAULT false,
    absence_count   integer      NOT NULL DEFAULT 0,
    days_worked     integer      NOT NULL DEFAULT 0,
    created_at      timestamptz  NOT NULL DEFAULT now(),
    updated_at      timestamptz  NOT NULL DEFAULT now(),
    CONSTRAINT employee_pkey PRIMARY KEY (uid)
);

COMMENT ON COLUMN public.employee.uid IS 'UID dari kartu MIFARE 1K, dibaca ESP32 via MFRC522';
COMMENT ON COLUMN public.employee.email IS 'Email untuk login dashboard (admin@sunnysmile.id / *.karyawan)';
COMMENT ON COLUMN public.employee.password_hash IS 'Hash argon2id password, di-verify di backend via Bun.password.verify';
COMMENT ON COLUMN public.employee.wage IS 'Tarif harian untuk perhitungan payroll (default 120000)';

-- ============================================================================
-- 3. TABEL ORGANIZATION (D4) - RBAC Admin/Employee
-- ============================================================================

CREATE TABLE public.organization (
    org_key         bigint       NOT NULL,
    org_id          bigint,
    org_membership  text         NOT NULL,  -- Administrator | Employee
    uid             bigint       NOT NULL,
    created_at      timestamptz  NOT NULL DEFAULT now(),
    updated_at      timestamptz  NOT NULL DEFAULT now(),
    CONSTRAINT organization_pkey PRIMARY KEY (org_key),
    CONSTRAINT organization_uid_fkey FOREIGN KEY (uid) REFERENCES public.employee(uid) ON DELETE CASCADE,
    CONSTRAINT organization_membership_check CHECK (org_membership IN ('Administrator', 'Employee'))
);

-- ============================================================================
-- 4. TABEL SCHEDULE (D2)
-- ============================================================================

CREATE TABLE public.schedule (
    sched_id        bigint           NOT NULL,
    uid             bigint           NOT NULL,
    sched_date      date             NOT NULL,
    status          presence_status  NOT NULL DEFAULT 'libur',
    check_in        timestamptz,                 -- stempel scan masuk (ISO 8601)
    check_out       timestamptz,                 -- stempel scan pulang
    late_minutes    integer          NOT NULL DEFAULT 0,  -- selisih > batas toleransi 08:00
    early_minutes   integer          NOT NULL DEFAULT 0,  -- selisih < jam pulang 17:00
    created_at      timestamptz      NOT NULL DEFAULT now(),
    updated_at      timestamptz      NOT NULL DEFAULT now(),
    CONSTRAINT schedule_pkey PRIMARY KEY (sched_id),
    CONSTRAINT schedule_uid_fkey FOREIGN KEY (uid) REFERENCES public.employee(uid) ON DELETE CASCADE,
    CONSTRAINT schedule_late_check CHECK (late_minutes >= 0),
    CONSTRAINT schedule_early_check CHECK (early_minutes >= 0)
);

COMMENT ON COLUMN public.schedule.status IS 'Enum resmi: hadir | izin | libur | absen';
COMMENT ON COLUMN public.schedule.late_minutes IS 'max(0, scan_masuk - batas_toleransi 08:00) dalam menit';
COMMENT ON COLUMN public.schedule.early_minutes IS 'max(0, jam_pulang 17:00 - scan_pulang) dalam menit';

-- ============================================================================
-- 5. TABEL REQUEST (D3) - Izin/cuti
-- ============================================================================

CREATE TYPE public.request_status AS ENUM ('pending', 'approved', 'rejected');

CREATE TABLE public.request (
    req_id          bigint           NOT NULL,
    sched_id        bigint,
    uid             bigint           NOT NULL,
    request_date    date             NOT NULL,
    reason          text,
    status          request_status   NOT NULL DEFAULT 'pending',
    created_at      timestamptz      NOT NULL DEFAULT now(),
    updated_at      timestamptz      NOT NULL DEFAULT now(),
    CONSTRAINT request_pkey PRIMARY KEY (req_id),
    CONSTRAINT request_sched_id_fkey FOREIGN KEY (sched_id) REFERENCES public.schedule(sched_id) ON DELETE SET NULL,
    CONSTRAINT request_uid_fkey FOREIGN KEY (uid) REFERENCES public.employee(uid) ON DELETE CASCADE
);

-- ============================================================================
-- 6. TABEL SCAN_LOG - Audit trail setiap tap RFID
-- ============================================================================

CREATE TABLE public.scan_log (
    scan_id         bigint           NOT NULL GENERATED ALWAYS AS IDENTITY,
    uid             bigint           NOT NULL,
    direction       scan_direction   NOT NULL,
    scan_time       timestamptz      NOT NULL DEFAULT now(),
    device_id       text,                            -- contoh: "pintu-utama"
    result          presence_status  NOT NULL,
    late_minutes    integer          NOT NULL DEFAULT 0,
    early_minutes   integer          NOT NULL DEFAULT 0,
    CONSTRAINT scan_log_pkey PRIMARY KEY (scan_id),
    CONSTRAINT scan_log_uid_fkey FOREIGN KEY (uid) REFERENCES public.employee(uid) ON DELETE CASCADE
);

COMMENT ON TABLE public.scan_log IS 'Audit trail setiap tap kartu RFID dari ESP32 (POST /scan)';

-- ============================================================================
-- 7. INDEX untuk performa query
-- ============================================================================

CREATE INDEX idx_schedule_uid_date ON public.schedule (uid, sched_date);
CREATE INDEX idx_schedule_date ON public.schedule (sched_date);
CREATE INDEX idx_schedule_status ON public.schedule (status);
CREATE INDEX idx_request_uid ON public.request (uid);
CREATE INDEX idx_request_sched ON public.request (sched_id);
CREATE INDEX idx_organization_uid ON public.organization (uid);
CREATE INDEX idx_scan_log_uid_time ON public.scan_log (uid, scan_time);

-- ============================================================================
-- 8. TRIGGER updated_at
-- ============================================================================

CREATE OR REPLACE FUNCTION public.handle_updated_at()
RETURNS TRIGGER AS $$
BEGIN
    NEW.updated_at = now();
    RETURN NEW;
END;
$$ LANGUAGE plpgsql;

CREATE TRIGGER employee_updated_at BEFORE UPDATE ON public.employee
    FOR EACH ROW EXECUTE FUNCTION public.handle_updated_at();

CREATE TRIGGER organization_updated_at BEFORE UPDATE ON public.organization
    FOR EACH ROW EXECUTE FUNCTION public.handle_updated_at();

CREATE TRIGGER schedule_updated_at BEFORE UPDATE ON public.schedule
    FOR EACH ROW EXECUTE FUNCTION public.handle_updated_at();

CREATE TRIGGER request_updated_at BEFORE UPDATE ON public.request
    FOR EACH ROW EXECUTE FUNCTION public.handle_updated_at();

-- ============================================================================
-- 9. VIEW DASHBOARD - Rekap harian + payroll (D6)
-- ============================================================================

-- Rekap kehadiran bulanan per karyawan untuk dashboard & payroll
CREATE OR REPLACE VIEW public.v_dashboard_monthly AS
SELECT
    e.uid,
    e.name,
    EXTRACT(YEAR FROM s.sched_date)  AS tahun,
    EXTRACT(MONTH FROM s.sched_date) AS bulan,
    COUNT(*) FILTER (WHERE s.status = 'hadir')  AS hari_hadir,
    COUNT(*) FILTER (WHERE s.status = 'izin')   AS hari_izin,
    COUNT(*) FILTER (WHERE s.status = 'libur')  AS hari_libur,
    COUNT(*) FILTER (WHERE s.status = 'absen')  AS hari_absen,
    SUM(s.late_minutes)                          AS total_terlambat_menit,
    SUM(s.early_minutes)                         AS total_pulang_cepat_menit,
    COUNT(*) FILTER (WHERE s.status = 'hadir') * e.wage AS estimasi_gaji
FROM public.employee e
LEFT JOIN public.schedule s ON s.uid = e.uid
GROUP BY e.uid, e.name, e.wage, EXTRACT(YEAR FROM s.sched_date), EXTRACT(MONTH FROM s.sched_date);

COMMENT ON VIEW public.v_dashboard_monthly IS 'Rekap bulanan: hadir/izin/libur/absen + estimasi gaji untuk dashboard dokter';

-- ============================================================================
-- 10. ROW LEVEL SECURITY (RLS)
-- ============================================================================

ALTER TABLE public.employee      ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.organization  ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.schedule      ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.request       ENABLE ROW LEVEL SECURITY;
ALTER TABLE public.scan_log      ENABLE ROW LEVEL SECURITY;

-- Policy: service_role full access, anon read-only (dashboard publik demo)
CREATE POLICY "service_full_employee" ON public.employee
    FOR ALL USING (auth.role() = 'service_role');
CREATE POLICY "anon_read_employee" ON public.employee
    FOR SELECT USING (true);

CREATE POLICY "service_full_schedule" ON public.schedule
    FOR ALL USING (auth.role() = 'service_role');
CREATE POLICY "anon_read_schedule" ON public.schedule
    FOR SELECT USING (true);

CREATE POLICY "service_full_request" ON public.request
    FOR ALL USING (auth.role() = 'service_role');
CREATE POLICY "anon_read_request" ON public.request
    FOR SELECT USING (true);

CREATE POLICY "service_full_scan_log" ON public.scan_log
    FOR ALL USING (auth.role() = 'service_role');

CREATE POLICY "service_full_organization" ON public.organization
    FOR ALL USING (auth.role() = 'service_role');
CREATE POLICY "anon_read_organization" ON public.organization
    FOR SELECT USING (true);

-- ============================================================================
-- 11. SEED DATA DEMO (5 karyawan + jadwal 9-13 Sep 2026)
-- ============================================================================

INSERT INTO public.employee (uid, name, email, password_hash, phone_number, wage, card_exists, absence_count, days_worked) VALUES
    (1234567, 'Aisyah Putri',     'admin@sunnysmile.id',   '$argon2id$v=19$m=65536,t=2,p=1$6+YpyZ59auhEGVcy2WPr1T+rOVE6WZ2N/IexSOTb0ps$CFQizmRxyNF2IhDuGr5yDeU5TK9Y+bSX+WBGJx0DERc', '0812-3456-7890', 120000, true, 1, 6),
    (1234568, 'Bintang Raharjo',  'bintang@sunnysmile.id', '$argon2id$v=19$m=65536,t=2,p=1$tuZFFtu2G+3TMpsxynlWWJHQ2XIUvVDo7km7HgHz0mc$Z8gazUK1YKd3h3bk2ggk8cPJeXqdeIW1DcSZ9RVp0s8', '0813-2109-8765', 120000, true, 1, 0),
    (1234569, 'Cantika Dewi',     'cantika@sunnysmile.id', '$argon2id$v=19$m=65536,t=2,p=1$tuZFFtu2G+3TMpsxynlWWJHQ2XIUvVDo7km7HgHz0mc$Z8gazUK1YKd3h3bk2ggk8cPJeXqdeIW1DcSZ9RVp0s8', '0857-6543-2100', 120000, true, 0, 0),
    (1234570, 'Dimas Kurniawan',  'dimas@sunnysmile.id',   '$argon2id$v=19$m=65536,t=2,p=1$tuZFFtu2G+3TMpsxynlWWJHQ2XIUvVDo7km7HgHz0mc$Z8gazUK1YKd3h3bk2ggk8cPJeXqdeIW1DcSZ9RVp0s8', '0878-1122-3344', 120000, true, 0, 0),
    (1234571, 'Ella Safitri',     'ella@sunnysmile.id',    '$argon2id$v=19$m=65536,t=2,p=1$tuZFFtu2G+3TMpsxynlWWJHQ2XIUvVDo7km7HgHz0mc$Z8gazUK1YKd3h3bk2ggk8cPJeXqdeIW1DcSZ9RVp0s8', '0819-9988-7766', 120000, true, 0, 0);

-- RBAC: Aisyah sebagai admin (yang bisa approve izin), lainnya employee
INSERT INTO public.organization (org_key, org_id, org_membership, uid) VALUES
    (1, 1001, 'Administrator', 1234567),
    (2, 1001, 'Employee', 1234568),
    (3, 1001, 'Employee', 1234569),
    (4, 1001, 'Employee', 1234570),
    (5, 1001, 'Employee', 1234571);

-- Jadwal minggu 9-13 Sep 2026 (Selasa-Sabtu)
-- 9 Sep: Aisyah hadir 07:52, Cantika hadir, Ella hadir, Bintang izin, Dimas libur
INSERT INTO public.schedule (sched_id, uid, sched_date, status, check_in, check_out, late_minutes, early_minutes) VALUES
    (101, 1234567, '2026-09-09', 'hadir', '2026-09-09T07:52:00+07:00', NULL, 0, 0),
    (102, 1234568, '2026-09-09', 'izin',  NULL, NULL, 0, 0),
    (103, 1234569, '2026-09-09', 'hadir', '2026-09-09T07:55:00+07:00', NULL, 0, 0),
    (104, 1234570, '2026-09-09', 'libur', NULL, NULL, 0, 0),
    (105, 1234571, '2026-09-09', 'hadir', '2026-09-09T07:48:00+07:00', NULL, 0, 0),
    -- 10 Sep: Aisyah, Bintang, Dimas (jadwal normal shift pagi)
    (106, 1234567, '2026-09-10', 'libur', NULL, NULL, 0, 0),
    (107, 1234568, '2026-09-10', 'libur', NULL, NULL, 0, 0),
    (108, 1234569, '2026-09-10', 'libur', NULL, NULL, 0, 0),
    (109, 1234570, '2026-09-10', 'libur', NULL, NULL, 0, 0),
    (110, 1234571, '2026-09-10', 'libur', NULL, NULL, 0, 0),
    -- 11 Sep: Cantika, Ella (Dimas izin acara keluarga, pending)
    (111, 1234567, '2026-09-11', 'libur', NULL, NULL, 0, 0),
    (112, 1234568, '2026-09-11', 'libur', NULL, NULL, 0, 0),
    (113, 1234569, '2026-09-11', 'libur', NULL, NULL, 0, 0),
    (114, 1234570, '2026-09-11', 'libur', NULL, NULL, 0, 0),
    (115, 1234571, '2026-09-11', 'libur', NULL, NULL, 0, 0),
    -- 12 Sep: Aisyah, Bintang, Cantika
    (116, 1234567, '2026-09-12', 'libur', NULL, NULL, 0, 0),
    (117, 1234568, '2026-09-12', 'libur', NULL, NULL, 0, 0),
    (118, 1234569, '2026-09-12', 'libur', NULL, NULL, 0, 0),
    (119, 1234570, '2026-09-12', 'libur', NULL, NULL, 0, 0),
    (120, 1234571, '2026-09-12', 'libur', NULL, NULL, 0, 0),
    -- 13 Sep: Dimas, Ella (akhir pekan, 2 asisten)
    (121, 1234567, '2026-09-13', 'libur', NULL, NULL, 0, 0),
    (122, 1234568, '2026-09-13', 'libur', NULL, NULL, 0, 0),
    (123, 1234569, '2026-09-13', 'libur', NULL, NULL, 0, 0),
    (124, 1234570, '2026-09-13', 'libur', NULL, NULL, 0, 0),
    (125, 1234571, '2026-09-13', 'libur', NULL, NULL, 0, 0);

-- Pengajuan izin yang menunggu approve (sesuai demo: Dimas 11 Sep, Ella 15 Sep)
INSERT INTO public.request (req_id, sched_id, uid, request_date, reason, status) VALUES
    (1, NULL, 1234570, '2026-09-11', 'Acara keluarga', 'pending'),
    (2, NULL, 1234571, '2026-09-15', 'Kontrol kesehatan rutin', 'pending');

-- ============================================================================
-- 12. PERHATIAN
-- ============================================================================
-- 1. Jalankan skema ini di Supabase Dashboard > SQL Editor
-- 2. Jangan commit .env berisi service_role key ke git
-- 3. Pastikan RLS aktif sebelum mengekspos anon key ke frontend
