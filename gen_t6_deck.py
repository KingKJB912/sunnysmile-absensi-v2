# -*- coding: utf-8 -*-
"""Generate T6-SunSmile-DataFlow.html — deck presentasi T6 (System's Data Flow).
SVG mermaid di-inline dari folder T6-diagrams agar deck self-contained.
Jalankan: python gen_t6_deck.py
"""
import os, re, io

D          = r"D:\Sunnysmile_Embeded_Project"
DIAG_DIR   = os.path.join(D, "T6-diagrams")
OUT        = os.path.join(D, "T6-SunSmile-DataFlow.html")

def svg(name):
    p = os.path.join(DIAG_DIR, name)
    s = io.open(p, encoding="utf-8").read()
    # bersihkan deklarasi xml + doctype agar aman di-inline
    s = re.sub(r"<\?xml[^>]*\?>", "", s)
    s = re.sub(r"<!DOCTYPE[^>]*>", "", s, flags=re.S).strip()
    # paksa ukuran penuh mengikuti container (buang width/height inline pertama)
    s = re.sub(r'(<svg[^>]*?)\swidth="[^"]*"', r"\1", s, count=1)
    s = re.sub(r'(<svg[^>]*?)\sheight="[^"]*"', r"\1", s, count=1)
    # buang max-width inline (kalau tidak, diagram kecil tak ikut membesar)
    s = re.sub(r"max-width:\s*[\d.]+px;?\s*", "", s, count=1)
    s = s.replace("<svg ", '<svg class="diagram-svg" preserveAspectRatio="xMidYMid meet" ', 1)
    return s

DIAG = {
    "task":     svg("01-task-model.svg"),
    "fsm":      svg("02-state-machine.svg"),
    "seq1":     svg("03a-data-flow-uplink.svg"),
    "seq2":     svg("03b-data-flow-store.svg"),
    "buffer":   svg("04-buffer-map.svg"),
    "backend1": svg("05a-backend-validate.svg"),
    "backend2": svg("05b-backend-decide.svg"),
}

