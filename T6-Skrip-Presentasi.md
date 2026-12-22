# T6 — Skrip Presentasi (Hybrid)

**Judul:** System's Data Flow — SunSmile, Sistem Absensi RFID Klinik Gigi
**Mata kuliah:** CE631L Embedded System Design Lab — Pertemuan 8, Tugas Terstruktur 6 (Sub-CPMK 6)
**Durasi target:** ±15 menit (±26 slide, rata-rata ±34 detik/slide)
**Tim:** Matthew Christian • Saviero Alim Pranoto • Kevin Jeremy Berutu • Frederick Djajalesmana

> **Cara pakai (hybrid):** teks *miring dalam tanda kutip* = **kata-per-kata** (buka, tutup, slide teknis berat). Poin-poin biasa = **talking points**, sampaikan dengan bahasa sendiri. Jangan baca slide; ceritakan maknanya. Bergantian antar-anggota bila perlu (pembagian usulan di tiap slide).

**Pembagian usulan:** Pembuka + Lensa 1 (slide 1–8) → Matthew; Lensa 2–3 (slide 9–13) → Saviero; End-to-end & server (14–17) → Kevin; Race/timing/verifikasi (18–21) → Frederick; Status, acceptance, langkah berikutnya, penutup (22–26) → Matthew.

> **Catatan revisi:** judul tiap slide dipendekkan agar mudah dibaca sekilas. Diagram sequence dan alur backend masing-masing dipecah menjadi **dua slide** supaya teks diagram lega (font dinaikkan ke 22px).

> **Catatan implementasi aktual (Des 2026):** slide memakai desain awal (OLED SSD1306,
> saklar SPDT, buzzer, firmware S1–S8, backend TS). Rakitan final memakai **LCD 16×2 I2C**,
> **push button D13**, adaptor 5V, firmware `esp32-absensi`, dan backend **Go single
> binary + Supabase**. Saat presentasi, sebut perbedaan ini sekali di slide status.

---

## Slide 1 — Judul
**[Buka, kata-per-kata]**

*"Selamat siang, Pak Darren, dan teman-teman sekalian. Kami dari kelompok SunSmile. Hari ini kami mempresentasikan Tugas Terstruktur 6 dengan topik System's Data Flow.*

*Sistem yang kami bangun adalah absensi RFID untuk klinik gigi. Di midterm kami sudah memetakan modul-modul sistem. Nah, di T6 ini kami memetakan aliran data di antara modul-modul tersebut — bagaimana satu potong data, yaitu uid, arah, dan waktu, berjalan mulai dari kartu RFID, melewati task dan buffer di firmware, sampai akhirnya menjadi baris di database dan tampil di dashboard.*

*Kami memakai kerangka dari buku Elecia White edisi 2024, Bab 6, dan studi kasusnya adalah kode asli proyek kami — bukan contoh teoretis. Anggota kami: saya Matthew, bersama Saviero, Kevin, dan Frederick."*

## Slide 2 — Midterm = modul, T6 = aliran data
- **Pesan inti:** midterm = peta statis (modul), T6 = dimensi gerak (aliran).
- T4 sudah selesai: 8 namespace firmware + 8 modul backend — kami sudah tahu *ada apa saja*.
- T6 menjawab pertanyaan lanjutan: **siapa yang membangun data, buffer apa yang menampungnya, state mana yang memproses.**
- Kutip RPKPS: alur boleh dituangkan lewat **tasks, states, atau shared data buffers** — kami memakai ketiganya sekaligus.

## Slide 3 — Tiga cara melihat aliran
- Tiga lensa memandang **aliran yang sama**:
  1. **Tasks** — siapa mengerjakan apa, kapan, dan apakah memblokir (main loop, priority inversion).
  2. **States** — di keadaan mana sistem berada, apa yang mengubahnya (state-centric, event-centric).
  3. **Buffers** — data apa yang dibawa, seberapa besar, siapa pemiliknya (race condition, critical section).
- Tegaskan: ketiganya **bukan pilihan eksklusif**. SunSmile memakai ketiganya: task di super-loop, FSM sebagai orkestrator, buffer sebagai pembawa data.
- Transisi: *"Mari kita mulai dari lensa pertama, tasks — dan lihat dulu komponen apa saja yang ada."*

