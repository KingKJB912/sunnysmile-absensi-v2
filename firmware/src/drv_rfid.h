// ============================================================================
// S2: drv_rfid - Driver MFRC522 + MIFARE 1K
// Polling 200ms, baca UID kartu. Mode WRITE = registrasi UID ke server.
// Library: SPI.h + MFRC522.h
// ============================================================================

#pragma once
#include <SPI.h>
#include <MFRC522.h>
#include "hal_pins.h"

namespace drv_rfid {

static MFRC522 rfid(hal_pins::PIN_SS, hal_pins::PIN_RST);

// Inisialisasi SPI + MFRC522
inline void init() {
  SPI.begin(hal_pins::PIN_SCK, hal_pins::PIN_MISO, hal_pins::PIN_MOSI, hal_pins::PIN_SS);
  rfid.PCD_Init();
  delay(10);
  rfid.PCD_SetAntennaGain(MFRC522::RxGain_max);
}

// Polling: cek apakah ada kartu di reader (0-5cm).
// Mengembalikan true jika kartu terdeteksi & UID siap dibaca.
inline bool poll() {
  static uint32_t lastPoll = 0;
  uint32_t now = millis();
  if (now - lastPoll < hal_pins::RFID_POLL_INTERVAL) return false;
  lastPoll = now;

  if (!rfid.PICC_IsNewCardPresent()) return false;
  if (!rfid.PICC_ReadCardSerial()) return false;
  return true;
}

// True jika UID muat di 32-bit dan aman untuk backend saat ini.
// MIFARE 1K umumnya 4 byte; UID 7/10 byte akan ditolak dengan E5.
inline bool uidValid() {
  return rfid.uid.size > 0 && rfid.uid.size <= 4;
}

// Baca UID kartu sebagai string heksadesimal (untuk dikirim ke server).
// MIFARE 1K: UID 4 byte; 7/10 byte dideteksi oleh uidValid().
inline String bacaUid() {
  String uid = "";
  for (byte i = 0; i < rfid.uid.size; i++) {
    if (rfid.uid.uidByte[i] < 0x10) uid += "0";
    uid += String(rfid.uid.uidByte[i], HEX);
  }
  uid.toUpperCase();
  return uid;
}

// Konversi UID ke bigint (untuk kolom employee.uid).
// Panggil hanya setelah uidValid(); UID >4 byte ditolak oleh FSM.
inline unsigned long long bacaUidBigint() {
  unsigned long long val = 0;
  for (byte i = 0; i < rfid.uid.size; i++) {
    val = (val << 8) | rfid.uid.uidByte[i];
  }
  return val;
}

// Hentikan komunikasi dengan kartu (wajib setelah setiap baca)
inline void selesai() {
  rfid.PICC_HaltA();
  rfid.PCD_StopCrypto1();
}

// Registrasi kartu TIDAK menulis blok 0. Blok 0 MIFARE 1K adalah
// manufacturer block yang read-only pada kartu asli; identitas kartu adalah
// UID pabrik. Mode WRITE hanya membaca UID lalu mendaftarkannya ke server
// (lihat app_fsm::WRITE_TULIS). Ini menghindari auth Key A/B yang tidak
// tersedia untuk blok 0 dan menghindari perubahan identitas kartu.

}  // namespace drv_rfid