# ---------------------------------------------------------------------------
# HEAD + CSS
# ---------------------------------------------------------------------------
HEAD = r"""<!DOCTYPE html>
<html lang="id">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>SunSmile T6 — System's Data Flow | CE631L</title>
<link href="https://fonts.googleapis.com/css2?family=Bricolage+Grotesque:opsz,wght@12..96,400;12..96,600;12..96,800&family=IBM+Plex+Sans:wght@400;500;600;700&family=IBM+Plex+Mono:wght@400;500;600&display=swap" rel="stylesheet">
<style>
/* === SECTION: THEME TOKENS (Style T6 — "Blueprint / White Lab") === */
:root{
  --paper:#FFFFFF; --paper2:#F5F6F8; --ink:#0B0D10; --ink2:#2A3138;
  --muted:#69747e; --hair:#DDE2E7; --hair2:#C3CBD3;
  --cyan:#0E7C86; --cyan-deep:#0A3A40; --amber:#C97A0A; --coral:#C2453A;
  --mint:#127A63; --sky:#2C6FB0;
  --display:'Bricolage Grotesque',sans-serif;
  --body:'IBM Plex Sans',sans-serif;
  --mono:'IBM Plex Mono',monospace;
  --stage-bg:#E9ECEF; --slide-bg:#FFFFFF;
  --ease:cubic-bezier(0.16,1,0.3,1); --dur:.6s;
}
/* === SECTION: VIEWPORT BASE (FULL — mandatory) === */
html,body{width:100%;height:100%;margin:0;overflow:hidden;background:var(--stage-bg,#000)}
.deck-viewport{position:fixed;inset:0;overflow:hidden;background:var(--stage-bg,#000)}
.deck-stage{position:absolute;left:0;top:0;width:1920px;height:1080px;overflow:hidden;transform-origin:0 0;background:var(--slide-bg,#fff)}
.slide{position:absolute;inset:0;width:1920px;height:1080px;overflow:hidden;display:block;visibility:hidden;opacity:0;pointer-events:none;background:var(--slide-bg,#fff)}
.slide.active,.slide.visible{visibility:visible;opacity:1;pointer-events:auto;z-index:1}
img,video,canvas,svg{max-width:100%;max-height:100%}
.deck-controls{position:fixed;left:50%;bottom:22px;transform:translateX(-50%);z-index:1000}
@media print{html,body{width:1920px;height:auto;overflow:visible;background:#fff}.deck-viewport{position:static;overflow:visible;background:#fff}.deck-stage{position:static;width:auto;height:auto;transform:none!important;background:none}.slide{position:relative;display:block!important;visibility:visible!important;opacity:1!important;pointer-events:auto!important;width:1920px;height:1080px;break-after:page;page-break-after:always}.slide:last-child{break-after:auto;page-break-after:auto}.deck-controls{display:none!important}}
@media (prefers-reduced-motion:reduce){*,*::before,*::after{animation-duration:0.01ms!important;transition-duration:0.2s!important}}
/* === SECTION: BASE === */
*{margin:0;padding:0;box-sizing:border-box}
body{font-family:var(--body);color:var(--ink)}
/* === SECTION: BACKDROP (blueprint grid, terang) === */
.bg{position:absolute;inset:0;background:
  radial-gradient(900px 560px at 6% 4%,rgba(14,124,134,.06),transparent 60%),
  radial-gradient(900px 620px at 96% 98%,rgba(201,122,10,.05),transparent 60%),
  var(--paper)}
.bg::before{content:"";position:absolute;inset:0;
  background-image:linear-gradient(var(--hair) 1px,transparent 1px),linear-gradient(90deg,var(--hair) 1px,transparent 1px);
  background-size:64px 64px;
  -webkit-mask-image:radial-gradient(1400px 900px at 50% 40%,#000 45%,transparent 88%);
  mask-image:radial-gradient(1400px 900px at 50% 40%,#000 45%,transparent 88%);
  opacity:.55}
/* === SECTION: LAYOUT === */
.s-inner{position:relative;z-index:2;height:1080px;padding:56px 84px 84px;display:flex;flex-direction:column}
.topbar{display:flex;justify-content:space-between;align-items:center;font-family:var(--mono);font-size:20px;letter-spacing:2px;color:var(--muted)}
.topbar b{color:var(--cyan-deep);font-weight:600}
.kicker{display:inline-flex;align-items:center;gap:12px;font-family:var(--mono);font-size:21px;letter-spacing:2.5px;color:var(--cyan);background:rgba(14,124,134,.07);border:1px solid rgba(14,124,134,.35);padding:9px 20px;border-radius:999px;margin:18px 0 10px;width:fit-content}
.kicker.amber{color:var(--amber);border-color:rgba(201,122,10,.45);background:rgba(201,122,10,.08)}
h2{font-family:var(--display);font-size:66px;line-height:1.02;font-weight:800;letter-spacing:-1px;color:var(--ink)}
h2 i{font-style:normal;color:var(--cyan)}
h2 .sub{display:block;font-size:30px;font-weight:400;color:var(--muted);letter-spacing:0;margin-top:8px}
.lead{font-size:27px;color:var(--ink2);margin-top:10px;max-width:1600px;line-height:1.42}
/* === SECTION: CARDS / GRID === */
.grid2{display:grid;grid-template-columns:1fr 1fr;gap:22px;margin-top:22px}
.grid3{display:grid;grid-template-columns:1fr 1fr 1fr;gap:20px;margin-top:22px}
.grid4{display:grid;grid-template-columns:repeat(4,1fr);gap:18px;margin-top:22px}
.card{background:var(--paper2);border:1px solid var(--hair);border-radius:18px;padding:24px 26px;position:relative;overflow:hidden}
.card::before{content:"";position:absolute;left:0;top:0;bottom:0;width:6px;background:var(--cyan)}
.card.amber::before{background:var(--amber)}
.card.coral::before{background:var(--coral)}
.card.mint::before{background:var(--mint)}
.card.sky::before{background:var(--sky)}
.card h4{font-family:var(--mono);font-size:19px;letter-spacing:1.5px;color:var(--muted);margin-bottom:8px;text-transform:uppercase}
.card h3{font-size:28px;font-weight:700;line-height:1.18;color:var(--ink)}
.card p{font-size:22px;line-height:1.45;margin-top:8px;color:var(--ink2)}
.card .num{font-family:var(--display);font-size:46px;font-weight:800;color:var(--cyan);line-height:1}
/* === SECTION: TABLE === */
table.t{width:100%;border-collapse:collapse;margin-top:20px;font-size:21px}
table.t th{font-family:var(--mono);font-size:18px;letter-spacing:1.5px;text-align:left;background:var(--ink);color:#EAF6F7;padding:12px 16px;text-transform:uppercase}
table.t td{padding:11px 16px;border-bottom:1px solid var(--hair);vertical-align:top;line-height:1.38;color:var(--ink2)}
table.t tr:nth-child(even) td{background:var(--paper2)}
table.t tr td:first-child{font-family:var(--mono);font-weight:600;color:var(--cyan-deep);white-space:nowrap}
/* === SECTION: BADGES / CHIPS === */
.badge{font-family:var(--mono);font-size:19px;padding:6px 14px;border-radius:999px;display:inline-block;font-weight:600}
.b-ok{background:rgba(18,122,99,.12);color:var(--mint);border:1px solid rgba(18,122,99,.4)}
.b-amber{background:rgba(201,122,10,.14);color:var(--amber);border:1px solid rgba(201,122,10,.45)}
.b-coral{background:rgba(194,69,58,.12);color:var(--coral);border:1px solid rgba(194,69,58,.42)}
.b-sky{background:rgba(44,111,176,.12);color:var(--sky);border:1px solid rgba(44,111,176,.4)}
.mono{font-family:var(--mono)}
/* === SECTION: DIAGRAM FRAME === */
.diagram-frame{flex:1;min-height:0;margin-top:18px;background:var(--paper);border:1px solid var(--hair2);border-radius:16px;padding:14px 18px;display:flex;align-items:center;justify-content:center;overflow:hidden;box-shadow:0 2px 14px rgba(11,13,16,.05)}
.diagram-svg{width:100%;height:100%;display:block}
.diagram-svg.h-narrow{max-width:1180px;margin:0 auto}
/* slide diagram: rapatkan header agar frame diagram lebih tinggi */
.slide.diagram .s-inner{padding:30px 64px 38px}
.slide.diagram .kicker{margin:8px 0 4px;font-size:19px;padding:6px 16px}
.slide.diagram h2{font-size:40px;line-height:1.06}
.slide.diagram .diagram-frame{margin-top:10px;padding:8px 10px}
.slide.diagram .lead{font-size:20px;margin-top:8px;line-height:1.3}
/* paksa teks diagram lebih besar (sequence menulis font-size inline 16px) */
.diagram-svg text.actor,.diagram-svg .messageText,.diagram-svg .messageText tspan,
.diagram-svg .loopText,.diagram-svg .loopText tspan,.diagram-svg .labelText,
.diagram-svg .noteText,.diagram-svg .noteText tspan{font-size:22px!important}
.diagram-svg .sequenceNumber{font-size:18px!important}
/* === SECTION: FLOW STRIP === */
.flow{display:flex;align-items:stretch;gap:0;margin-top:22px}
.step{flex:1;background:var(--paper2);border:1px solid var(--hair);padding:18px 14px;text-align:center;position:relative}
.step:first-child{border-radius:14px 0 0 14px}.step:last-child{border-radius:0 14px 14px 0}
.step+.step{border-left:2px dashed var(--hair2)}
.step b{display:block;font-size:21px;margin:4px 0 3px;color:var(--ink)}
.step span{font-family:var(--mono);font-size:17px;color:var(--muted)}
.step .s-ico{font-size:30px}
/* === SECTION: ANIMATIONS === */
.reveal{opacity:0;transform:translateY(28px);transition:opacity var(--dur) var(--ease),transform var(--dur) var(--ease)}
.slide.visible .reveal{opacity:1;transform:none}
.slide.visible .reveal.d1{transition-delay:.06s}
.slide.visible .reveal.d2{transition-delay:.16s}
.slide.visible .reveal.d3{transition-delay:.26s}
.slide.visible .reveal.d4{transition-delay:.36s}
.slide.visible .reveal.d5{transition-delay:.46s}
.pulse{width:11px;height:11px;border-radius:50%;background:var(--cyan);display:inline-block;animation:blink 1.6s infinite}
@keyframes blink{50%{opacity:.3}}
/* === SECTION: CHROME === */
.progress{position:fixed;left:0;bottom:0;height:5px;background:linear-gradient(90deg,var(--cyan),var(--amber));z-index:1002;width:0}
.pagenum{position:fixed;right:34px;bottom:22px;z-index:1001;font-family:var(--mono);font-size:21px;color:var(--muted);letter-spacing:2px}
.hint{position:fixed;left:34px;bottom:22px;z-index:1001;font-family:var(--mono);font-size:19px;color:var(--muted);letter-spacing:1px}
.edit-hotzone{position:fixed;top:0;left:0;width:80px;height:80px;z-index:10000;cursor:pointer}
.edit-toggle{position:fixed;top:16px;left:16px;z-index:10001;opacity:0;pointer-events:none;transition:opacity .3s;background:var(--amber);color:#fff;border:0;border-radius:10px;font-size:20px;padding:9px 13px;cursor:pointer}
.edit-toggle.show,.edit-toggle.active{opacity:1;pointer-events:auto}
body.editing [data-edit]{outline:2px dashed var(--amber);outline-offset:4px}
</style>
</head>
<body>
<div class="deck-viewport"><main class="deck-stage" id="deckStage">
"""

# ---------------------------------------------------------------------------
# SLIDES
# ---------------------------------------------------------------------------
def topbar(left, right):
    return f'<div class="topbar"><span>{left}</span><span><b>&#9679;</b> {right}</span></div>'

SLIDES = []
S = SLIDES.append

# --- 1 TITLE ---
S(f"""
<section class="slide active visible"><div class="bg"></div><div class="s-inner">
{topbar("CE631L EMBEDDED SYSTEM DESIGN LAB &bull; PERTEMUAN 8", "TUGAS TERSTRUKTUR 6 &mdash; SUB-CPMK 6")}
<div style="display:grid;grid-template-columns:1120px 1fr;gap:44px;align-items:center;flex:1">
  <div>
    <div class="kicker reveal d1">T6 &mdash; SOFTWARE FLOW</div>
    <h1 class="reveal d2" style="font-family:var(--display);font-size:118px;line-height:.98;font-weight:800;letter-spacing:-3px;margin-top:6px">System's<br><i style="font-style:normal;color:var(--cyan)">Data Flow</i></h1>
    <p class="lead reveal d3" style="margin-top:26px;font-size:30px">Bagaimana satu potong data &mdash; <span class="mono">uid</span>, <span class="mono">arah</span>, <span class="mono">waktu</span> &mdash; berjalan dari kartu RFID, melewati task &amp; buffer firmware, sampai menjadi baris di database dan dashboard.</p>
    <p class="reveal d4" style="margin-top:30px;font-family:var(--mono);font-size:23px;color:var(--muted)">SunSmile &mdash; Sistem Absensi RFID Klinik Gigi &bull; Referensi: White (2024) Ch.6</p>
  </div>
  <div class="reveal d3" style="display:flex;flex-direction:column;gap:16px">
    <div class="card mint"><h4>Tiga lensa White Ch.6</h4><h3>Tasks &bull; States &bull; Buffers</h3></div>
    <div class="card sky"><h4>Studi kasus nyata</h4><p>Firmware <span class="mono">app_fsm.h</span> + backend <span class="mono">attendance.ts</span>, bukan contoh teoretis.</p></div>
    <div class="card amber"><h4>Tim</h4><p>M. Christian &bull; S. A. Pranoto &bull; K. J. Berutu &bull; F. Djajalesmana</p></div>
  </div>
</div>
</div></section>
""")