## Slide 4 — Modul sensor & aktuator (S1–S4)
- Firmware punya 8 modul; kita bagi dua bagian. Ini **lapisan perangkat**: sumber & tujuan data.
- **S1 hal_pins** — HAL pin GPIO + konstanta waktu (200 ms poll, 50 ms debounce).
- **S2 drv_rfid** — baca UID MFRC522 via SPI: `byte[4]` → String HEX.
- **S3 drv_display** — OLED SSD1306 128×64, kode error E1–E5.
- **S4 drv_switch_buzz** — debounce saklar, buzzer, LED.
- Poin kunci: *"Di sini aliran bermula — RFID menghasilkan UID, saklar menghasilkan mode, OLED & buzzer jadi konsumen data."*

## Slide 5 — Modul jaringan & logika (S5–S8)
- Ini **lapisan atas**: jaringan & otak.
- **S5 net_wifi** — WiFi STA + auto-reconnect 5 detik.
- **S6 net_time** — NTP zona WIB UTC+7, dicek non-blocking.
- **S7 net_api** — HTTP `GET /employee/{uid}` dan `POST /scan`.
- **S8 app_fsm** — FSM 8-state non-blocking, orkestrator sistem.
- Poin kunci: *"S5–S7 yang membawa data keluar perangkat menuju server; S8 yang mengoordinasikan semuanya dalam satu super-loop. Inilah 'modul' dari midterm — T6 memetakan aliran di antara mereka."*

## Slide 6 — Backend: gerbang & penilai
- Alat hanya memanggil **dua endpoint**: `/scan` dan `/employee`. Sisanya melayani dashboard klinik.
- **POST /scan** terima `{uid, arah, waktu, device_id}`; **services/attendance.ts → prosesScan()** yang memvalidasi UID, menghitung telat, lalu UPDATE + INSERT.
- Route lain: `/dashboard` (agregasi), `/schedule` (jadwal & toleransi), `/request` (izin pekerja paruh-waktu), `/auth` (login).
- Poin kunci yang akan diulang terus: *"Keputusan 'hadir atau telat' diambil di server, bukan di firmware. Alat cukup mengirim fakta mentah."*

## Slide 7 — 8 task: blocking atau tidak *(talking points + tunjuk diagram)*
- **Tunjuk diagram.** Super-loop memanggil 4 task setiap iterasi.
- Sebut istilah White: ini pola **cooperative / polling loop**.
- Bahaya utamanya: satu task yang blocking **menahan semua yang lain**.
- Akui jujur: itu masalah **P1** yang tim sudah tuliskan sendiri di `app_fsm.h`. (*"Kami tidak menyembunyikannya — akan kami buka di slide berikutnya."*)

## Slide 8 — Non-blocking, kecuali dua task
- Telusuri tabel: hampir semua task **non-blocking** (wifi, time, switch, fsm, rfid poll rate-limit 200 ms).
- **Dua pengecualian blocking:** `HTTPClient POST/GET` (timeout 2 detik, di state UPLOAD/WRITE) dan `net_wifi::connect()` (≤10 detik, hanya di `setup()`, jadi diterima).
- **Utang teknis P1:** saat HTTP upload, poll kartu & debounce saklar berhenti → **scan beruntun bisa terlewat**.
- Mitigasi: pindah HTTP ke **core kedua ESP32** (dual-core), atau state machine yang mengembalikan kontrol tiap langkah. Ini pintu masuk ke diskusi many-to-one di White.

## Slide 9 — Satu FSM, semua perilaku *(talking points)*
- **Tunjuk diagram.** Seluruh perilaku firmware dalam satu peta: **8 state**.
- Transisi dipicu **event sensor** (poll kartu) dan **event waktu** (millis).
- Highlight: state `WRITE_*` bisa **di-abort kapan pun** saklar kembali ke READ — ini contoh **transisi "hidden"** yang White minta kita buat eksplisit.

