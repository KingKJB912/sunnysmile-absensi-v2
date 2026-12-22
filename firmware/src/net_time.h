// ============================================================================
// S6: net_time - Driver waktu via NTP
// Sinkronisasi timestamp WIB (UTC+7) melalui UDP port 123.
// Library: time.h + NTPClient (WiFiUDP bawaan ESP32 Arduino core)
// ============================================================================

#pragma once
#include <time.h>
#include <WiFiUdp.h>

namespace net_time {

#ifndef TZ_INFO
#define TZ_INFO "WIB-7"
#endif

static WiFiUDP ntpUdp;
static bool sinkron = false;

// Setup NTP & timezone
inline void init() {
  // ESP32 Arduino core sudah punya configTime bawaan
  configTzTime(TZ_INFO, "pool.ntp.org", "time.nist.gov");
}

// Sinkronisasi non-blocking. Mengembalikan true jika waktu sudah valid.
// time(nullptr) tidak menunggu; SNTP berjalan di background.
inline bool cekSinkron() {
  if (sinkron) return true;

  // 2026-01-01T00:00:00Z = 1767225600. Sebelum sync, time() = 0/1970.
  if (time(nullptr) < 1767225600) {
    return false;
  }
  sinkron = true;
  return true;
}

// Timestamp ISO 8601 dengan offset WIB.
// Contoh: "2026-09-09T08:20:00+07:00"
inline String iso8601() {
  struct tm timeinfo;
  if (!getLocalTime(&timeinfo, 0)) {
    return "1970-01-01T00:00:00+07:00";
  }

  char buf[32];
  strftime(buf, sizeof(buf), "%Y-%m-%dT%H:%M:%S+07:00", &timeinfo);
  return String(buf);
}

// Jam saja: "08:20"
inline String jam() {
  struct tm timeinfo;
  if (!getLocalTime(&timeinfo, 0)) {
    return "--:--";
  }
  char buf[8];
  strftime(buf, sizeof(buf), "%H:%M", &timeinfo);
  return String(buf);
}

// Tanggal saja: "2026-09-09"
inline String tanggal() {
  struct tm timeinfo;
  if (!getLocalTime(&timeinfo, 0)) {
    return "1970-01-01";
  }
  char buf[12];
  strftime(buf, sizeof(buf), "%Y-%m-%d", &timeinfo);
  return String(buf);
}

// Epoch time (detik sejak 1970)
inline unsigned long epoch() {
  time_t now;
  time(&now);
  return (unsigned long)now;
}

}  // namespace net_time