# --- 2 CONTEXT ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("T6 &mdash; SYSTEM'S DATA FLOW", "KONTEKS")}
<div class="kicker reveal d1">Dari "modul" ke "aliran data"</div>
<h2 class="reveal d2">Midterm = modul, T6 = <i>aliran data</i>.</h2>
<div class="grid3" style="margin-top:30px">
  <div class="card reveal d2"><h4>T4 &mdash; Sudah dikerjakan</h4><h3>Modul software S1&ndash;S8</h3><p>Decomposition: 8 namespace firmware + 8 modul backend. Sudah punya <em>peta komponen</em>.</p></div>
  <div class="card sky reveal d3"><h4>T6 &mdash; Fokus sekarang</h4><h3>Flow antar modul</h3><p>Bagaimana data bergerak: task mana yang bangun data, buffer apa yang menampung, state mana yang memproses.</p></div>
  <div class="card amber reveal d4"><h4>Output T6</h4><h3>Alur program</h3><p>Menuangkan alur lewat <strong>tasks</strong>, <strong>states</strong>, atau <strong>shared data buffers</strong> &mdash; sesuai tiga opsi RPKPS.</p></div>
</div>
<p class="lead reveal d4" style="margin-top:32px;font-size:26px">RPKPS T6: <em>"Mahasiswa menuangkan alur program dari sistem embedded berdasarkan beberapa opsi: <strong>tasks</strong>, <strong>states</strong>, maupun <strong>shared data buffers</strong>."</em> &mdash; jadi T6 melengkapi gambar statis midterm dengan dimensi waktu &amp; pergerakan data.</p>
</div></section>
""")

# --- 3 WHITE Ch.6 framing ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("T6 &mdash; SYSTEM'S DATA FLOW", "KERANGKA KONSEP &bull; WHITE CH.6")}
<div class="kicker amber reveal d1">White, Making Embedded Systems (2024) &mdash; Ch.6 "Managing the Flow of Activity"</div>
<h2 class="reveal d2">Tiga cara melihat <i>aliran</i>.</h2>
<div class="grid3" style="margin-top:28px">
  <div class="card reveal d2"><h4>1 &mdash; TASKS</h4><h3>Main loop &amp; tugas</h3><p>Program utama sebagai sekumpulan tugas: polling, timer, scheduling. Menjawab: <em>"siapa mengerjakan apa, kapan, dan apakah ia memblokir?"</em></p><div style="margin-top:12px"><span class="badge b-sky">Main Loops</span> <span class="badge b-sky">Priority Inversion</span></div></div>
  <div class="card reveal d3"><h4>2 &mdash; STATES</h4><h3>State machine</h3><p>Perilaku sebagai transisi antar-state yang dipicu event. Menjawab: <em>"di keadaan mana sistem berada, dan apa yang mengubahnya?"</em></p><div style="margin-top:12px"><span class="badge b-ok">State-centric</span> <span class="badge b-ok">Event-centric</span></div></div>
  <div class="card coral reveal d4"><h4>3 &mdash; BUFFERS</h4><h3>Shared data buffers</h3><p>Data berpindah antar task lewat buffer bersama. Menjawab: <em>"bentuk data apa yang dibawa, seberapa besar, siapa pemiliknya?"</em></p><div style="margin-top:12px"><span class="badge b-coral">Race conditions</span> <span class="badge b-coral">Critical section</span></div></div>
</div>
<p class="lead reveal d4" style="margin-top:30px;font-size:26px">Ketiganya bukan pilihan eksklusif &mdash; SunSmile memakai <strong>ketiganya sekaligus</strong>: task di super-loop, FSM sebagai orkestrator, dan buffer sebagai pembawa data antar-modul.</p>
</div></section>
""")

# --- A1a komponen firmware (S1-S4) ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("INVENTARIS KOMPONEN", "FIRMWARE &bull; S1&ndash;S4")}
<div class="kicker reveal d1">Firmware (1/2): lapisan perangkat</div>
<h2 class="reveal d2" style="font-size:52px">Modul sensor &amp; aktuator (S1&ndash;S4).</h2>
<table class="t reveal d2" style="font-size:20px">
<tr><th>Modul</th><th>File</th><th>Peran dalam aliran data</th><th>Bentuk data</th></tr>
<tr><td>S1 hal_pins</td><td class="mono">hal_pins.h</td><td>HAL pin GPIO, pull-up, konstanta waktu</td><td>pin &bull; 200ms &bull; 50ms</td></tr>
<tr><td>S2 drv_rfid</td><td class="mono">drv_rfid.h</td><td>Baca UID MFRC522 via SPI</td><td>byte[4] &rarr; String HEX</td></tr>
<tr><td>S3 drv_display</td><td class="mono">drv_display.h</td><td>OLED SSD1306 128&times;64, kode E1&ndash;E5</td><td>frame render</td></tr>
<tr><td>S4 drv_switch_buzz</td><td class="mono">drv_switch_buzz.h</td><td>Saklar debounce, buzzer, LED</td><td>bool readMode</td></tr>
</table>
<p class="lead reveal d3" style="font-size:23px;margin-top:16px">S1&ndash;S4 adalah <em>sumber</em> dan <em>tujuan</em> data: RFID menghasilkan UID, saklar menghasilkan mode, OLED &amp; buzzer jadi konsumen data. Di sinilah aliran bermula.</p>
</div></section>
""")

# --- A1b komponen firmware (S5-S8) ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("INVENTARIS KOMPONEN", "FIRMWARE &bull; S5&ndash;S8")}
<div class="kicker sky reveal d1">Firmware (2/2): jaringan &amp; orkestrator</div>
<h2 class="reveal d2" style="font-size:52px">Modul jaringan &amp; logika (S5&ndash;S8).</h2>
<table class="t reveal d2" style="font-size:20px">
<tr><th>Modul</th><th>File</th><th>Peran dalam aliran data</th><th>Bentuk data</th></tr>
<tr><td>S5 net_wifi</td><td class="mono">net_wifi.h</td><td>WiFi STA + auto-reconnect (5s)</td><td>status koneksi</td></tr>
<tr><td>S6 net_time</td><td class="mono">net_time.h</td><td>NTP WIB UTC+7, cek non-blocking</td><td>timestamp ISO</td></tr>
<tr><td>S7 net_api</td><td class="mono">net_api.h</td><td>HTTP GET /employee/{{uid}}, POST /scan</td><td>struct + JSON</td></tr>
<tr><td>S8 app_fsm</td><td class="mono">app_fsm.h</td><td>FSM 8-state non-blocking (orkestrator)</td><td>state + lastUid</td></tr>
</table>
<p class="lead reveal d3" style="font-size:23px;margin-top:16px">S5&ndash;S7 membawa data <em>keluar</em> perangkat menuju server; S8 mengoordinasikan semuanya dalam satu super-loop. Inilah "modul" dari midterm &mdash; T6 memetakan <em>aliran</em> di antaranya.</p>
</div></section>
""")

