// ============================================================================
// SunSmile - Sistem Absensi Klinik Dokter Gigi
// CE631L Embedded System Design Lab
//
// ESP32-WROOM-32 + MFRC522 (RFID) + SSD1306 (OLED)
// Saklar SPDT: HIGH=READ (absen), LOW=WRITE (registrasi)
//
// Tim: Matthew Christian, Saviero Alim Pranoto,
//      Kevin Jeremy Berutu, Frederick Djajalesmana
// ============================================================================

#include "hal_pins.h"
#include "drv_switch_buzz.h"
#include "drv_display.h"
#include "drv_rfid.h"
#include "net_wifi.h"
#include "net_time.h"
#include "app_fsm.h"

void setup() {
  // Serial debug
  Serial.begin(115200);
  delay(100);
  Serial.println("\n=== SunSmile Sistem Absensi ===");

  // S1: inisialisasi GPIO
  hal_pins::init();
  Serial.println("[HAL] GPIO initialized");

  // S4: indikator
  drv_switch_buzz::ledMerah(false);
  drv_switch_buzz::ledHijau(false);

  // S3: inisialisasi OLED
  drv_display::init();
  Serial.println("[DISPLAY] OLED initialized");

  // S2: inisialisasi MFRC522
  drv_rfid::init();
  Serial.println("[RFID] MFRC522 initialized");

  // S5: connect WiFi
  drv_display::tampilRegistrasi("Connect WiFi...");
  net_wifi::init();
  bool wifiOk = net_wifi::connect(10000);
  if (!wifiOk) {
    Serial.println("[WIFI] Gagal connect");
    drv_display::tampilError(drv_display::Error::E1_WIFI_GAGAL);
    drv_switch_buzz::beepBlocking(2);
    // Lanjut mencoba reconnect di loop
  } else {
    Serial.printf("[WIFI] Connected, IP: %s, RSSI: %d dBm\n",
                  net_wifi::ip().c_str(), net_wifi::rssi());
    drv_switch_buzz::beepBlocking(1);
  }

  // S6: sinkronisasi NTP
  net_time::init();
  bool ntpOk = net_time::cekSinkron();
  if (!ntpOk) {
    Serial.println("[NTP] Belum sinkron, akan retry di loop");
  } else {
    Serial.printf("[NTP] Waktu: %s\n", net_time::iso8601().c_str());
  }

  Serial.println("[FSM] Mulai state machine");
  app_fsm::gantiState(app_fsm::State::IDLE);
}

void loop() {
  // S8: finite state machine non-blocking
  app_fsm::loop();
}