## Slide 10 — Semua transisi di satu tempat (tabel)
- Sebut bahwa tabel ini adalah **hasil langsung dari state-centric**: semua transisi hidup di satu tempat, jadi bisa diaudit baris per baris.
- Telusuri alur normal: `IDLE → SCAN → UPLOAD → HASIL → IDLE`.
- Lalu jalur write: `WRITE_HANDSHAKE → WRITE_TULIS → WRITE_HASIL`.
- Dan jalur gagal: **semua kegagalan berkumpul di ERROR_STATE** → render E1–E5 → beep 2× → LED merah → pulih ke IDLE.
- Kalimat kunci: *"Setiap state hanya punya satu tanggung jawab yang bisa diaudit."* (White: one responsibility per state.)

## Slide 11 — Satu UID, lima wujud *(talking points)*
- **Tunjuk diagram.** Kalimat besarnya: *"Satu UID, lima wujud berbeda sepanjang jalan."*
- Data **tidak dikirim utuh** — ia berubah bentuk tiap batas modul: `byte mentah → String HEX → uint64 → JSON → frame TCP → kolom database`.
- Inilah jawaban White soal shared data buffers: yang bergerak bukan "data", tapi **representasi** data.

## Slide 12 — Tiap buffer: ukuran & pemilik
- Setiap buffer punya **tipe, ukuran, lifetime, dan pemilik** yang jelas — ini yang mencegah buffer liar.
- Contoh penting: `lastUidBig` = 8 byte (uint64), lifetime SCAN→UPLOAD; `payload JSON` ≈ 95 byte, hidup hanya satu call.
- Buffer firmware besar-besaran hanya **sementara**; yang permanen ada di PostgreSQL (`scan_log` immutable untuk audit).
- **Keputusan sadar:** UID disimpan sebagai **uint64 8 byte**, bukan String, untuk menghemat SRAM — String memperbanyak alokasi heap di ESP32 yang cuma 520 KB.

## Slide 13 — Kamus data firmware
- Beda dengan tabel buffer: ini **kamus makna** — setiap variabel punya tipe, arti, dan masa hidup.
- Sorot `state` & `stateStart` (hidup selama firmware), sisanya mati bersama transisinya (mis. `lastUid` hanya SCAN→HASIL).
- **Aturan emas:** *"Semakin pendek masa hidup sebuah variabel, semakin kecil jendela race condition-nya."* — ini jembatan ke slide race condition nanti.

## Slide 14 — Aliran naik: kartu → ESP32 → server *(talking points, tunjuk diagram 1/2)*
- **Tunjuk diagram sequence bagian 1.** Satu tap kartu → satu request tervalidasi.
- Telusuri peran: **Asisten (kartu) → MFRC522 → ESP32 app_fsm → Server**.
- Ikuti datanya: UID 4 byte lewat SPI (poll 200 ms) → di-buffer sebagai `lastUid` (HEX) & `lastUidBig` (uint64) → cek WiFi + NTP → `POST /scan` → server validasi → balas 200/4xx → di-parse jadi `ScanResult` → OLED + beep + LED.
- Berhenti di tiap "lompatan modul" dan sebut bentuk datanya berubah apa.

## Slide 15 — Aliran di server: simpan & tampil *(talking points, tunjuk diagram 2/2)*
- **Tunjuk diagram sequence bagian 2.** Peran: **Server → Supabase PostgreSQL → Dashboard**.
- Telusuri: `SELECT employee` → kalau tidak ada: `404 → E3`; kalau ada: `SELECT schedule` → hitung `late` → `UPDATE schedule` → `INSERT scan_log` (audit).
- Terakhir, **Supabase Realtime** mendorong perubahan ke dashboard → status tim berubah real-time.
- Simpulkan: *"Server memutuskan dan mencatat; dashboard hanya menampilkan hasilnya."*

## Slide 16 — Validasi & identifikasi di server *(talking points, tunjuk diagram 1/2)*
- **Tunjuk diagram alur server bagian 1.** `POST /scan` → validasi `{uid, arah, waktu}`.
- Jalur gagal: body tidak valid → **400**; `SELECT employee` kosong → **404 → firmware E3**; tidak terjadwal → **404 → firmware E2**.
- Tiga alasan penilaian di server:
  1. Jam masuk/toleransi bisa berubah **tanpa re-flash** firmware.
  2. Semua alat pakai **timestamp NTP yang sama** → tanpa drift antar perangkat.
  3. **Agregasi bulanan mustahil** di SRAM 520 KB.