# --- A2 komponen backend ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("INVENTARIS KOMPONEN", "BACKEND &bull; API + SERVICE")}
<div class="kicker sky reveal d1">Peta komponen: 6 route + 1 service</div>
<h2 class="reveal d2" style="font-size:52px">Backend: gerbang &amp; penilai.</h2>
<table class="t reveal d2" style="font-size:20px">
<tr><th>Endpoint / Modul</th><th>File</th><th>Peran dalam aliran data</th></tr>
<tr><td>POST /scan</td><td class="mono">routes/scan.ts</td><td>Terima <span class="mono">{{uid, arah, waktu, device_id}}</span> dari alat</td></tr>
<tr><td>services/attendance.ts</td><td class="mono">prosesScan()</td><td>Validasi UID, hitung telat, UPDATE + INSERT</td></tr>
<tr><td>/employee</td><td class="mono">routes/employee.ts</td><td>Lookup nama by UID &amp; daftar karyawan baru</td></tr>
<tr><td>/dashboard</td><td class="mono">routes/dashboard.ts</td><td>Agregasi kehadiran untuk tampilan klinik</td></tr>
<tr><td>/schedule</td><td class="mono">routes/schedule.ts</td><td>Jadwal &amp; toleransi jam masuk</td></tr>
<tr><td>/request</td><td class="mono">routes/request.ts</td><td>Permohonan izin pekerja paruh-waktu</td></tr>
<tr><td>/auth</td><td class="mono">routes/auth.ts</td><td>Autentikasi pemilik &amp; staf</td></tr>
</table>
<p class="lead reveal d3" style="font-size:22px;margin-top:14px">Alat hanya memanggil <span class="mono">/scan</span> dan <span class="mono">/employee</span>; sisanya melayani dashboard klinik. Di sinilah keputusan "hadir/telat" diambil &mdash; firmware cukup mengirim fakta mentah.</p>
</div></section>
""")

# --- 4 TASK MODEL (diagram) ---
S(f"""
<section class="slide diagram"><div class="bg"></div><div class="s-inner">
{topbar("LENSA 1 &mdash; TASKS", "TASK MODEL FIRMWARE")}
<div class="kicker reveal d1">White Ch.6 &mdash; Main Loops &bull; Polling and Waiting</div>
<h2 class="reveal d2">8 task: <i>blocking</i> atau tidak.</h2>
<div class="diagram-frame reveal d3">{DIAG['task']}</div>
<p class="lead reveal d4">Super-loop memanggil 4 task tiap iterasi. Satu task blocking menahan semua yang lain &mdash; inilah masalah <strong>P1</strong> di <span class="mono">app_fsm.h</span>.</p>
</div></section>
""")

# --- 5 TASK properties + hazard ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("LENSA 1 &mdash; TASKS", "SIFAT TASK &amp; BAHAYA")}
<div class="kicker reveal d1">White Ch.6 &mdash; Avoiding Race Conditions &bull; Priority Inversion</div>
<h2 class="reveal d2" style="font-size:56px">Non-blocking, kecuali <i>dua task</i>.</h2>
<table class="t reveal d2">
<tr><th>Task</th><th>Kapan jalan</th><th>Sifat</th><th>Risiko / catatan</th></tr>
<tr><td>net_wifi::loop()</td><td>tiap iterasi</td><td><span class="badge b-ok">Non-block</span></td><td>Reconnect di background, tidak menahan loop</td></tr>
<tr><td>net_time::cekSinkron()</td><td>tiap iterasi</td><td><span class="badge b-ok">Non-block</span></td><td>Cek flag sinkron, tidak query NTP tiap kali</td></tr>
<tr><td>drv_switch_buzz::loop()</td><td>tiap iterasi</td><td><span class="badge b-ok">Non-block</span></td><td>Debounce 50ms berbasis millis()</td></tr>
<tr><td>app_fsm::loop()</td><td>tiap iterasi</td><td><span class="badge b-ok">Non-block</span></td><td>Dispatch state; transisi pakai millis(), bukan delay()</td></tr>
<tr><td>drv_rfid::poll()</td><td>rate-limit 200ms</td><td><span class="badge b-ok">Non-block</span></td><td>SPI cek kartu; batasi 5 Hz agar bus tidak spam</td></tr>
<tr><td>HTTPClient POST/GET</td><td>di state UPLOAD/WRITE</td><td><span class="badge b-coral">Blocking</span></td><td>Timeout 2s; menahan seluruh loop selama request</td></tr>
<tr><td>net_wifi::connect()</td><td>hanya di setup()</td><td><span class="badge b-amber">Blocking&nbsp;&le;10s</span></td><td>Diterima karena one-shot saat boot</td></tr>
</table>
<p class="lead reveal d3" style="font-size:23px;margin-top:16px"><strong>Utang teknis (P1):</strong> HTTP blocking di dalam FSM berarti selama upload, poll kartu &amp; debounce saklar berhenti &rarr; scan beruntun bisa terlewat. Mitigasi berikutnya: pindah HTTP ke core kedua (ESP32 dual-core) atau state machine yang mengembalikan kontrol antar-langkah.</p>
</div></section>
""")

# --- 6 STATE MACHINE (diagram) ---
S(f"""
<section class="slide diagram"><div class="bg"></div><div class="s-inner">
{topbar("LENSA 2 &mdash; STATES", "FINITE STATE MACHINE")}
<div class="kicker reveal d1">White Ch.6 &mdash; State Machines (state-centric)</div>
<h2 class="reveal d2">Satu <i>FSM</i>, semua perilaku.</h2>
<div class="diagram-frame reveal d3">{DIAG['fsm']}</div>
<p class="lead reveal d4">8 state, transisi dipicu event sensor (poll) dan event waktu (millis). State <strong>WRITE_*</strong> bisa <em>di-abort</em> kapan pun saklar kembali ke READ.</p>
</div></section>
""")

