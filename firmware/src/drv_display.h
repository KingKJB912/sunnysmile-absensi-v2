// ============================================================================
// S3: drv_display - Driver OLED SSD1306 0.96" 128x64 (I2C 0x3C)
// Render layar idle, nama+jam setelah scan, dan kode error E1-E5.
// Library: Wire.h + Adafruit_SSD1306 + Adafruit GFX
// ============================================================================

#pragma once
#include <Wire.h>
#include <Adafruit_GFX.h>
#include <Adafruit_SSD1306.h>
#include "hal_pins.h"

namespace drv_display {

static constexpr int SCREEN_W = 128;
static constexpr int SCREEN_H = 64;
static constexpr int OLED_ADDR = 0x3C;

static Adafruit_SSD1306 display(SCREEN_W, SCREEN_H, &Wire, -1);

// Kode error E1-E5
enum class Error : uint8_t {
  E1_WIFI_GAGAL    = 1,  // WiFi tidak terhubung
  E2_SERVER_GAGAL  = 2,  // backend tidak merespon
  E3_KARTU_TIDAK_TERDAFTAR = 3,  // UID tidak ada di database
  E4_NTP_GAGAL     = 4,  // sinkronisasi waktu gagal
  E5_KARTU_GAGAL   = 5,  // tulis/baca kartu gagal
};

inline void init() {
  Wire.begin(hal_pins::PIN_SDA, hal_pins::PIN_SCL);
  display.begin(SSD1306_SWITCHCAPVCC, OLED_ADDR);
  display.clearDisplay();
  display.setTextSize(1);
  display.setTextColor(SSD1306_WHITE);
  display.setCursor(0, 0);
  display.println("Sunnysmile v1.0");
  display.println("Initialized, awaiting read");
  display.display();
}

// Layar idle saat tidak ada aktivitas
inline void tampilIdle(const String& mode) {
  display.clearDisplay();
  display.setTextSize(2);
  display.setCursor(0, 8);
  display.println("Sunnysmile");
  display.setTextSize(1);
  display.setCursor(0, 40);
  display.print("Mode: ");
  display.println(mode);
  display.setCursor(0, 52);
  display.println("Tempel kartu...");
  display.display();
}

// Tampilkan nama karyawan + jam setelah scan berhasil
inline void tampilHadir(const String& nama, const String& jam, bool terlambat) {
  display.clearDisplay();
  display.setTextSize(1);
  display.setCursor(0, 0);
  display.println(terlambat ? "TERLAMBAT" : "HADIR");
  display.drawLine(0, 10, 128, 10, SSD1306_WHITE);
  display.setTextSize(2);
  display.setCursor(0, 18);
  display.println(nama.substring(0, 12));
  display.setTextSize(1);
  display.setCursor(0, 44);
  display.print("Jam: ");
  display.println(jam);
  display.display();
}

// Tampilkan error E1-E5
inline void tampilError(Error e) {
  display.clearDisplay();
  display.setTextSize(2);
  display.setCursor(0, 8);
  display.print("E");
  display.println(static_cast<uint8_t>(e));
  display.setTextSize(1);
  display.setCursor(0, 32);
  switch (e) {
    case Error::E1_WIFI_GAGAL:
      display.println("WiFi gagal");
      display.println("Cek router");
      break;
    case Error::E2_SERVER_GAGAL:
      display.println("Server gagal");
      display.println("Backend offline");
      break;
    case Error::E3_KARTU_TIDAK_TERDAFTAR:
      display.println("Kartu belum");
      display.println("terdaftar");
      break;
    case Error::E4_NTP_GAGAL:
      display.println("Waktu gagal");
      display.println("NTP error");
      break;
    case Error::E5_KARTU_GAGAL:
      display.println("Kartu gagal");
      display.println("Coba lagi");
      break;
  }
  display.display();
}

// Pesan saat mode registrasi kartu (WRITE)
inline void tampilRegistrasi(const String& status) {
  display.clearDisplay();
  display.setTextSize(1);
  display.setCursor(0, 0);
  display.println("MODE REGISTRASI");
  display.drawLine(0, 10, 128, 10, SSD1306_WHITE);
  display.setCursor(0, 24);
  display.println(status);
  display.display();
}

}  // namespace drv_display
