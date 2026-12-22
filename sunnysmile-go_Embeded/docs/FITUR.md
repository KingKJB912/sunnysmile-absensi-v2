# Fitur & Cara Pakai Web Admin

Status: produksi. Usecase terkait ada di [USECASE.md](USECASE.md).
Semua halaman admin butuh login (`/login`) kecuali landing publik.

---

## 1. Peta halaman

| URL | Nama | Usecase |
|---|---|---|
| `/` | Landing publik (+ `?kiosk=1`) | UC10 |
| `/login` | Login admin | UC4 |
| `/admin` | Dashboard live | UC1, UC4, UC9 |
| `/admin/staff` | Karyawan & kartu RFID (pending live 5 detik) | UC3, UC5 |
| `/admin/staff/{id}` | Detail staf + ganti kartu | UC5 |
| `/admin/attendance` | Absensi harian | UC6 |
| `/admin/devices` | Perangkat & mode alat | UC9 |
| `/admin/schedule` | Jadwal kerja | UC7 |
| `/admin/holidays` | Hari libur | UC7 |
| `/admin/report` | Rekap bulanan | UC8 |
| `/admin/settings` | Pengaturan klinik | UC4 |
| `/admin/security` | Akun & sesi | UC11 |
| `/admin/audit` | Audit log | UC11 |
| `/admin/system` | Status sistem | UC12 |

---

## 2. Login & sesi (UC4)

- Buka `/login`, isi username + password admin.
- Password di-hash **bcrypt cost 12**; sesi disimpan sebagai cookie `HttpOnly`,
  `Secure` (produksi), `SameSite=Lax`.
- Rate limit login: 5 percobaan / menit per IP.
- Ganti password di **`/admin/security`** (min 12 karakter) — bukan lewat `.env`.
- Semua sesi lama otomatis dicabut saat password berubah.
- `POST /logout` untuk keluar.

## 3. Landing publik & kiosk (UC10)

- `/` menampilkan nama klinik, sapaan, status device online/offline, jam.
- `?kiosk=1` = tampilan besar untuk layar di ruang tunggu.
- Tombol arah **MASUK / PULANG** di landing dapat mengubah arah alat (one-shot).
- Data yang tampil diatur di `/admin/settings` (nama, alamat, telepon, welcome,
  tagline, catatan privasi, tampil/tidak nama).
- **Tidak menampilkan data absensi karyawan** ke publik.

## 4. Dashboard `/admin` (UC1)

- KPI: hadir hari ini, terlambat, sakit/izin, jadwal, device online.
- Panel **tap terbaru** (SSE, otomatis).
- Panel **kartu menunggu** (mode ENROLL) dengan tombol daftarkan.
- Tombol mode alat: **ABSEN / ENROLL**, dan arah **MASUK / PULANG**.
- Reload ter-debounce saat event SSE masuk (tidak mengganggu isian form).

## 5. Staf & kartu (UC5)

`/admin/staff`
- Cari nama/NIP/UID, filter aktif/nonaktif, pagination.
- Tambah staf: nama, UID kartu, telepon, tanggal masuk, NIP, jabatan.
- Detail staf: riwayat absensi, ganti kartu (`/admin/staff/{id}/card`).
- **Hapus permanen:** baris staf di-**DELETE** dari Supabase (bukan soft delete).
  Wajib ketik ulang UID kartu sebagai konfirmasi. Riwayat `attendance_logs` dan
  `work_schedules` staf itu ikut terhapus (FK cascade) dan tidak bisa dikembalikan.
- **Nonaktifkan** (Status = Nonaktif) tetap tersedia dan **tidak** menghapus riwayat;
  pakai ini kalau staf keluar tetapi payroll historis masih dibutuhkan.
- **UID bebas dipakai ulang:** unique index `staff_uid_active_key` hanya berlaku untuk
  staf yang belum dihapus (`deleted_at IS NULL`), jadi kartu bekas staf terhapus bisa
  didaftarkan ke staf baru.

`/admin/staff` — **Karyawan & RFID** (satu halaman)
- Daftar **kartu pending** dari mode ENROLL, refresh otomatis tiap 5 detik.
- **Daftarkan sebagai staf baru** (nama + UID) atau **pasangkan ke staf lama**.
- Buang pending jika kartu salah.
- Ubah mode alat di `/admin/devices` (alat polling tiap 1 detik).

## 6. Absensi (UC6)

`/admin/attendance`
- Filter tanggal, status, cari nama.
- Daftar staf **belum tercatat** pada tanggal itu.
- Koreksi jam masuk/pulang; status `hadir` / `sakit` / `izin` / `cuti`.
- Menandai sakit/izin/cuti **tidak ditimpa** oleh tap kartu berikutnya.
- Hapus satu catatan (tercatat di audit log).
- Telat & pulang cepat dihitung otomatis; bisa dikoreksi manual.

## 7. Jadwal & hari libur (UC7)

`/admin/schedule`
- Jadwal per tanggal per staf: jenis `kerja` / `libur`, jam mulai/selesai, catatan.
- Navigasi minggu sebelumnya/berikutnya.
- Jadwal per tanggal **menang** atas jam klinik default saat menilai telat/pulang cepat.

`/admin/holidays`
- Hari libur per tahun. Tanggal libur tidak dihitung sebagai jadwal kerja
  (tidak menambah ALPHA).

## 8. Rekap & export (UC8)

`/admin/report?month=YYYY-MM`
- Kolom: jadwal kerja, hadir, sakit, izin, cuti, **ALPHA**, % kehadiran,
  hari terlambat, total menit terlambat, pulang cepat, total jam kerja.
- **ALPHA** = jadwal kerja ≤ hari ini − (hadir+sakit+izin+cuti), libur dikecualikan.
- `GET /admin/report.csv` → CSV UTF-8 BOM (rapi di Excel).
- `GET /admin/report.xlsx` → Excel `.xlsx` asli (multi-sheet).
- `POST /admin/report/delete` → hapus absensi bulan tersebut (staf/jadwal tetap).
- Tanda tangan laporan diambil dari `/admin/settings`.

## 9. Perangkat & mode (UC9)

`/admin/devices`
- Daftar device, lokasi, status **online ≤ 30 detik** (`last_seen`), firmware version.
- Tambah/edit device, aktif/nonaktif, ganti mode.
- Heartbeat dikirim setiap tap dan setiap enroll.

Mode alat:
- `absen` → tap dicatat sebagai absensi.
- `enroll` → tap hanya mengirim UID ke dashboard (tidak dicatat).
- Arah `masuk`/`pulang` bersifat one-shot: setelah tap sukses kembali ke `masuk`.

## 10. Pengaturan klinik (UC4)

`/admin/settings`
- Nama klinik, alamat, telepon, tanda tangan laporan.
- Jam masuk, toleransi (menit), jam pulang, cooldown antar-tap.
- Teks landing publik.
- Semua perubahan berlaku tanpa restart.

## 11. Keamanan akun (UC11)

`/admin/security`
- Profil: display name.
- Ganti password (min 12, konfirmasi).
- Daftar sesi aktif: IP, user agent, terakhir aktif.
- Cabut satu sesi atau semua sesi lain.

`/admin/audit`
- 200 aksi terakhir: login, ganti password, CRUD staf/kartu/jadwal/absensi,
  hapus rekap, mode device.

## 12. Status sistem (UC12)

`/admin/system`
- Ping DB + latency, uptime proses, versi Go/OS, migrasi terpasang,
  jumlah device online, kartu pending.
- Berguna sebelum & sesudah deploy.