# --- 7 FSM detail table ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("LENSA 2 &mdash; STATES", "STATE, EVENT, AKSI")}
<div class="kicker reveal d1">Setiap state = satu tanggung jawab yang dapat diaudit</div>
<h2 class="reveal d2" style="font-size:56px">Semua transisi di <i>satu tempat</i>.</h2>
<table class="t reveal d2">
<tr><th>State</th><th>Event masuk</th><th>Aksi (yang mengubah data)</th><th>Event keluar</th></tr>
<tr><td>IDLE</td><td>poll kartu / saklar=WRITE</td><td>render layar idle; reset LED</td><td>&rarr; SCAN / WRITE_HANDSHAKE</td></tr>
<tr><td>SCAN</td><td>UID terbaca</td><td>isi <span class="mono">lastUid</span>, <span class="mono">lastUidBig</span>; cek WiFi+NTP</td><td>&rarr; UPLOAD / ERROR (E1/E4/E5)</td></tr>
<tr><td>UPLOAD</td><td>data lengkap</td><td>bangun ISO waktu; <span class="mono">postScan()</span></td><td>&rarr; HASIL / ERROR (E2/E3)</td></tr>
<tr><td>HASIL</td><td>response 200</td><td>render nama+jam; beep 1x; LED hijau</td><td>&rarr; IDLE (3 dtk)</td></tr>
<tr><td>WRITE_HANDSHAKE</td><td>saklar=WRITE</td><td>handshake tiap 100ms, timeout 10s</td><td>&rarr; WRITE_TULIS / IDLE(abort) / ERROR</td></tr>
<tr><td>WRITE_TULIS</td><td>handshake OK</td><td>baca UID; <span class="mono">postEmployee()</span></td><td>&rarr; WRITE_HASIL / IDLE(abort) / ERROR</td></tr>
<tr><td>WRITE_HASIL</td><td>registrasi sukses</td><td>render konfirmasi; beep 1x</td><td>&rarr; IDLE (2 dtk)</td></tr>
<tr><td>ERROR_STATE</td><td>semua kegagalan</td><td>render E1&ndash;E5; beep 2x; LED merah</td><td>&rarr; IDLE (3 dtk)</td></tr>
</table>
</div></section>
""")

# --- 8 BUFFER MAP (diagram) ---
S(f"""
<section class="slide diagram"><div class="bg"></div><div class="s-inner">
{topbar("LENSA 3 &mdash; BUFFERS", "PETA BUFFER DATA")}
<div class="kicker coral reveal d1">White Ch.6 &mdash; Shared data buffers: dari input ke output</div>
<h2 class="reveal d2">Satu UID, <i>lima wujud</i>.</h2>
<div class="diagram-frame reveal d3">{DIAG['buffer']}</div>
<p class="lead reveal d4">Data tidak "dikirim" utuh; ia <strong>berubah bentuk</strong> tiap batas modul: byte mentah &rarr; String HEX &rarr; uint64 &rarr; JSON &rarr; frame TCP &rarr; kolom database.</p>
</div></section>
""")

# --- 9 buffer table ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("LENSA 3 &mdash; BUFFERS", "TABEL BUFFER: TIPE, UKURAN, LIFETIME")}
<div class="kicker coral reveal d1">Setiap buffer punya pemilik &amp; masa hidup yang jelas</div>
<h2 class="reveal d2" style="font-size:54px">Tiap buffer: ukuran &amp; pemilik.</h2>
<table class="t reveal d2">
<tr><th>Buffer</th><th>Tipe</th><th>Ukuran</th><th>Lifetime</th><th>Pemilik</th></tr>
<tr><td>rfid.uid.uidByte[]</td><td>byte[4]</td><td>4 B</td><td>satu sesi baca</td><td>drv_rfid</td></tr>
<tr><td>lastUid</td><td>String (HEX)</td><td>~8&ndash;24 B</td><td>state SCAN&rarr;HASIL</td><td>app_fsm (static)</td></tr>
<tr><td>lastUidBig</td><td>unsigned long long</td><td>8 B</td><td>state SCAN&rarr;UPLOAD</td><td>app_fsm (static)</td></tr>
<tr><td>payload JSON</td><td>String</td><td>~95 B</td><td>satu call postScan()</td><td>net_api (lokal)</td></tr>
<tr><td>HTTP response body</td><td>String</td><td>&le;512 B</td><td>satu call</td><td>net_api (lokal)</td></tr>
<tr><td>ScanResult struct</td><td>struct</td><td>~120 B</td><td>UPLOAD&rarr;HASIL</td><td>app_fsm (lokal)</td></tr>
<tr><td>employee row</td><td>bigint PK</td><td>8 B + kolom</td><td>permanen</td><td>PostgreSQL</td></tr>
<tr><td>schedule row</td><td>row</td><td>~64 B</td><td>per hari</td><td>PostgreSQL</td></tr>
<tr><td>scan_log row</td><td>row (immutable)</td><td>~64 B</td><td>permanen (audit)</td><td>PostgreSQL</td></tr>
</table>
<p class="lead reveal d3" style="font-size:23px;margin-top:14px"><strong>Keputusan sadar:</strong> UID disimpan sebagai <span class="mono">uint64</span> (8 B), bukan String, untuk menghemat SRAM saat JSON serialisasi &mdash; String memperbanyak alokasi heap di ESP32 (520 KB).</p>
</div></section>
""")

