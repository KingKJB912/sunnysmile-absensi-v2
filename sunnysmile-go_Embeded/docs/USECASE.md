# Usecase — SunnySmile

Format: **aktor → prasyarat → alur → hasil → error**. Mapping halaman ada di
[FITUR.md](FITUR.md), mapping endpoint di [API.md](API.md).

---

## UC1 — Karyawan tap kartu masuk (alat)

**Aktor:** Karyawan. **Prasyarat:** alat online, mode `ABSEN`, arah `MASUK`,
kartu terdaftar, jam NTP sinkron.

1. Karyawan menempelkan kartu ke MFRC522.
2. ESP32 membaca UID, kirim `POST /scan` dengan timestamp WIB.
3. Go mencari staf → tap pertama hari itu = **masuk**.
4. Server hitung `late_minutes = max(0, menit tap − (jam_masuk + toleransi))`.
5. Respons nama + status tampil di LCD 2 baris; dashboard update via SSE.

**Hasil:** baris `attendance_logs` status `hadir`, `check_in` terisi.
**Error:** 404 kartu belum terdaftar → LCD "Kartu blm daftar"; offline → masuk antrian.

## UC2 — Karyawan tap kartu pulang

**Aktor:** Karyawan. **Prasyarat:** sudah masuk hari itu, arah `PULANG`.

1. Ubah arah: long press tombol D13 ≥1,2 s **atau** tombol Pulang di landing.
2. LCD menampilkan `ABSEN | PULANG`.
3. Tap kartu → server mengisi `check_out`, hitung `early_minutes`.
4. Arah otomatis kembali `MASUK`.

**Aturan:** tap ≥4 jam setelah masuk **atau** lewat jam pulang dianggap pulang;
selain itu dianggap "sudah masuk" dan tidak menimpa data. Tap dalam cooldown diabaikan.

## UC3 — Daftarkan kartu baru (ENROLL)

**Aktor:** Admin + karyawan baru.
**Prasyarat:** alat online.

1. Admin buka `/admin/staff` → set mode **ENROLL** (atau tekan D13 sebentar).
2. Karyawan tap kartu → LCD `UID baru:`, `POST /enroll`.
3. Kartu muncul di panel pending (SSE) dashboard.
4. Admin isi nama (+ NIP/jabatan/telepon) → simpan, atau pasangkan ke staf lama.
5. Set mode kembali **ABSEN**.

**Hasil:** UID tersimpan di `staff`. **Catatan:** mode ENROLL **tidak** mencatat absensi;
UID pending hanya di memori dengan TTL ±10 menit.

## UC4 — Admin login & kelola akun

**Aktor:** Admin. **Prasyarat:** akun dibuat via `-seed-admin`.

1. `/login` → username + password.
2. Sesi cookie dibuat; redirect `/admin`.
3. Ganti password di `/admin/security` (min 12), semua sesi lama dicabut.

**Error:** 401 password salah; setelah 5 percobaan/menit diblokir sementara.

## UC5 — Kelola staf & kartu

**Aktor:** Admin.
**Alur:** `/admin/staff` tambah/edit/cari → detail → ganti kartu → hapus permanen
(konfirmasi ketik UID) atau Nonaktifkan lewat Status.
**Hasil:** staf aktif muncul di absensi & rekap. Hapus permanen membuang staf +
riwayat absensi/jadwalnya; Nonaktifkan menyimpan riwayat. UID staf yang dihapus
bebas dipakai ulang.

## UC6 — Koreksi & input absensi manual

**Aktor:** Admin. **Prasyarat:** staf aktif.

1. `/admin/attendance` pilih tanggal.
2. Pilih staf: koreksi jam, atau set `sakit`/`izin`/`cuti`.
3. Simpan → tercatat `source=manual`, `updated_by`, audit log.

**Hasil:** rekap & ALPHA ikut berubah. **Catatan:** tap kartu tidak menimpa status non-hadir.

## UC7 — Atur jadwal & hari libur

**Aktor:** Admin.
**Alur:** `/admin/schedule` pilih minggu → isi jam per staf per tanggal →
`/admin/holidays` tambah tanggal libur.
**Hasil:** jadwal dipakai sebagai dasar telat/pulang cepat dan ALPHA; hari libur
tidak dihitung sebagai jadwal kerja.

## UC8 — Rekap bulanan & export

**Aktor:** Admin.
**Alur:** `/admin/report?month=YYYY-MM` → cek kolom → unduh CSV/XLSX → opsional hapus rekap bulan.
**Hasil:** file rekap; hapus rekap tercatat di audit dan tidak menghapus staf/jadwal.

## UC9 — Kelola perangkat & mode alat

**Aktor:** Admin.
**Alur:** `/admin/devices` tambah/edit/aktifkan → ganti mode → cek status online.
**Hasil:** device online jika `last_seen` ≤30 detik; mode diterapkan alat dalam ±1 detik
lewat polling `/device/{id}/mode`.

## UC10 — Landing publik & kiosk

**Aktor:** Publik / klinik.
**Alur:** buka `/` atau `/?kiosk=1`; lihat status alat & jam; tombol arah.
**Hasil:** informasi tanpa data pribadi karyawan.

## UC11 — Audit & keamanan akun

**Aktor:** Admin.
**Alur:** `/admin/security` ganti profil/password, cabut sesi → `/admin/audit` review 200 aksi.
**Hasil:** sesi tidak sah dicabut, jejak aksi tersimpan.

## UC12 — Deploy & operasional

**Aktor:** Operator.
**Alur:** build binary → upload → env → systemd → Nginx → Certbot → verifikasi.
**Dokumen:** [HOSTING.md](HOSTING.md), [OPERASIONAL.md](OPERASIONAL.md).

## UC13 — Build & flash firmware

**Aktor:** Teknisi.
**Alur:** isi `config.h` → `pio run -t upload` → cek serial + LCD → tap uji.
**Dokumen:** [FIRMWARE.md](FIRMWARE.md), [HARDWARE-GUIDE.md](HARDWARE-GUIDE.md).
