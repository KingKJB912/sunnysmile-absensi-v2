# WORKFLOW-KICAD-SUNNSMILE — Schematic → PCB → Fab

> **Status: OPSIONAL / ARSIP.** Alat produksi memakai DevKit + modul (LCD 16×2,
> MFRC522) di dalam kotak, bukan PCB rakitan. Dokumen ini hanya dipakai jika nanti
> ingin membuat board produksi (dan BOM harus disesuaikan ke LCD/tombol D13 dulu).

Project: `D:\Sunnysmile_Embeded_Project\hardware\sunnysmile.kicad_pro`
Stack: KiCad 9.0.5 · MCP `kicad` (mixelpixx v2.8.3, mode core) · satu sheet datar A3
Keputusan desain: socket DevKit **38-pin (2x19)**, 5V→VIN DevKit + AMS1117 terpisah, murni H1–H10 tanpa proteksi tambahan.

---

## FASE 0 — Persiapan sesi

1. Tutup KiCad (edit schematic/lib lewat MCP tidak butuh GUI).
2. Paste blok dari `PROMPT-PRIMER.md`, atau panggil `/kicad-sch|/kicad-pcb|/kicad-review|/kicad-lib|/kicad-fab`.
3. Muat skill lokal: baca `konnect/SKILL.md` + skill cabang yang dipakai.
4. `list_toolboxes` → `open_toolbox` sesuai kebutuhan fase (tool baru aktif di respons berikutnya).

## FASE 1 — Project (`hardware/`)

| Langkah | MCP tool | Channel |
|---|---|---|
| Buat project | `create_project(path="D:\\Sunnysmile_Embeded_Project\\hardware", name="sunnysmile")` | core |
| Verifikasi | `get_project_info`, `get_backend_state` | core |

## FASE 2 — Custom library (scope `project`)

| Langkah | MCP tool | Toolbox |
|---|---|---|
| Cek symbol standar | `search_symbols("AMS1117")`, `search_symbols("PN2222A")` | `symbol_library` |
| Buat 3 symbol custom | `create_symbol` ×3 di `sunnysmile_lib.kicad_sym` | `symbol_library` |
| Verifikasi balik | `get_symbol_info`, `list_symbol_pins` | `symbol_library`, `symbol_pins` |
| Daftarkan lib | `register_symbol_library("sunnysmile_lib", path, scope="project")` | `symbol_library` |
| Validasi file | `validate_symbol_library` | `validation` |

Footprint semua standar → tidak perlu custom. Detail 3 symbol: lihat `BOM-SUNNSMILE.md §Custom`.

## FASE 3 — Schematic (KiCad TERTUTUP)

Urutan blok: Power → MCU → RFID → Display → UI. Pin bertetangga/dekat pakai kabel pendek;
sinyal bernama dan power pakai tool di bawah, bukan kabel panjang.

| Langkah | MCP tool | Toolbox |
|---|---|---|
| Place 3+ komponen | `batch_add_components` (schematic_batch) / `add_schematic_component` | core / `schematic_batch` |
| Power rail | `add_power_symbol` (`power:+5V`, `power:+3V3`, `power:GND`) | `schematic` |
| Sinyal bernama | `connect_to_net(reference, pin, net)` — stub + label | core |
| Passthrough konektor | `connect_passthrough(schematicPath, sourceRef, targetRef)` bila perlu | core |
| Label manual | `add_schematic_net_label` (koordinat = ujung pin persis) | core |
| Cek koneksi | `get_net_connections`, `list_schematic_nets` | `schematic` |
| Rapikan | `lint_schematic_cosmetic`, `autoplace_schematic_fields` | `schematic_layout` |
| Annotate | `annotate_schematic` (baca `unresolved`; `resolve_duplicates:true` bila perlu) | core |
| **ERC** | `run_erc` → 0 error sebelum lanjut | `schematic` |
| Simpan + bukti | `save_project` → `snapshot_project(step=1, label="schematic_ok")` | core |

### Net naming (wajib konsisten)

| Net | Fungsi | GPIO / pin |
|---|---|---|
| `+5V` | Rail input adaptor → VIN DevKit, buzzer, AMS1117 IN | — |
| `+3V3` | Rail AMS1117 → MFRC522, OLED (TERPISAH dari 3V3 DevKit) | — |
| `GND` | Ground bersama | — |
| `RFID_SS` / `RFID_SCK` / `RFID_MISO` / `RFID_MOSI` / `RFID_RST` | SPI | GPIO5/18/19/23/27 |
| `I2C_SDA` / `I2C_SCL` | OLED | GPIO21/22 |
| `MODE_SW` | Saklar SPDT → HIGH=READ | GPIO4 + R10k ke +3V3 |
| `BUZZ_CTRL` | GPIO → R1k → basis 2N2222 | GPIO15 |
| `LED_GREEN` / `LED_RED` | GPIO → R220 → LED | GPIO2 / GPIO14 |
| `EN` | Reset → SW + R10k ke +3V3 | pin EN DevKit |