# --- C data dictionary ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("DATA DICTIONARY", "VARIABEL &amp; DATA ITEM")}
<div class="kicker amber reveal d1">Setiap variabel punya tipe, arti, dan masa hidup</div>
<h2 class="reveal d2" style="font-size:52px">Kamus data firmware.</h2>
<table class="t reveal d2" style="font-size:19px">
<tr><th>Variabel</th><th>Tipe</th><th>Arti dalam aliran</th><th>Lifetime</th></tr>
<tr><td>state</td><td class="mono">State (enum)</td><td>Posisi FSM saat ini (IDLE&hellip;ERROR)</td><td>selama firmware hidup</td></tr>
<tr><td>stateStart</td><td class="mono">uint32_t</td><td>millis() saat state terakhir berubah</td><td>selama firmware hidup</td></tr>
<tr><td>lastUid</td><td class="mono">String (HEX)</td><td>UID terakhir, untuk OLED &amp; log</td><td>SCAN &rarr; HASIL</td></tr>
<tr><td>lastUidBig</td><td class="mono">unsigned long long</td><td>UID numerik untuk JSON server</td><td>SCAN &rarr; UPLOAD</td></tr>
<tr><td>lastNama</td><td class="mono">String</td><td>Nama hasil lookup server</td><td>UPLOAD &rarr; HASIL</td></tr>
<tr><td>readMode</td><td class="mono">bool</td><td>true = READ (absen), false = WRITE (registrasi)</td><td>dibaca tiap state</td></tr>
<tr><td>uidByte[]</td><td class="mono">byte[4]</td><td>UID mentah dari MFRC522</td><td>satu sesi baca</td></tr>
<tr><td>payload JSON</td><td class="mono">String</td><td>Body POST /scan yang dikirim ke server</td><td>satu call postScan()</td></tr>
<tr><td>ScanResult</td><td class="mono">struct</td><td>Respons server: nama, status, pesan</td><td>UPLOAD &rarr; HASIL</td></tr>
</table>
<p class="lead reveal d3" style="font-size:22px;margin-top:14px"><strong>Aturan:</strong> hanya <span class="mono">state</span> &amp; <span class="mono">stateStart</span> yang hidup sepanjang firmware; sisanya mati bersama transisinya. Semakin pendek masa hidup, semakin kecil jendela race condition.</p>
</div></section>
""")

# --- 10a SEQUENCE: UPLINK (diagram) ---
S(f"""
<section class="slide diagram"><div class="bg"></div><div class="s-inner">
{topbar("DATA FLOW END-TO-END &bull; 1/2", "URUTAN PESAN &mdash; UPLINK")}
<div class="kicker reveal d1">Satu tap kartu &rarr; satu request tervalidasi</div>
<h2 class="reveal d2">Aliran naik: kartu &rarr; ESP32 &rarr; server.</h2>
<div class="diagram-frame reveal d3">{DIAG['seq1']}</div>
</div></section>
""")

# --- 10b SEQUENCE: SERVER STORE (diagram) ---
S(f"""
<section class="slide diagram"><div class="bg"></div><div class="s-inner">
{topbar("DATA FLOW END-TO-END &bull; 2/2", "URUTAN PESAN &mdash; SERVER &amp; DB")}
<div class="kicker sky reveal d1">Server memutuskan, database menyimpan, dashboard menampilkan</div>
<h2 class="reveal d2">Aliran di server: <i>simpan &amp; tampil</i>.</h2>
<div class="diagram-frame reveal d3">{DIAG['seq2']}</div>
</div></section>
""")

# --- 11a backend flow: validasi (diagram) ---
S(f"""
<section class="slide diagram"><div class="bg"></div><div class="s-inner">
{topbar("DATA FLOW DI SERVER &bull; 1/2", "VALIDASI &amp; IDENTIFIKASI")}
<div class="kicker sky reveal d1">attendance.ts &mdash; siapa yang divalidasi lebih dulu</div>
<h2 class="reveal d2">Validasi &amp; identifikasi di <i>server</i>.</h2>
<div class="diagram-frame reveal d3">{DIAG['backend1']}</div>
<p class="lead reveal d4"><strong>Mengapa server?</strong> Jam masuk/toleransi bisa berubah tanpa re-flash; semua alat memakai timestamp NTP yang sama (tanpa drift).</p>
</div></section>
""")

# --- 11b backend flow: hitung & catat (diagram) ---
S(f"""
<section class="slide diagram"><div class="bg"></div><div class="s-inner">
{topbar("DATA FLOW DI SERVER &bull; 2/2", "HITUNG, CATAT, BALAS")}
<div class="kicker sky reveal d1">prosesScan() memutuskan, bukan alat</div>
<h2 class="reveal d2">Hitung telat, catat, balas.</h2>
<div class="diagram-frame reveal d3">{DIAG['backend2']}</div>
<p class="lead reveal d4">Keputusan "hadir/telat" dibuat di sini &mdash; firmware cukup mengirim fakta mentah, sehingga agregasi bulanan tidak membebani 520 KB SRAM alat.</p>
</div></section>
""")

# --- 12 failure data paths ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("DATA FLOW &mdash; JALUR GAGAL", "INTEGRITAS DATA SAAT ERROR")}
<div class="kicker coral reveal d1">Bagaimana data dilindungi ketika rantai putus</div>
<h2 class="reveal d2" style="font-size:54px">Jalur data saat <i>gagal</i>.</h2>
<table class="t reveal d2">
<tr><th>Kode</th><th>Kondisi</th><th>Data yang sudah terbentuk</th><th>Yang terjadi</th></tr>
<tr><td>E1</td><td>WiFi mati</td><td>UID terbaca; payload BELUM dibuat</td><td>Tak ada write ke DB; OLED E1; scan berikutnya diproses normal</td></tr>
<tr><td>E2</td><td>Server gagal/timeout</td><td>payload terkirim, tak ada response</td><td>Tak ada UPDATE; alat anggap gagal; scan berikutnya boleh</td></tr>
<tr><td>E3</td><td>UID tidak terdaftar</td><td>uang pengiriman sukses, server menolak</td><td>404 sebelum UPDATE; tak ada baris schedule diubah</td></tr>
<tr><td>E4</td><td>NTP belum sinkron</td><td>UID terbaca; waktu belum valid</td><td>Upload dibatalkan sebelum payload &mdash; cegah timestamp salah</td></tr>
<tr><td>E5</td><td>UID &gt;4 byte / kartu gagal</td><td>UID ada tapi tak didukung backend</td><td>Ditolak dini agar tak terjadi truncation diam-diam</td></tr>
</table>
<p class="lead reveal d3" style="font-size:23px;margin-top:16px"><strong>Prinsip:</strong> tidak ada data setengah-jadi yang ditulis. Validasi (WiFi, NTP, ukuran UID) terjadi <em>sebelum</em> payload dibangun, sehingga kegagalan tidak pernah meninggalkan baris <span class="mono">schedule</span> yang korup. <span class="mono">scan_log</span> hanya diisi setelah UPDATE sukses.</p>
</div></section>
""")

# --- 13 shared state / race ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("SHARED STATE &amp; CRITICAL SECTION", "RACE CONDITION")}
<div class="kicker amber reveal d1">White Ch.6 &mdash; Avoiding Race Conditions</div>
<h2 class="reveal d2" style="font-size:54px">Shared state: <i>kecil, dijaga</i>.</h2>
<div class="grid2" style="margin-top:24px">
  <div class="card amber reveal d2"><h4>Variabel bersama (file-scope)</h4>
  <p class="mono" style="font-size:20px;line-height:1.7">lastUid, lastUidBig, lastNama &mdash; hasil baca, dipakai antar state<br>state, stateStart &mdash; posisi &amp; timer FSM<br>layarDirty, lastReadMode &mdash; sinkronisasi OLED<br>readMode (saklar) &mdash; dibaca tiap state</p></div>
  <div class="card mint reveal d3"><h4>Mengapa aman (untuk sekarang)</h4>
  <p>Super-loop single-threaded: satu task jalan pada satu waktu, tak ada preemption. Karena itu tak ada <span class="mono">volatile</span>/mutex yang dibutuhkan &mdash; <strong>selama</strong> semua akses terjadi di dalam <span class="mono">loop()</span>.</p></div>
</div>
<div class="card coral reveal d4" style="margin-top:22px"><h4>Titik rawan bila naik ke RTOS/dual-core</h4>
<p>Jika HTTP dipindah ke core kedua (usulan P1), <span class="mono">lastUid</span>/<span class="mono">lastUidBig</span> menjadi diakses dua task bersamaan &rarr; butuh <strong>critical section</strong> atau salinan pesan (message queue), bukan variabel bersama. Ini pemicu <em>priority inversion</em> klasik di White Ch.6.</p></div>
</div></section>
""")

# --- 14 timing ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("DIMENSI WAKTU", "TIMING &amp; PERIODE")}
<div class="kicker reveal d1">Mengapa non-blocking penting: angka-angkanya</div>
<h2 class="reveal d2" style="font-size:54px">Konstanta waktu &amp; <i>alasannya</i>.</h2>
<table class="t reveal d2">
<tr><th>Parameter</th><th>Nilai</th><th>Muncul di</th><th>Alasan</th></tr>
<tr><td>RFID poll interval</td><td>200 ms (5 Hz)</td><td>drv_rfid::poll()</td><td>Cukup responsif, tak spam bus SPI</td></tr>
<tr><td>Debounce saklar</td><td>50 ms</td><td>drv_switch_buzz</td><td>Menghilangkan bounce mekanis SPDT</td></tr>
<tr><td>HTTP timeout</td><td>2 s (POST/GET), 1.5 s (handshake)</td><td>net_api</td><td>Batas toleransi sebelum dianggap gagal</td></tr>
<tr><td>State HASIL</td><td>3 s</td><td>app_fsm HASIL</td><td>Beri waktu pengguna membaca nama+jam</td></tr>
<tr><td>State ERROR</td><td>3 s</td><td>app_fsm ERROR_STATE</td><td>Tampilkan kode error E1&ndash;E5 lalu pulih</td></tr>
<tr><td>Handshake retry</td><td>100 ms, timeout 10 s</td><td>WRITE_HANDSHAKE</td><td>Cek server siap, tetap bisa di-abort</td></tr>
<tr><td>WiFi connect</td><td>&le;10 s (setup saja)</td><td>net_wifi::connect</td><td>One-shot saat boot, bukan di loop</td></tr>
</table>
<p class="lead reveal d3" style="font-size:23px;margin-top:16px">Waktu "dari tempel kartu &rarr; OLED tampil hasil" ditargetkan <strong>&lt; 2 detik</strong>, didominasi round-trip HTTP &mdash; karena itu poll 200ms dan timeout 2s dipilih agar konsisten dengan target ini.</p>
</div></section>
""")

