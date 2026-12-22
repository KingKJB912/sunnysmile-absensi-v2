# PROMPT-PRIMER — SunSmile × KiCad MCP

> **Status: OPSIONAL / ARSIP.** Hanya untuk pekerjaan PCB, bukan bagian aplikasi
> Go/Firmware yang berjalan sekarang.

> Blok siap-paste di **awal setiap sesi opencode** yang menyentuh KiCad.
> Copy bagian "PASTE KE CHAT" di bawah, sesuaikan $TUGAS, kirim.

---

## PASTE KE CHAT

```
Project KiCad: D:\Sunnysmile_Embeded_Project\hardware\sunnysmile.kicad_pro
Dokumen: hardware/WORKFLOW-KICAD-SUNNSMILE.md, hardware/BOM-SUNNSMILE.md
Skill lokal: C:\Users\Pongo\.claude\skills\konnect + kicad-{schematic|library|pcb|review|manufacture}
Aturan: JANGAN tulis file .kicad_* manual — semua mutasi via MCP kicad.
Cek list_toolboxes dulu; open_toolbox bila tool butuh tidak tersedia.
$TUGAS: <isi tugas: desain schematic / layout PCB / review ERC DRC / export fab / library>
```

---

## 1. Aturan sesi (ringkas, wajib)

| # | Aturan |
|---|---|
| 1 | KiCad ditutup saat edit schematic/lib via MCP; KiCad terbuka + project/board terbuka + API aktif saat kerja PCB/routing/export assembly |
| 2 | Satu sheet datar A3, grid schematic 1.27mm, grid PCB placement 0.5mm |
| 3 | Power pakai symbol `power:*` (global), sinyal pakai `connect_to_net` + label, bukan kabel panjang |
| 4 | Net naming ikut tabel di `WORKFLOW-KICAD-SUNNSMILE.md` (RFID_SS, BUZZ_CTRL, MODE_SW, dst.) |
| 5 | Setiap batch edit → `annotate_schematic` → ERC → `save_project` → `snapshot_project` |
| 6 | Review hanya membaca; mutasi perbaikan hanya setelah lapor CRITICAL/WARNING/SUGGESTION |
| 7 | Rail 3V3 AMS1117 dan 3V3 DevKit tidak boleh disatukan |

## 2. Slash command opencode (`C:\Users\Pongo\.config\opencode\command\`)

| Command | Fungsi | Skill lokal yang dimuat |
|---|---|---|
| `/kicad-sch <tugas>` | Desain/ubah schematic SunSmile via MCP | `konnect` + `kicad-schematic` |
| `/kicad-pcb <tugas>` | Layout/routing/DRC (butuh KiCad terbuka) | `konnect` + `kicad-pcb` |
| `/kicad-review <target>` | ERC/DRC/audit, laporan CRITICAL→SUGGESTION | `konnect` + `kicad-review` |
| `/kicad-lib <tugas>` | Search/custom symbol/footprint, registrasi lib | `konnect` + `kicad-library` |
| `/kicad-fab <tugas>` | Gerber/drill/BOM/posisi + validasi paket | `konnect` + `kicad-manufacture` |
| `/ppt <tugas>` | Presentasi HTML (tidak terkait KiCad) | `frontend-slides` |

Contoh: `/kicad-sch tambahkan pull-up 10k di RFID_SS lalu ERC` · `/kicad-review full schematic` · `/kicad-fab export gerber jlcpcb`

## 3. Skill lokal (`C:\Users\Pongo\.claude\skills\`)

| Skill | Dipakai untuk | Poin kunci |
|---|---|---|
| `konnect` | SEMUA task KiCad (aturan operasi wajib) | 3 channel: mutasi via MCP, baca via export, inspeksi file read-only; larangan edit `.kicad_*` manual |
| `kicad-schematic` | Place, wiring, net label, batch, ERC | Search symbol dulu, pin type benar, `batch_*` untuk 3+ item, verifikasi annotate→ERC→render |
| `kicad-library` | Custom symbol/footprint, registrasi, LCSC | Search-first, pin numbering dari datasheet, scope `project`, properti wajib Reference/Value/Footprint/Datasheet |
| `kicad-pcb` | Outline, placement, routing, zone, DRC | Outline dulu, update-from-sch dry-run, pour terakhir, `refill_zones` tiap perubahan tembaga |
| `kicad-review` | ERC/DRC/audit, klasifikasi temuan | Quick (shorted→ERC→DRC), full (aggregate), pre-fab; verdict INCOMPLETE bila coverage tidak penuh |
| `kicad-manufacture` | Kontrak order, preflight, export, cost | Catat kontrak fab dulu, direktori output baru, terima hanya file fresh non-kosong, viewer sebelum upload |

