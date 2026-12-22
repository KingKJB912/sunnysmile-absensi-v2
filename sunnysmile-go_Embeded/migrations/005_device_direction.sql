-- Fase E: arah absensi remote (masuk/pulang) dari landing page.
ALTER TABLE devices ADD COLUMN IF NOT EXISTS direction text NOT NULL DEFAULT 'masuk'
    CHECK (direction IN ('masuk', 'pulang'));
