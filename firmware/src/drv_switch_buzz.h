// ============================================================================
// S4: drv_switch_buzz - Driver saklar mode + buzzer + LED
// Membaca saklar SPDT (READ/WRITE) dengan debounce,
// membunyikan beep OK/gagal, dan mengendalikan LED hijau/merah.
// Library: Arduino.h
// ============================================================================

#pragma once
#include <Arduino.h>
#include "hal_pins.h"

namespace drv_switch_buzz {

// Baca posisi saklar dengan debounce 50ms.
// true  = READ  (mode absen)
// false = WRITE (mode registrasi kartu)
inline bool isReadMode() {
  static uint32_t lastRead = 0;
  static bool lastState = true;
  static bool stable = true;

  uint32_t now = millis();
  bool raw = digitalRead(hal_pins::PIN_SWITCH) == HIGH;

  if (raw != lastState) {
    lastState = raw;
    lastRead = now;
  } else if (now - lastRead >= hal_pins::SWITCH_DEBOUNCE) {
    stable = raw;
  }
  return stable;
}

// Non-blocking beep: 100 ms ON, 80 ms OFF per step.
static uint8_t beepSteps = 0;
static bool buzzerOn = false;
static uint32_t beepNext = 0;

inline void startBeep(uint8_t count) {
  beepSteps = count * 2;
  buzzerOn = false;
  beepNext = millis();
}

// Beep berhasil: 1x pendek
inline void beepOk() { startBeep(1); }

// Beep gagal: 2x pendek
inline void beepGagal() { startBeep(2); }

// Dipanggil dari loop utama; tidak memblokir FSM.
inline void loop() {
  if (beepSteps == 0) return;

  uint32_t now = millis();
  if ((int32_t)(now - beepNext) < 0) return;

  if (!buzzerOn) {
    tone(hal_pins::PIN_BUZZER, hal_pins::BUZZER_FREQ, 100);
    buzzerOn = true;
    beepSteps--;
    beepNext = now + 100;
  } else {
    noTone(hal_pins::PIN_BUZZER);
    buzzerOn = false;
    beepSteps--;
    beepNext = now + 80;
  }
}

// Hanya untuk setup(): boot boleh memblokir singkat untuk feedback.
inline void beepBlocking(uint8_t count) {
  for (uint8_t i = 0; i < count; i++) {
    tone(hal_pins::PIN_BUZZER, hal_pins::BUZZER_FREQ, 100);
    delay(100);
    noTone(hal_pins::PIN_BUZZER);
    if (i + 1 < count) delay(80);
  }
}

// LED hijau = hadir/sukses
inline void ledHijau(bool on) {
  digitalWrite(hal_pins::PIN_LED_HIJAU, on ? HIGH : LOW);
}

// LED merah = error
inline void ledMerah(bool on) {
  digitalWrite(hal_pins::PIN_LED_MERAH, on ? HIGH : LOW);
}

}  // namespace drv_switch_buzz