## 4. MCP `kicad` — core (aktif tanpa open_toolbox)

Project: `create_project`, `open_project`, `save_project`, `save_as`, `get_project_info`, `is_dirty`, `discard_or_reload`, `snapshot_project`, `get_backend_state`, `check_kicad_ui` ·
Schematic: `add_schematic_component`, `list_schematic_components`, `annotate_schematic`, `connect_to_net`, `connect_passthrough`, `add_schematic_net_label`, `sync_schematic_to_board`, `create_board_from_schematic` ·
PCB: `place_component`, `move_component`, `batch_move_components`, `add_net`, `route_trace`, `add_board_outline`, `replace_board_outline`, `clear_board_outline`, `set_board_size`, `get_board_info`, `get_component_geometry`, `reload_board`, `open_board`, `close_project`, `save_board`, `search_tools`

## 5. MCP `kicad` — toolbox (wajib `open_toolbox` dulu)

| Toolbox | Tool relevan SunSmile |
|---|---|
| `schematic` | `run_erc`, `generate_netlist`, `get_schematic_pin_locations`, `add_power_symbol`, `batch_add_components`, `edit_schematic_component`, `get_net_connections`, `list_schematic_nets` |
| `schematic_batch` | `batch_add_components`, `batch_connect`, `batch_add_and_connect` (pakai ini untuk blok 3+ komponen) |
| `schematic_layout` | `lint_schematic_cosmetic`, `autoplace_schematic_fields` |
| `symbol_library` | `search_symbols`, `create_symbol`, `get_symbol_info`, `register_symbol_library`, `set_symbol_pin_type` |
| `footprint`, `library` | `search_footprints`, `get_footprint_info`, `register_footprint_library` |
| `component` | `find_component`, `get_component_list`, `rotate_component`, `align_components`, `replace_component` |
| `board` | `get_board_extents`, `add_mounting_hole`, `add_board_text` |
| `routing` | `route_pad_to_pad`, `add_via`, `add_copper_pour`, `refill_zones`, `create_netclass` |
| `drc` | `run_drc`, `get_drc_violations`, `set_design_rules` |
| `export` | `export_gerber`, `export_drill`, `export_bom`, `export_position_file`, `export_sch_pdf`, `export_sch_bom`, `export_3d` |
| `jlcpcb` | `search_jlcpcb_parts`, `get_jlcpcb_part`, `suggest_jlcpcb_alternatives` (butuh DB lokal) |
| `parts-registry` | `search_parts_registry`, `get_registry_part`, `download_registry_part` |
| `validation` | `validate_schematic`, `validate_symbol_library` |
| `autoroute`, `schematic_hierarchy`, `digikey`, `import`, `gui-driver`, `symbol_pins` | cadangan / tidak dipakai di SunSmile tahap ini |

## 6. Contoh prompt per fase

- Schematic: `/kicad-sch gambar blok power: barrel jack 5V → AMS1117-3.3, cap sesuai BOM, power flag, lalu ERC`
- Library: `/kicad-lib buatkan symbol SUNNSMILE:ESP32_DevKit_38 sesuai tabel pin di BOM, footprint PinSocket_2x19, registrasi scope project`
- PCB: `/kicad-pcb sync sch ke board, outline 100x80mm, letakkan U2 tengah, konektor di tepi, route SPI dulu`
- Review: `/kicad-review full review schematic + DRC board, format CRITICAL/WARNING/SUGGESTION`
- Fab: `/kicad-fab kontrak JLCPCB 2-layer, preflight, export paket ke hardware/fab/v1`