# --- 15 verification ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("VERIFIKASI DATA FLOW", "CARA MEMBUKTIKAN ALUR")}
<div class="kicker mint reveal d1">Dari atomik ke integrasi &mdash; alur diuji, bukan diasumsikan</div>
<h2 class="reveal d2" style="font-size:54px">Uji <i>aliran data</i>.</h2>
<div class="grid3" style="margin-top:24px">
  <div class="card mint reveal d2"><h4>Level perangkat</h4><h3>Serial log ber-prefix</h3><p class="mono" style="font-size:19px;line-height:1.6">[RFID] UID: A1B2C3D4 (…)<br>[NET] POST /scan uid=…<br>[NET] OK: nama status=hadir</p><p style="font-size:20px">Rantai prefix membuktikan data berjalan modul demi modul.</p></div>
  <div class="card sky reveal d3"><h4>Level server</h4><h3>curl + query</h3><p class="mono" style="font-size:18px;line-height:1.6">curl -X POST /scan -d '{...}'<br>&darr;<br>SELECT * FROM scan_log<br>ORDER BY scan_time DESC</p><p style="font-size:20px">Isolasi backend tanpa perangkat keras.</p></div>
  <div class="card amber reveal d4"><h4>Level sistem</h4><h3>Dashboard real-time</h3><p>Tap kartu &rarr; status baris berubah lewat Supabase Realtime. Bukti end-to-end utuh: sensor &rarr; layar.</p></div>
</div>
<p class="lead reveal d4" style="margin-top:26px;font-size:24px">Kode error <span class="mono">E1&ndash;E5</span> di OLED berperan sebagai "stack trace fisik" saat alat terpasang di dinding tanpa PC &mdash; setiap putus rantai data punya tanda yang bisa dilihat pengguna.</p>
</div></section>
""")

# --- B status implementasi ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("STATUS IMPLEMENTASI", "JUJUR: TERUJI vs RENCANA")}
<div class="kicker mint reveal d1">Memisahkan yang terbukti dari yang masih desain</div>
<h2 class="reveal d2" style="font-size:52px">Status: <i>selesai</i> vs <i>belum</i>.</h2>
<div class="grid3" style="margin-top:24px">
  <div class="card mint reveal d2"><h4>Teruji di hardware</h4>
  <p style="font-size:20px;line-height:1.65"><span class="badge b-ok">S1</span> hal_pins &mdash; pin &amp; konstanta<br><span class="badge b-ok">S2</span> drv_rfid &mdash; baca UID<br><span class="badge b-ok">S3</span> drv_display &mdash; OLED<br><span class="badge b-ok">S4</span> drv_switch_buzz &mdash; debounce<br><span class="badge b-ok">S5</span> net_wifi &mdash; status STA<br><span class="badge b-ok">S8</span> app_fsm &mdash; transisi FSM</p></div>
  <div class="card amber reveal d3"><h4>Simulasi / mock</h4>
  <p style="font-size:21px;line-height:1.65">Jalur HTTP <span class="mono">GET/POST</span> diuji dengan server tiruan.<br>Handshake WRITE memakai antrean dummy.<br><br>Logika FSM &amp; buffer <strong>teruji</strong>, tetapi lawan bicara jaringan masih tiruan.</p></div>
  <div class="card coral reveal d4"><h4>Belum diimplementasi</h4>
  <p style="font-size:21px;line-height:1.65">Backend &amp; database belum dideploy ke alat.<br>NTP outbound belum aktif di perangkat.<br>Verifikasi end-to-end (alat &rarr; DB &rarr; dashboard) belum dijalankan.</p></div>
</div>
<p class="lead reveal d4" style="margin-top:24px;font-size:23px"><strong>Mengapa penting disebut?</strong> Rantai <span class="mono">kartu &rarr; ESP32 &rarr; OLED</span> sudah <em>terbukti</em>; rantai <span class="mono">ESP32 &rarr; server &rarr; database</span> masih <em>desain</em> sampai backend dideploy. Kejujuran ini membuat batas klaim jelas di depan penguji.</p>
</div></section>
""")

# --- D acceptance test ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("ACCEPTANCE TEST", "KRITERIA LULUS ALUR")}
<div class="kicker reveal d1">Uji alur, bukan asumsi &mdash; harapan vs kode error</div>
<h2 class="reveal d2" style="font-size:52px">Skenario &rarr; <i>hasil terukur</i>.</h2>
<table class="t reveal d2">
<tr><th>Skenario</th><th>Ekspektasi</th><th>Kode</th></tr>
<tr><td>Happy path (kartu dikenal)</td><td>Nama + jam di OLED; 1 baris baru di <span class="mono">scan_log</span></td><td><span class="badge b-ok">sukses</span></td></tr>
<tr><td>UID tidak terdaftar</td><td>OLED "tidak terdaftar"; tidak ada UPDATE</td><td><span class="badge b-coral">E3</span></td></tr>
<tr><td>WiFi mati</td><td>OLED E1; payload tidak dibangun</td><td><span class="badge b-coral">E1</span></td></tr>
<tr><td>NTP belum sinkron</td><td>Upload dibatalkan sebelum payload</td><td><span class="badge b-coral">E4</span></td></tr>
<tr><td>Server timeout</td><td>OLED E2; tidak ada UPDATE; coba lagi</td><td><span class="badge b-coral">E2</span></td></tr>
<tr><td>UID &gt; 4 byte / kartu gagal</td><td>Ditolak dini, tanpa truncation diam-diam</td><td><span class="badge b-coral">E5</span></td></tr>
<tr><td>Tap ganda cepat</td><td>Debounce + state HASIL menahan &rarr; 1 event</td><td><span class="badge b-ok">aman</span></td></tr>
<tr><td>Saklar flip saat WRITE</td><td>Handshake di-abort; kembali ke READ</td><td><span class="badge b-sky">abort</span></td></tr>
</table>
<p class="lead reveal d3" style="font-size:22px;margin-top:14px">Delapan skenario ini menjadi daftar centang saat integrasi nanti &mdash; termasuk jalur gagal, bukan hanya jalur bahagia.</p>
</div></section>
""")

# --- E next steps dependency ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("LANGKAH BERIKUTNYA", "PETA DEPENDENSI")}
<div class="kicker sky reveal d1">Urutan penting: deploy dulu, baru integrasi</div>
<h2 class="reveal d2" style="font-size:52px">Dari hardware ke <i>online penuh</i>.</h2>
<div class="flow reveal d2">
  <div class="step"><div class="s-ico">&#128295;</div><b>1 &bull; Deploy</b><span>backend + database + seed</span></div>
  <div class="step"><div class="s-ico">&#9200;</div><b>2 &bull; Waktu nyata</b><span>NTP outbound di alat</span></div>
  <div class="step"><div class="s-ico">&#128225;</div><b>3 &bull; Read exchange</b><span>GET nama + POST scan</span></div>
  <div class="step"><div class="s-ico">&#128260;</div><b>4 &bull; Write handshake</b><span>FSM non-blocking</span></div>
  <div class="step"><div class="s-ico">&#9989;</div><b>5 &bull; Verifikasi E2E</b><span>OLED + DB + dashboard</span></div>
</div>
<div class="grid2" style="margin-top:26px">
  <div class="card coral reveal d3"><h4>Satu penghambat</h4><p>Backend + database belum dideploy. Selama ini belum, seluruh langkah 3&ndash;5 tertahan.</p></div>
  <div class="card mint reveal d4"><h4>Prinsip urutan</h4><p>Deploy &rarr; waktu &rarr; read &rarr; write &rarr; verifikasi. Melompat urutan berarti menguji aliran di atas fondasi yang belum ada.</p></div>
</div>
</div></section>
""")