## Slide 17 — Hitung telat, catat, balas *(talking points, tunjuk diagram 2/2)*
- **Tunjuk diagram alur server bagian 2.** Keputusan berdasarkan `arah`:
  - `masuk` → `late = max(0, scan − 08:00)`.
  - `pulang` → `early = max(0, 17:00 − scan)`.
- Lalu `UPDATE schedule` (status, check_in, late) → `INSERT scan_log` (audit) → balas `200 {nama, status, terlambat_menit, pulang_cepat_menit}`.
- Simpulkan: *"Ini contoh memindahkan kompleksitas ke tempat yang tepat."*

## Slide 18 — Jalur data saat gagal
- Setiap kegagalan (E1–E5) punya **jalur data yang terdefinisi** — tidak ada data setengah-jadi yang ditulis.
- Telusuri singkat: E1 WiFi mati (payload belum dibuat), E2 timeout (tak ada response), E3 UID tak terdaftar (404 sebelum UPDATE), E4 NTP belum sinkron (upload dibatalkan sebelum payload — cegah timestamp salah), E5 UID >4 byte (ditolak dini — cegah truncation diam-diam).
- **Prinsip:** validasi (WiFi, NTP, ukuran UID) terjadi *sebelum* payload dibangun → `scan_log` hanya diisi setelah UPDATE sukses.

## Slide 19 — Shared state: kecil, dijaga
- Buka dengan White: *"Avoiding race conditions."*
- Variabel bersama file-scope cuma sedikit: `lastUid`, `lastUidBig`, `lastNama`, `state`, `stateStart`, `readMode`.
- **Mengapa aman sekarang?** Super-loop **single-threaded** — satu task jalan pada satu waktu, tanpa preemption. Jadi **belum perlu** volatile/mutex, selama semua akses di dalam `loop()`.
- **Titik rawan:** kalau HTTP dipindah ke **core kedua** (usulan P1), `lastUid`/`lastUidBig` diakses dua task bersamaan → butuh **critical section** atau **message queue** (salinan pesan), bukan variabel bersama. *"Ini pemicu priority inversion klasik yang White sebutkan."*

## Slide 20 — Konstanta waktu & alasannya
- Tiap konstanta waktu **punya alasan** — telusuri tabel.
- RFID poll 200 ms (5 Hz): responsif tapi tidak spam SPI; debounce 50 ms hilangkan bounce mekanis; HTTP timeout 2 s; state HASIL/ERROR 3 s untuk dibaca pengguna; handshake retry 100 ms timeout 10 s; WiFi connect ≤10 s hanya saat boot.
- **Angka target:** dari tempel kartu → OLED tampil hasil **< 2 detik**, didominasi round-trip HTTP. Itu alasan poll 200 ms & timeout 2 s dipilih — agar konsisten dengan target ini.

## Slide 21 — Uji aliran data
- *"Bagaimana kita tahu data benar-benar mengalir benar?"* — tiga level:
  1. **Level perangkat:** serial log ber-prefix (`[RFID] UID...` → `[NET] POST...` → `[NET] OK...`). Rantai prefix membuktikan data berjalan modul demi modul.
  2. **Level server:** `curl` + query `SELECT * FROM scan_log` → isolasi backend tanpa hardware.
  3. **Level sistem:** dashboard real-time lewat Supabase Realtime → sensor sampai layar.
- Butir favorit: **kode E1–E5 di OLED** berperan sebagai *"stack trace fisik"* saat alat terpasang di dinding tanpa PC.

## Slide 22 — Status: selesai vs belum
- Kami pisahkan **yang terbukti dari yang masih desain** — ini penting untuk kredibilitas di depan penguji.
- **Teruji di hardware:** S1–S5, S8 (pin, baca UID, OLED, debounce, status WiFi, transisi FSM).
- **Simulasi/mock:** jalur HTTP GET/POST diuji dengan server tiruan; handshake WRITE pakai antrean dummy.
- **Belum:** backend & database belum dideploy ke alat; NTP outbound belum aktif; verifikasi E2E belum dijalankan.
- Kalimat kunci: *"Rantai kartu → ESP32 → OLED sudah terbukti; rantai ESP32 → server → database masih desain sampai backend dideploy."*

