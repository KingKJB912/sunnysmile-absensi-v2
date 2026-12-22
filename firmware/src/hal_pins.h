// ============================================================================
// S1: hal_pins - Hardware Abstraction Layer untuk GPIO
// Inisialisasi pin GPIO, pull-up, dan konstanta pin untuk modul lain.
// Library: Arduino.h
// ============================================================================

#pragma once
#include <Arduino.h>

namespace hal_pins {

// MFRC522 (SPI) - H2
static constexpr uint8_t PIN_SS   = 5;    // SPI Slave Select
static constexpr uint8_t PIN_RST  = 27;   // Reset MFRC522 (bukan GPIO22 = SCL OLED)
static constexpr uint8_t PIN_MOSI = 23;
static constexpr uint8_t PIN_MISO = 19;
static constexpr uint8_t PIN_SCK  = 18;

// OLED SSD1306 (I2C) - H3
static constexpr uint8_t PIN_SDA = 21;
static constexpr uint8_t PIN_SCL = 22;    // SCL I2C; RST MFRC522 sudah dipisah ke GPIO27

// Saklar SPDT mode READ/WRITE - H4
// HIGH = READ (mode absen), LOW = WRITE (mode registrasi)
static constexpr uint8_t PIN_SWITCH = 4;

// Buzzer - H5 (via transistor 2N2222)
static constexpr uint8_t PIN_BUZZER = 15;

// LED indikator - H6
static constexpr uint8_t PIN_LED_HIJAU = 2;   // GPIO2 (onboard, hijau = sukses)
static constexpr uint8_t PIN_LED_MERAH = 14;  // GPIO14 (merah = error)

// Button reset - H9 (ke pin EN, hardware only)

// Frekuensi buzzer (Hz)
static constexpr uint32_t BUZZER_FREQ = 2300;  // 2.3kHz

// Interval polling RFID (ms)
static constexpr uint32_t RFID_POLL_INTERVAL = 200;

// Debounce saklar (ms)
static constexpr uint32_t SWITCH_DEBOUNCE = 50;

// Inisialisasi semua pin GPIO + pull-up
inline void init() {
  // SPI untuk MFRC522
  pinMode(PIN_SS, OUTPUT);
  pinMode(PIN_RST, OUTPUT);

  // Saklar mode dengan pull-up internal
  pinMode(PIN_SWITCH, INPUT_PULLUP);

  // Output
  pinMode(PIN_BUZZER, OUTPUT);
  pinMode(PIN_LED_HIJAU, OUTPUT);
  pinMode(PIN_LED_MERAH, OUTPUT);

  // Default state
  digitalWrite(PIN_BUZZER, LOW);
  digitalWrite(PIN_LED_HIJAU, LOW);
  digitalWrite(PIN_LED_MERAH, LOW);
}

}  // namespace hal_pins
