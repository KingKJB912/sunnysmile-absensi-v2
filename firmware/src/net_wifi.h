// ============================================================================
// S5: net_wifi - Driver WiFi
// Connect + auto-reconnect + cek RSSI.
// Library: WiFi.h
// ============================================================================

#pragma once
#include <WiFi.h>

namespace net_wifi {

#ifndef WIFI_SSID
#define WIFI_SSID "Sunnysmile_Klinik"
#endif
#ifndef WIFI_PASS
#define WIFI_PASS "klinik2026"
#endif

inline void init() {
  WiFi.mode(WIFI_STA);
  WiFi.setAutoReconnect(true);
}

// Mengembalikan true jika sudah terhubung AP
inline bool terhubung() {
  return WiFi.status() == WL_CONNECTED;
}

// Bloking connect dengan timeout. Mengembalikan true jika sukses.
inline bool connect(uint32_t timeoutMs = 10000) {
  if (terhubung()) return true;

  WiFi.begin(WIFI_SSID, WIFI_PASS);
  uint32_t start = millis();
  while (!terhubung() && (millis() - start < timeoutMs)) {
    delay(250);
  }
  return terhubung();
}

// Loop reconnect non-blocking (dipanggil dari FSM).
// Auto-reconnect sudah aktif; panggilan manual dibatasi tiap 5 detik agar
// tidak membanjiri state machine WiFi.
inline void loop() {
  static uint32_t lastAttempt = 0;
  static bool initialized = false;
  if (!initialized) {
    lastAttempt = millis() - 5000;
    initialized = true;
  }

  if (!terhubung() && (millis() - lastAttempt >= 5000)) {
    lastAttempt = millis();
    WiFi.reconnect();
  }
}

// Kekuatan sinyal dBm
inline int rssi() {
  return WiFi.RSSI();
}

// IP address sebagai String
inline String ip() {
  return WiFi.localIP().toString();
}

}  // namespace net_wifi