## Slide 23 — Skenario → hasil terukur
- Delapan skenario menjadi **daftar centang saat integrasi** — termasuk **jalur gagal**, bukan cuma jalur bahagia.
- Sebut cepat: happy path (nama + jam + 1 baris scan_log), UID tak terdaftar → E3, WiFi mati → E1, NTP belum sinkron → E4, server timeout → E2, UID >4 byte → E5, tap ganda cepat → aman (debounce + state HASIL), saklar flip saat WRITE → abort.
- Poin kunci: *"Tiap skenario punya hasil yang bisa diperiksa — bukan asumsi."*

## Slide 24 — Dari hardware ke online penuh
- Urutan penting: **deploy dulu, baru integrasi.**
- Alur 5 langkah: 🔧 deploy backend+DB → ⏰ NTP nyata → 📡 read exchange → 🔄 write handshake → ✅ verifikasi E2E.
- **Satu penghambat:** backend + database belum dideploy → langkah 3–5 tertahan.
- Prinsip: *"Melompat urutan berarti menguji aliran di atas fondasi yang belum ada."*

## Slide 25 — Aliran jelas = mudah di-debug
- **Yang sudah beres:** task, state, buffer terdefinisi; super-loop kooperatif; FSM 8-state non-blocking; penilaian di server.
- **Yang masih terbuka:** HTTP blocking (P1) — jalur naik: core kedua atau FSM asinkron + message queue (sekalian hilangkan risiko race).
- **Peta ke White Ch.6:** Tasks → toggle 4; State machines → toggle 6–7; Buffers & race → toggle 8–9, 13.
- Pelajaran: *"Memisahkan komputasi ke server menyederhanakan firmware dan membuat data konsisten lintas alat."*
- Berikutnya: T7 (power), T8 (UX) — alur data ini tulang punggung keduanya.

## Slide 26 — Penutup *(kata-per-kata)*
**[Tutup]**

*"Jadi kesimpulan kami: aliran yang jelas berarti sistem yang bisa di-debug. Dari tiga lensa White Ch.6 — tasks, states, dan buffers — kami menunjukkan bahwa data di SunSmile bergerak dengan aturan yang terdefinisi, gagal dengan jalur yang jelas, dan dinilai di tempat yang tepat.*

*Referensi utama kami adalah White edisi 2024 Bab 6, RPKPS CE631L, dan kode proyek SunSmile sendiri.*

*Terima kasih atas perhatiannya, Pak Darren. Kami siap menerima pertanyaan dan diskusi."*

---

## Antisipasi Pertanyaan (Q&A)

**Q: Kenapa tidak pakai RTOS langsung?**
A: Untuk beban sekarang, super-loop kooperatif sudah cukup dan lebih sederhana untuk di-debug. RTOS baru bernilai ketika HTTP dipindah ke core kedua (P1) — di situ shared state butuh message queue/critical section. Kami sudah mengantisipasi arah itu.

**Q: Kalau HTTP blocking, kenapa tidak pakai `<millis()` schedule?**
A: Betul, itu solusinya. Kami sadar P1 dan sudah menuliskan mitigasi: core kedua atau state machine yang mengembalikan kontrol antar-langkah. Untuk saat ini kami utamakan aliran data yang benar dulu, lalu optimasi.

**Q: Kenapa keputusan telat di server, bukan di alat?**
A: Tiga alasan: jam masuk bisa berubah tanpa re-flash; semua alat pakai timestamp NTP yang sama (tanpa drift); agregasi bulanan mustahil di SRAM 520 KB.

**Q: Bagaimana mencegah data korup saat gagal?**
A: Validasi (WiFi, NTP, ukuran UID) dilakukan *sebelum* payload dibangun; `scan_log` diisi hanya setelah UPDATE sukses. Tidak ada baris setengah-jadi.

**Q: Kenapa UID jadi uint64, bukan String?**
A: Menghemat SRAM. String memperbanyak alokasi heap di ESP32; uint64 tetap 8 byte di stack/statis.
