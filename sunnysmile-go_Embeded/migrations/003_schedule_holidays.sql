-- Fase C: jadwal kerja, hari libur, dan rekap ALPHA.

CREATE TABLE IF NOT EXISTS work_schedules (
    id         bigserial PRIMARY KEY,
    staff_id   bigint NOT NULL REFERENCES staff(id) ON DELETE CASCADE,
    work_date  date NOT NULL,
    start_time text NOT NULL DEFAULT '07:30' CHECK (start_time ~ '^[0-2][0-9]:[0-5][0-9]$'),
    end_time   text NOT NULL DEFAULT '17:00' CHECK (end_time ~ '^[0-2][0-9]:[0-5][0-9]$'),
    kind       text NOT NULL DEFAULT 'kerja' CHECK (kind IN ('kerja', 'libur')),
    note       text NOT NULL DEFAULT '',
    created_at timestamptz NOT NULL DEFAULT now(),
    CONSTRAINT work_schedules_staff_day UNIQUE (staff_id, work_date),
    CONSTRAINT work_schedules_time_order CHECK (start_time < end_time)
);
CREATE INDEX IF NOT EXISTS idx_work_schedules_date ON work_schedules (work_date);

CREATE TABLE IF NOT EXISTS holidays (
    date       date PRIMARY KEY,
    name       text NOT NULL,
    created_at timestamptz NOT NULL DEFAULT now()
);
