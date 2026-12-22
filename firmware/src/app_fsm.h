// ============================================================================
// S8: app_fsm - Finite State Machine utama (non-blocking)
// Mengatur alur: IDLE -> SCAN -> UPLOAD -> HASIL -> IDLE
//               IDLE -> WRITE_HANDSHAKE -> WRITE_TULIS (registrasi UID) -> IDLE
// Handshake bisa di-abort oleh saklar. Catatan: masih ada blocking call
// (delay/HTTP/NTP) yang dilacak sebagai P1 di notes/tuning-log.md.
// ============================================================================

#pragma once
#include <Arduino.h>
#include "hal_pins.h"
#include "drv_switch_buzz.h"
#include "drv_display.h"
#include "drv_rfid.h"
#include "net_wifi.h"
#include "net_time.h"
#include "net_api.h"

namespace app_fsm {

enum class State : uint8_t {
  IDLE,           // menunggu kartu
  SCAN,           // kartu terdeteksi, baca UID
  UPLOAD,         // kirim POST /scan ke server
  HASIL,          // tampilkan hasil di OLED, beep, LED
  WRITE_HANDSHAKE,// mode registrasi: tunggu server siap
  WRITE_TULIS,    // registrasi UID kartu ke server (tidak menulis blok 0)
  WRITE_HASIL,    // tampilkan sukses registrasi 2 detik
  ERROR_STATE,    // tampilkan error E1-E5 selama 3 detik
};

static State state = State::IDLE;
static uint32_t stateStart = 0;
static String lastUid = "";
static String lastNama = "";
static unsigned long long lastUidBig = 0;
static bool layarDirty = true;
static bool lastReadMode = true;

// Ganti state + catat timestamp; gambar ulang layar saat state berubah.
inline void gantiState(State s) {
  state = s;
  stateStart = millis();
  layarDirty = true;
}

// Reset semua indikator
inline void resetIndikator() {
  drv_switch_buzz::ledHijau(false);
  drv_switch_buzz::ledMerah(false);
}

// Tampilkan error; ERROR_STATE yang menahan 3 detik tanpa memblokir loop.
inline void handleError(drv_display::Error e) {
  drv_display::tampilError(e);
  drv_switch_buzz::ledMerah(true);
  drv_switch_buzz::beepGagal();
  gantiState(State::ERROR_STATE);
}

// Loop utama FSM - dipanggil dari Arduino loop()
inline void loop() {
  // Selalu jaga koneksi WiFi & cek sinkron NTP
  net_wifi::loop();
  net_time::cekSinkron();
  drv_switch_buzz::loop();

  bool readMode = drv_switch_buzz::isReadMode();

  switch (state) {
    // ---------------------------------------------------- IDLE
    case State::IDLE: {
      if (layarDirty || readMode != lastReadMode) {
        drv_display::tampilIdle(readMode ? "ABSEN" : "REGISTRASI");
        layarDirty = false;
        lastReadMode = readMode;
      }
      resetIndikator();

      // Mode WRITE: langsung lompat ke handshake
      if (!readMode) {
        if (!net_wifi::terhubung()) {
          handleError(drv_display::Error::E1_WIFI_GAGAL);
          return;
        }
        gantiState(State::WRITE_HANDSHAKE);
        return;
      }

      // Mode READ: polling kartu
      if (drv_rfid::poll()) {
        gantiState(State::SCAN);
      }
      break;
    }

    // ---------------------------------------------------- SCAN (baca UID)
    case State::SCAN: {
      lastUid = drv_rfid::bacaUid();
      lastUidBig = drv_rfid::bacaUidBigint();
      Serial.printf("[RFID] UID: %s (%llu)\n", lastUid.c_str(), lastUidBig);

      // Backend saat ini menyimpan UID 32-bit; tolak 7/10 byte secara eksplisit
      // agar tidak terjadi truncation diam-diam.
      if (!drv_rfid::uidValid()) {
        Serial.printf("[RFID] UID %u byte tidak didukung (maks 4)\n",
                      (unsigned)(lastUid.length() / 2));
        drv_rfid::selesai();
        handleError(drv_display::Error::E5_KARTU_GAGAL);
        return;
      }

      if (!net_wifi::terhubung()) {
        drv_rfid::selesai();
        handleError(drv_display::Error::E1_WIFI_GAGAL);
        return;
      }
      if (!net_time::cekSinkron()) {
        drv_rfid::selesai();
        handleError(drv_display::Error::E4_NTP_GAGAL);
        return;
      }

      gantiState(State::UPLOAD);
      break;
    }

    // ---------------------------------------------------- UPLOAD (POST /scan)
    case State::UPLOAD: {
      String waktuIso = net_time::iso8601();
      Serial.printf("[NET] POST /scan uid=%llu waktu=%s\n", lastUidBig,
                    waktuIso.c_str());

      net_api::ScanResult res =
          net_api::postScan(lastUidBig, "masuk", waktuIso, "pintu-utama");
      drv_rfid::selesai();

      if (!res.sukses) {
        Serial.printf("[NET] Gagal: %s\n", res.error.c_str());
        if (res.error.indexOf("tidak terdaftar") >= 0) {
          handleError(drv_display::Error::E3_KARTU_TIDAK_TERDAFTAR);
        } else {
          handleError(drv_display::Error::E2_SERVER_GAGAL);
        }
        return;
      }

      lastNama = res.nama;
      bool terlambat = res.terlambatMenit > 0;
      Serial.printf("[NET] OK: %s status=%s telat=%d menit\n",
                    res.nama.c_str(), res.status.c_str(), res.terlambatMenit);

      drv_display::tampilHadir(res.nama, net_time::jam(), terlambat);
      drv_switch_buzz::ledHijau(true);
      drv_switch_buzz::beepOk();

      gantiState(State::HASIL);
      break;
    }

    // ---------------------------------------------------- HASIL (tampilkan 3 detik)
    case State::HASIL: {
      if (millis() - stateStart >= 3000) {
        resetIndikator();
        gantiState(State::IDLE);
      }
      break;
    }

    // ---------------------------------------------------- WRITE_HANDSHAKE
    // Non-blocking & interruptible: jika saktar kembali ke READ, abort.
    case State::WRITE_HANDSHAKE: {
      // Abort jika saklar pindah ke READ
      if (drv_switch_buzz::isReadMode()) {
        Serial.println("[FSM] Abort handshake: saklar kembali ke READ");
        gantiState(State::IDLE);
        return;
      }

      if (layarDirty) {
        drv_display::tampilRegistrasi("Menunggu server...");
        layarDirty = false;
      }

      // Cek handshake setiap 100ms, total timeout 10 detik
      if (millis() - stateStart >= 100 && net_api::cekHandshake()) {
        Serial.println("[NET] Handshake OK, menunggu kartu kosong");
        gantiState(State::WRITE_TULIS);
      } else if (millis() - stateStart >= 10000) {
        handleError(drv_display::Error::E2_SERVER_GAGAL);
      }
      break;
    }

    // ---------------------------------------------------- WRITE_TULIS
    case State::WRITE_TULIS: {
      // Abort jika saklar kembali ke READ
      if (drv_switch_buzz::isReadMode()) {
        Serial.println("[FSM] Abort write: saklar kembali ke READ");
        gantiState(State::IDLE);
        return;
      }

      if (layarDirty) {
        drv_display::tampilRegistrasi("Tempel kartu\nkosong...");
        layarDirty = false;
      }

      if (drv_rfid::poll()) {
        String uidHex = drv_rfid::bacaUid();

        if (!drv_rfid::uidValid()) {
          Serial.printf("[RFID] UID registrasi %u byte tidak didukung (maks 4)\n",
                        (unsigned)(uidHex.length() / 2));
          drv_rfid::selesai();
          handleError(drv_display::Error::E5_KARTU_GAGAL);
          return;
        }

        // Registrasi server-side: kartu tidak ditulis. UID pabrik adalah
        // identitas kartu; backend yang memasangkan UID ke karyawan.
        unsigned long long uidBaru = drv_rfid::bacaUidBigint();
        Serial.printf("[RFID] Registrasi UID: %s (%llu)\n", uidHex.c_str(), uidBaru);

        bool regOk = net_api::postEmployee(uidBaru, "Karyawan Baru", "");
        drv_rfid::selesai();

        if (regOk) {
          drv_display::tampilRegistrasi("Kartu terdaftar!\nUID: " + uidHex);
          drv_switch_buzz::ledHijau(true);
          drv_switch_buzz::beepOk();
          Serial.println("[NET] Registrasi sukses");
          gantiState(State::WRITE_HASIL);
        } else {
          handleError(drv_display::Error::E2_SERVER_GAGAL);
          return;
        }
      }
      break;
    }

    // ---------------------------------------------------- WRITE_HASIL (2 detik)
    case State::WRITE_HASIL: {
      if (drv_switch_buzz::isReadMode()) {
        gantiState(State::IDLE);
        return;
      }
      if (millis() - stateStart >= 2000) {
        resetIndikator();
        gantiState(State::IDLE);
      }
      break;
    }

    // ---------------------------------------------------- ERROR (3 detik)
    case State::ERROR_STATE: {
      if (millis() - stateStart >= 3000) {
        resetIndikator();
        gantiState(State::IDLE);
      }
      break;
    }
  }
}

}  // namespace app_fsm