# --- 16 conclusion ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("KESIMPULAN", "T6 &mdash; SYSTEM'S DATA FLOW")}
<div class="kicker reveal d1">Ringkasan alur &amp; pemetaan ke White Ch.6</div>
<h2 class="reveal d2" style="font-size:54px">Aliran jelas = <i>mudah di-debug</i>.</h2>
<div class="grid2" style="margin-top:26px">
  <div class="card reveal d2"><h4>Yang sudah beres</h4><h3>Task &bull; State &bull; Buffer terdefinisi</h3><p>Super-loop kooperatif; FSM 8-state non-blocking; buffer dengan tipe/ukuran/pemilik jelas; penilaian di server.</p></div>
  <div class="card coral reveal d3"><h4>Yang masih terbuka</h4><h3>HTTP blocking (P1)</h3><p>Upload menahan loop. Jalur naik: core kedua atau state machine asinkron + message queue &mdash; sekaligus menghilangkan risiko race pada shared state.</p></div>
</div>
<div class="grid3" style="margin-top:22px">
  <div class="card sky reveal d3"><h4>Peta ke White Ch.6</h4><p>Tasks &rarr; toggle 4; State machines &rarr; toggle 6&ndash;7; Buffers &amp; race &rarr; toggle 8&ndash;9, 13.</p></div>
  <div class="card mint reveal d4"><h4>Yang dipelajari</h4><p>Memisahkan komputasi ke server menyederhanakan firmware &amp; membuat data konsisten lintas alat.</p></div>
  <div class="card amber reveal d5"><h4>Langkah berikutnya</h4><p>T7 (power), T8 (UX). Alur data ini menjadi tulang punggung keduanya.</p></div>
</div>
</div></section>
""")

# --- 17 references ---
S(f"""
<section class="slide"><div class="bg"></div><div class="s-inner">
{topbar("PENUTUP", "REFERENSI &amp; TANYA JAWAB")}
<div style="display:grid;grid-template-columns:1fr 1fr;gap:44px;flex:1;align-items:center">
  <div>
    <div class="kicker reveal d1">Terima kasih</div>
    <h2 class="reveal d2" style="font-size:64px">Tanya &amp; diskusi.</h2>
    <p class="lead reveal d3" style="margin-top:20px;font-size:26px">SunSmile &mdash; Sistem Absensi RFID Klinik Gigi<br>Tugas Terstruktur 6 &mdash; System's Data Flow</p>
  </div>
  <div class="reveal d3">
    <div class="card"><h4>Referensi</h4>
    <p style="font-size:21px;line-height:1.7">1&nbsp;&nbsp;White, E. (2024). <em>Making Embedded Systems: Design Patterns for Great Software</em>, 2nd Ed. O'Reilly &mdash; <strong>Ch.6 "Managing the Flow of Activity"</strong>.<br>2&nbsp;&nbsp;RPKPS CE631L 2026/27 &mdash; Tugas Terstruktur 6 (Sub-CPMK 6).<br>3&nbsp;&nbsp;Kode proyek SunSmile: <span class="mono">app_fsm.h</span>, <span class="mono">net_api.h</span>, <span class="mono">attendance.ts</span>.</p></div>
  </div>
</div>
</div></section>
""")

BODY = "".join(SLIDES)

TAIL = r"""</main></div>
<div class="progress" id="progress"></div>
<div class="pagenum" id="pagenum">01 / 26</div>
<div class="hint">&larr; &rarr; navigasi &bull; E edit &bull; F fullscreen</div>
<div class="edit-hotzone"></div><button class="edit-toggle" id="editToggle" title="Edit mode (E)">&#x270F;&#xFE0F;</button>
<script>
/* === SECTION: CONTROLLER === */
class SlidePresentation{
  constructor(){this.slides=document.querySelectorAll('.slide');this.i=0;this.stage=document.getElementById('deckStage');this.scale();addEventListener('resize',()=>this.scale());this.keys();this.touch();this.wheel();this.show(0);}
  scale(){const k=Math.min(innerWidth/1920,innerHeight/1080);this.stage.style.transform='translate('+((innerWidth-1920*k)/2)+'px,'+((innerHeight-1080*k)/2)+'px) scale('+k+')';}
  show(n){this.i=Math.max(0,Math.min(n,this.slides.length-1));this.slides.forEach((s,j)=>{s.classList.toggle('active',j===this.i);s.classList.toggle('visible',j===this.i);});document.getElementById('pagenum').textContent=String(this.i+1).padStart(2,'0')+' / '+String(this.slides.length).padStart(2,'0');document.getElementById('progress').style.width=((this.i+1)/this.slides.length*100)+'%';}
  keys(){addEventListener('keydown',e=>{if(e.target.getAttribute&&e.target.getAttribute('contenteditable')==='true')return;if(e.key==='ArrowRight'||e.key===' '||e.key==='PageDown')this.show(this.i+1);if(e.key==='ArrowLeft'||e.key==='PageUp')this.show(this.i-1);if(e.key==='Home')this.show(0);if(e.key==='End')this.show(this.slides.length-1);if((e.key==='f'||e.key==='F')&&!e.target.getAttribute('contenteditable')){document.fullscreenElement?document.exitFullscreen():document.documentElement.requestFullscreen();}});}
  touch(){let x0=0;addEventListener('touchstart',e=>x0=e.touches[0].clientX,{passive:true});addEventListener('touchend',e=>{const dx=e.changedTouches[0].clientX-x0;if(dx<-60)this.show(this.i+1);if(dx>60)this.show(this.i-1);},{passive:true});}
  wheel(){let t=0;addEventListener('wheel',e=>{const n=Date.now();if(n-t<700)return;t=n;e.deltaY>0?this.show(this.i+1):this.show(this.i-1);},{passive:true});}
}
const deck=new SlidePresentation();
/* === SECTION: INLINE EDIT === */
const editor={isActive:false,toggleEditMode(){this.isActive=!this.isActive;document.body.classList.toggle('editing',this.isActive);document.getElementById('editToggle').classList.toggle('active',this.isActive);document.querySelectorAll('[data-edit]').forEach(el=>el.setAttribute('contenteditable',this.isActive?'true':'false'));}};
document.getElementById('editToggle').addEventListener('click',()=>editor.toggleEditMode());
const hz=document.querySelector('.edit-hotzone'),tg=document.getElementById('editToggle');let ht=null;
hz.addEventListener('mouseenter',()=>{clearTimeout(ht);tg.classList.add('show');});
hz.addEventListener('mouseleave',()=>{ht=setTimeout(()=>{if(!editor.isActive)tg.classList.remove('show');},400);});
tg.addEventListener('mouseenter',()=>clearTimeout(ht));
tg.addEventListener('mouseleave',()=>{ht=setTimeout(()=>{if(!editor.isActive)tg.classList.remove('show');},400);});
hz.addEventListener('click',()=>editor.toggleEditMode());
document.addEventListener('keydown',e=>{if((e.key==='e'||e.key==='E')&&!e.target.getAttribute('contenteditable'))editor.toggleEditMode();if(e.ctrlKey&&e.key==='s'){e.preventDefault();alert('Edits tersimpan pada sesi ini.');}});
</script>
</body>
</html>
"""

html = HEAD + BODY + TAIL
io.open(OUT, "w", encoding="utf-8").write(html)
print("WROTE", OUT)
print("bytes:", len(html.encode("utf-8")))
print("slide count:", html.count('<section class="slide'))
