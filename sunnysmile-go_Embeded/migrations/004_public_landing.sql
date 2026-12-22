-- Fase D: landing page publik & identitas klinik.

ALTER TABLE clinic_settings ADD COLUMN IF NOT EXISTS public_welcome text NOT NULL DEFAULT 'Selamat datang di SunnySmile';
ALTER TABLE clinic_settings ADD COLUMN IF NOT EXISTS public_tagline text NOT NULL DEFAULT 'Klinik Gigi & Perawatan Mulut';
ALTER TABLE clinic_settings ADD COLUMN IF NOT EXISTS public_show_name boolean NOT NULL DEFAULT true;
ALTER TABLE clinic_settings ADD COLUMN IF NOT EXISTS public_note text NOT NULL DEFAULT 'Data absensi hanya digunakan untuk internal klinik.';
