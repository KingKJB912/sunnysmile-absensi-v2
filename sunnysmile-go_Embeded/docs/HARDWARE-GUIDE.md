# Panduan Hardware — Alat dalam Kotak Embedded

Status: alat sudah dirakit & di-wrapping dalam kotak. Usecase: UC1, UC2, UC3, UC13.
Skematik & pin detail: `hardware/WIRING-ESP32.md`.

---

## 1. Isi kotak

| Komponen | Fungsi |
|---|---|
| ESP32 DOIT DevKit V1 (30-pin) | Otak alat, WiFi, HTTP |
| MFRC522 + kartu MIFARE 1K | Baca UID kartu |
| LCD 16×2 I2C (0x27) | Nama + status absensi |
| Push button di **D13** | Mode ABSEN↔ENROLL, arah MASUK↔PULANG |
| Adaptor 5V | Power (bukan lagi laptop) |

Buzzer/LED **tidak dipasang** (`HAS_BUZZER_LED 0`) — feedback utama lewat LCD.

## 2. Menyalakan alat

1. Colok adaptor 5V ke kotak.
2. Tunggu ±5 detik. LCD menampilkan:
   `SunnySmile` / `Connect WiFi...` → `API OK:3000` / IP alat → `ABSEN | MASUK` / `Tempel kartu...`.
3. Jika LCD tetap `Connect WiFi...`: kotak tidak menemukan WiFi klinik
   (lihat §7).

> `API OK:3000` adalah teks bawaan firmware (nomor lama) — yang penting bukan
> angka, tapi keberadaan `API OK`. Server produksi berjalan di port 8080 di balik Nginx.

## 3. Arti tampilan LCD

| LCD | Arti |
|---|---|
| `ABSEN \| MASUK` | Siap mencatat absen masuk |
| `ABSEN \| PULANG` | Siap mencatat absen pulang |
| `Mode: ENROLL` | Siap mendaftarkan kartu baru |
| `UID: xxxx` / `Absen OK (200)` | Tap berhasil |
| `UID: xxxx` / `Pulang OK` | Absen pulang berhasil |
| `UID: xxxx` / `Kartu blm daftar` | Kartu belum terdaftar (daftarkan lewat admin) |
| `UID: xxxx` / `Offline (Queued)` | WiFi/server mati; tap disimpan, dikirim otomatis nanti |
| `UID: xxxx` / `HTTP Err nnn` | Server menolak (401 = device secret salah) |
| `UID: xxxx` / `NTP blm sinkron` | Jam belum benar; tap ditolak sementara |
| `UID baru: xxxx` | Kartu terkirim ke dashboard (mode ENROLL) |

## 4. Tombol D13

| Aksi | Efek |
|---|---|
| Tekan singkat (< 1,2 s) | Ganti mode: `ABSEN` ↔ `ENROLL` |
| Tahan ≥ 1,2 s (saat ABSEN) | Ganti arah: `MASUK` ↔ `PULANG` |
| Tahan ≥ 1,2 s (saat ENROLL) | Diabaikan (LCD `Long press n/a`) |

Arah `PULANG` bersifat **sekali pakai**: setelah tap sukses kembali ke `MASUK`.
Mode juga bisa diubah dari `/admin/staff` — alat polling tiap 1 detik.

## 5. Cara absen (UC1/UC2)

**Masuk:**
1. Pastikan LCD `ABSEN | MASUK`.
2. Tempel kartu ke reader (jarak < 3 cm, tahan ±1 detik).
3. LCD menampilkan nama + status; dashboard admin ikut update.

**Pulang:**
1. Tahan tombol D13 ±1,5 detik → LCD `ABSEN | PULANG`.
2. Tempel kartu. LCD `Pulang OK`; arah kembali `MASUK`.

## 6. Mendaftarkan kartu baru (UC3)

1. Admin buka `/admin/staff` → **Mode ENROLL** (atau tekan D13 sekali).
2. Tempel kartu baru → LCD `UID baru:`.
3. Kartu muncul di panel pending admin → isi nama → simpan.
4. Admin set **Mode ABSEN**.
5. Uji tap: LCD harus menampilkan nama karyawan.

## 7. Perawatan & troubleshooting

| Gejala | Penyebab | Tindakan |
|---|---|---|
| LCD mati / kosong | Power LCD / kontras | Cek adaptor, kabel I2C, putar VR1 kontras |
| LCD `Connect WiFi...` terus | SSID/password salah, 5 GHz, router mati | Perbaiki `config.h`, flash ulang; pakai 2.4 GHz |
| `HTTP Err 401` | `DEVICE_SECRET` ≠ `DEVICE_KEY` server | Samakan secret, flash ulang |
| `Kartu blm daftar` padahal baru daftar | UID salah / beda kartu | Daftarkan ulang lewat mode ENROLL |
| Tap tidak terbaca | Kartu jauh / reader kotor | Dekatkan, bersihkan permukaan reader |
| Jam 1970 / NTP belum sinkron | Internet/NTP diblokir | Tunggu sinkron header `Date`; cek internet |
| Alat sering offline | WiFi lemah di dalam kotak | Pindahkan/router lebih dekat, cek antena tidak terhalang logam |

Kartu rusak/ hilang: cabut kartu lama di detail staf, daftarkan kartu baru.
Kartu bekas karyawan keluar: **Nonaktifkan** staf (riwayat aman) atau **Hapus permanen**
(konfirmasi ketik UID; riwayat ikut terhapus). UID bekas staf terhapus bisa dipakai ulang.

## 8. Membuka & merawat kotak

1. Matikan adaptor sebelum membuka.
2. Buka penutup sesuai desain kotak (sekrup / klip).
3. Jangan cabut kabel saat alat menyala (risiko korosi & reset).
4. Cek berkala: konektor USB longgar, debu di reader, kabel I2C.
5. Jangan menaruh kotak di area basah/terkena sinar matahari langsung.
6. Jika perlu flash ulang: buka kotak, colok USB ESP32 ke laptop
   (port ada di board ESP32, bukan di luar kotak).

## 9. Batas operasional

- WiFi harus **2.4 GHz** (ESP32 tidak mendukung 5 GHz).
- Alat butuh internet untuk absensi real-time; tanpa internet tap masuk antrian
  (`LittleFS`, kapasitas terbatas) dan dikirim saat online — hindari offline lama.
- HTTPS firmware memakai `setInsecure()` (tanpa pin CA).
- Ganti `DEVICE_SECRET` + hapus `DEVICE_KEY_LEGACY` setelah semua alat di-flash ulang.
