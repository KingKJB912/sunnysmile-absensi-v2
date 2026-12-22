-- Fase A: fondasi dashboard admin (profil, sesi, audit, metadata).

ALTER TABLE admins ADD COLUMN IF NOT EXISTS display_name text NOT NULL DEFAULT '';
ALTER TABLE admins ADD COLUMN IF NOT EXISTS role text NOT NULL DEFAULT 'superadmin'
    CHECK (role IN ('superadmin', 'admin'));
ALTER TABLE admins ADD COLUMN IF NOT EXISTS active boolean NOT NULL DEFAULT true;
ALTER TABLE admins ADD COLUMN IF NOT EXISTS password_changed_at timestamptz;
UPDATE admins SET display_name = username WHERE display_name = '';

ALTER TABLE sessions ADD COLUMN IF NOT EXISTS id bigserial;
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS user_agent text NOT NULL DEFAULT '';
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS ip text NOT NULL DEFAULT '';
ALTER TABLE sessions ADD COLUMN IF NOT EXISTS last_seen_at timestamptz NOT NULL DEFAULT now();
CREATE UNIQUE INDEX IF NOT EXISTS idx_sessions_id ON sessions (id);
CREATE INDEX IF NOT EXISTS idx_sessions_admin ON sessions (admin_id);

ALTER TABLE staff ADD COLUMN IF NOT EXISTS employee_code text NOT NULL DEFAULT '';
ALTER TABLE staff ADD COLUMN IF NOT EXISTS position text NOT NULL DEFAULT '';
ALTER TABLE staff ADD COLUMN IF NOT EXISTS updated_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE staff ADD COLUMN IF NOT EXISTS deleted_at timestamptz;
CREATE INDEX IF NOT EXISTS idx_staff_active ON staff (active);
CREATE INDEX IF NOT EXISTS idx_staff_name ON staff (name);

ALTER TABLE attendance_logs ADD COLUMN IF NOT EXISTS created_at timestamptz NOT NULL DEFAULT now();
ALTER TABLE attendance_logs ADD COLUMN IF NOT EXISTS updated_by bigint REFERENCES admins(id) ON DELETE SET NULL;
ALTER TABLE attendance_logs ADD COLUMN IF NOT EXISTS source text NOT NULL DEFAULT 'rfid'
    CHECK (source IN ('rfid', 'manual'));
CREATE INDEX IF NOT EXISTS idx_attendance_status_date ON attendance_logs (status, work_date);

ALTER TABLE devices ADD COLUMN IF NOT EXISTS name text NOT NULL DEFAULT '';
ALTER TABLE devices ADD COLUMN IF NOT EXISTS location text NOT NULL DEFAULT '';
ALTER TABLE devices ADD COLUMN IF NOT EXISTS last_seen timestamptz;
ALTER TABLE devices ADD COLUMN IF NOT EXISTS active boolean NOT NULL DEFAULT true;
ALTER TABLE devices ADD COLUMN IF NOT EXISTS firmware_version text NOT NULL DEFAULT '';
UPDATE devices SET name = 'Pintu Utama', location = 'Pintu Utama Klinik'
WHERE device_id = 'pintu-utama' AND name = '';

ALTER TABLE clinic_settings ADD COLUMN IF NOT EXISTS clinic_name text NOT NULL DEFAULT 'SunnySmile';
ALTER TABLE clinic_settings ADD COLUMN IF NOT EXISTS address text NOT NULL DEFAULT '';
ALTER TABLE clinic_settings ADD COLUMN IF NOT EXISTS phone text NOT NULL DEFAULT '';
ALTER TABLE clinic_settings ADD COLUMN IF NOT EXISTS report_signature text NOT NULL DEFAULT '';

CREATE TABLE IF NOT EXISTS audit_logs (
    id         bigserial PRIMARY KEY,
    admin_id   bigint REFERENCES admins(id) ON DELETE SET NULL,
    action     text NOT NULL,
    entity     text NOT NULL DEFAULT '',
    entity_id  text NOT NULL DEFAULT '',
    detail     text NOT NULL DEFAULT '',
    ip         text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now()
);
CREATE INDEX IF NOT EXISTS idx_audit_created ON audit_logs (created_at DESC);
CREATE INDEX IF NOT EXISTS idx_audit_action ON audit_logs (action);
