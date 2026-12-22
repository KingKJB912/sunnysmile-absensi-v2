-- Fase F: UID staf boleh dipakai ulang setelah staf dihapus.
-- Unik hanya untuk baris yang belum dihapus (deleted_at IS NULL).

ALTER TABLE staff DROP CONSTRAINT IF EXISTS staff_uid_key;
DROP INDEX IF EXISTS staff_uid_active_key;
CREATE UNIQUE INDEX staff_uid_active_key ON staff (uid) WHERE deleted_at IS NULL;