### Blok per blok (ringkas)

- **Power:** J1 (barrel 5V) → U1 AMS1117-3.3; C470uF+C10uF di input, C100nF+C10uF di output; power flag di tiap rail.
- **MCU:** U2 = symbol 38-pin custom, footprint `PinSocket_2x19_P2.54mm_Vertical`; EN ← SW1 + R10k ke +3V3; SPI/I2C/GPIO ke net tabel; NC untuk pin tak dipakai.
- **RFID:** J2 = symbol 8-pin custom (3V3,RST,GND,IRQ,MISO,MOSI,SCK,SS) → net tabel; 100nF lokal opsional dari C5.
- **Display:** J3 = symbol 4-pin custom (GND,VCC,SCL,SDA) → VCC ke +3V3.
- **UI:** SW2 COM→GND, NO→MODE_SW(+R10k); BUZZ_CTRL→R1k→basis Q1, emitor GND, kolektor→BZ(−), BZ(+)→+5V; LED_GREEN→R220→anoda LED, katoda→GND (sama untuk merah).
- OLED `Adafruit_SSD1306(128,64,&Wire,-1)` = **tanpa pin RESET** → pin RST modul OLED (bila ada) dibiarkan NC.

## FASE 4 — Review schematic (read-only dulu)

`/kicad-review` atau manual: `find_shorted_nets` → `find_orphan_items` → `run_erc` → (`sch_analysis`: bila tersedia) → verdict `INCOMPLETE` bila coverage tidak penuh.
Lalu perbaiki via `/kicad-sch`, ulangi ERC sampai bersih.

## FASE 5 — Sync ke board (KiCad TERTUTUP)

| Langkah | MCP tool | Channel |
|---|---|---|
| Buat board | `create_board_from_schematic` | core |
| Update netlist | `sync_schematic_to_board` | core |

Setelah ini footprint + net terisi; JANGAN `place_component` acak — ikuti Fase 6.

## FASE 6 — PCB (KiCad TERBUKA + IPC)

Urutan: outline → placement → routing → pour → DRC (skill `kicad-pcb`).

| Langkah | MCP tool | Toolbox |
|---|---|---|
| Outline 100×80mm | `set_board_size` / `replace_board_outline` | core |
| Info board | `get_board_info`, `get_board_extents` | core / `board` |
| Netclass | `create_netclass` (sinyal 0.25mm, power 0.5–0.8mm) | `routing` |
| Placement | `place_component` / `batch_move_components`, cek `get_component_geometry` | core |
| Routing | `route_pad_to_pad`, `add_via`, `route_trace` | `routing` |
| Pour GND | `add_copper_pour` + `refill_zones` (tiap ada perubahan tembaga) | `routing` |
| **DRC** | `run_drc` → `get_drc_violations` → 0 error; baca `owner` tiap item | `drc` |
| Simpan + bukti | `save_project` → `snapshot_project(step=2, label="layout_ok")` | core |

Aturan placement: U2 tengah, J1 tepi board, J2/J3 tepi berlawanan (kabel RFID/OLED <20cm), decoupling dekat pin, courtyard tidak overlap.

## FASE 7 — Fab (`/kicad-fab`)

1. Kontrak order dicatat (fab, layer, copper, finish, qty, sumber+tanggal).
2. DRC bersih → `validate_for_manufacturing` (baca `verdict/issues/drc`).
3. Export ke direktori output KOSONG: `export_gerber`, `export_drill`, `export_bom`, `export_position_file`.
4. Inspeksi viewer + order preview → verdict `READY / NOT READY / INCOMPLETE` (`estimate_cost` hanya heuristik).

## Temuan design review (dicatat, ditindaklanjuti saat gambar)

1. **GPIO2 = LED hijau + LED onboard DevKit** — nyala dobel, fungsional, catat di laporan (firmware `hal_pins.h:31` memang pakai onboard).
2. **GPIO15 strapping** — R1k ke basis NPN menarik LOW saat boot (aman); buzzer bisa bunyi sesaat saat boot.
3. **GPIO5 strapping** — internal pull-up DevKit menjamin HIGH saat boot; tidak perlu pull-up eksternal.
4. **Dua rail 3V3** — output AMS1117 HANYA untuk J2/J3, dilarang disambung ke pin 3V3 DevKit.
5. **C4 10uF output AMS1117** — satu-satunya tambahan di luar H1–H10, wajib demi stabilitas regulator (datasheet).
6. **Urutan pin header 38-pin beda antar vendor** — symbol memakai nomor fisik 1–38 + tabel silkscreen; verifikasi visual sebelum PCB.
