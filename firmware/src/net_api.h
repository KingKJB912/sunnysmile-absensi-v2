// ============================================================================
// S7: net_api - Driver HTTP client untuk backend
// GET nama karyawan by UID, POST scan, PUT status, handshake mode WRITE.
// Library: HTTPClient.h + ArduinoJson.h
// ============================================================================

#pragma once
#include <HTTPClient.h>
#include <ArduinoJson.h>

namespace net_api {

#ifndef SERVER_URL
#define SERVER_URL "http://192.168.1.100:3000"
#endif

// Response GET /employee/{uid}
struct Employee {
  bool sukses;
  unsigned long long uid;
  String nama;
  long wage;
  String error;
};

// Response POST /scan
struct ScanResult {
  bool sukses;
  String nama;
  String status;  // hadir | izin | libur | absen
  int terlambatMenit;
  int pulangCepatMenit;
  String waktuTercatat;
  String error;
};

// GET /employee/{uid} - ambil nama karyawan
inline Employee getEmployee(unsigned long long uid) {
  Employee out{false, uid, "", 0, ""};
  HTTPClient http;

  // Aman selama drv_rfid::uidValid() membatasi UID ke 4 byte.
  String url = String(SERVER_URL) + "/employee/" + String((unsigned long)uid);
  http.begin(url);
  http.setTimeout(2000);

  int code = http.GET();
  if (code != 200) {
    out.error = "HTTP " + String(code);
    http.end();
    return out;
  }

  String body = http.getString();
  http.end();

  JsonDocument doc;
  DeserializationError err = deserializeJson(doc, body);
  if (err) {
    out.error = "JSON parse error";
    return out;
  }

  if (doc.containsKey("error")) {
    out.error = doc["error"].as<String>();
    return out;
  }

  out.sukses = true;
  out.uid = doc["uid"].as<unsigned long long>();
  out.nama = doc["name"].as<String>();
  out.wage = doc["wage"].as<long>();
  return out;
}

// POST /scan - kirim hasil scan RFID ke server
// arah: "masuk" | "pulang"
inline ScanResult postScan(unsigned long long uid, const String& arah,
                           const String& waktuIso, const String& deviceId) {
  ScanResult out{false, "", "", 0, 0, "", ""};
  HTTPClient http;

  String url = String(SERVER_URL) + "/scan";
  http.begin(url);
  http.addHeader("Content-Type", "application/json");
  http.setTimeout(2000);

  String payload;
  JsonDocument doc;
  // Aman selama drv_rfid::uidValid() membatasi UID ke 4 byte.
  doc["uid"] = (unsigned long)uid;
  doc["arah"] = arah;
  doc["waktu"] = waktuIso;
  doc["device_id"] = deviceId;
  serializeJson(doc, payload);

  int code = http.POST(payload);
  if (code != 200) {
    String body = http.getString();
    out.error = "HTTP " + String(code);
    if (body.length() > 0) {
      JsonDocument errDoc;
      if (!deserializeJson(errDoc, body) && errDoc.containsKey("error")) {
        out.error = errDoc["error"].as<String>();
      }
    }
    http.end();
    return out;
  }

  String body = http.getString();
  http.end();

  JsonDocument resDoc;
  DeserializationError err = deserializeJson(resDoc, body);
  if (err) {
    out.error = "JSON parse error";
    return out;
  }

  if (resDoc.containsKey("error")) {
    out.error = resDoc["error"].as<String>();
    return out;
  }

  out.sukses = true;
  out.nama = resDoc["nama"].as<String>();
  out.status = resDoc["status"].as<String>();
  out.terlambatMenit = resDoc["terlambat_menit"].as<int>();
  out.pulangCepatMenit = resDoc["pulang_cepat_menit"].as<int>();
  out.waktuTercatat = resDoc["waktu_tercatat"].as<String>();
  return out;
}

// Handshake untuk mode WRITE (registrasi kartu).
// Mengembalikan true jika server siap menerima UID baru.
inline bool cekHandshake() {
  HTTPClient http;
  http.begin(String(SERVER_URL) + "/");
  http.setTimeout(1500);
  int code = http.GET();
  http.end();
  return code == 200;
}

// POST /employee - daftarkan karyawan baru + kartu (mode registrasi)
inline bool postEmployee(unsigned long long uid, const String& nama,
                         const String& phone) {
  HTTPClient http;
  http.begin(String(SERVER_URL) + "/employee");
  http.addHeader("Content-Type", "application/json");
  http.setTimeout(2000);

  String payload;
  JsonDocument doc;
  // Aman selama drv_rfid::uidValid() membatasi UID ke 4 byte.
  doc["uid"] = (unsigned long)uid;
  doc["name"] = nama;
  doc["phone_number"] = phone;
  doc["card_exists"] = true;
  serializeJson(doc, payload);

  int code = http.POST(payload);
  http.end();
  return code == 201 || code == 200;
}

}  // namespace net_api
