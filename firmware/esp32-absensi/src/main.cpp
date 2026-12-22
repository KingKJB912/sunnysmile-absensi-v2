// SunnySmile ESP32 Absensi — MFRC522 + LCD 16x2 I2C + Tombol Mode D13 + LittleFS queue + HTTP/HTTPS + opsional MQTT.
#include <Arduino.h>
#include <WiFi.h>
#include <WiFiClientSecure.h>
#include <HTTPClient.h>
#include <SPI.h>
#include <Wire.h>
#include <LiquidCrystal_I2C.h>
#include <MFRC522.h>
#include <ArduinoJson.h>
#include <LittleFS.h>
#include <time.h>
#include <sys/time.h>
#include "config.h"

#if MQTT_ENABLED
#include <PubSubClient.h>
WiFiClient espClient;
PubSubClient mqtt(espClient);
#endif

MFRC522 rfid(RC522_SS, RC522_RST);
LiquidCrystal_I2C *lcd = nullptr;
bool lcdOk = false;

String mode = "absen"; // absen (READ) | enroll (WRITE)
String arah = "masuk"; // masuk | pulang, one-shot pulang lewat long press D13

// Tombol tunggal D13: short press = mode, long press = arah pulang.
const unsigned long BTN_DEBOUNCE_MS = 60;
const unsigned long BTN_LONG_MS = 1200;

// Satu ACK bisa palsu kalau bus mengambang (tanpa pull-up / SDA-SCL lepas) —
// maka alamat harus menjawab 5 kali berturut-turut baru dianggap ada.
bool i2cPresent(uint8_t addr) {
  for (int i = 0; i < 5; i++) {
    Wire.beginTransmission(addr);
    if (Wire.endTransmission() != 0) return false;
  }
  return true;
}

// Scan bus pada pin SDA/SCL yang sedang aktif. 0 = tidak ada perangkat.
uint8_t scanBus() {
  bool found[128] = { false };
  int first = -1;
  Serial.print("[i2c] found:");
  for (uint8_t a = 0x08; a <= 0x77; a++) {
    if (!i2cPresent(a)) continue;
    found[a] = true;
    if (first < 0) first = a;
    Serial.printf(" 0x%02X", a);
  }
  if (first < 0) {
    Serial.println(" (tidak ada)");
    return 0;
  }
  Serial.println();
  if (found[LCD_ADDR]) return LCD_ADDR;
  if (found[0x3F]) return 0x3F;
  return (uint8_t)first; // mis. backpack PCF8574A di 0x39
}

uint8_t findLcdAddr() {
  Wire.begin(); // SDA=21, SCL=22 (default ESP32)
  uint8_t addr = scanBus();
  if (addr) return addr;
  // Wiring SDA/SCL ketuker itu gejalanya sama: bus kosong. Coba kebalikannya.
  Wire.begin(22, 21);
  Serial.println("[i2c] ulang dengan SDA/SCL ditukar...");
  addr = scanBus();
  if (addr) Serial.println("[i2c] KETEMU dengan SDA/SCL ditukar — betulkan kabel SDA<->SCL");
  return addr;
}

void showLcd(const String &line1, const String &line2) {
  if (!lcdOk) return;
  lcd->clear();
  lcd->setCursor(0, 0);
  lcd->print(line1.substring(0, LCD_COLS));
  lcd->setCursor(0, 1);
  lcd->print(line2.substring(0, LCD_COLS));
}

void beep(bool ok) {
#if HAS_BUZZER_LED
  digitalWrite(ok ? LED_OK : LED_ERR, HIGH);
  digitalWrite(BUZZER_PIN, HIGH);
  delay(ok ? 120 : 350);
  digitalWrite(BUZZER_PIN, LOW);
  digitalWrite(ok ? LED_OK : LED_ERR, LOW);
#else
  (void)ok;
#endif
}

// NTP belum sinkron → waktu masih 1970. Jangan kirim/antrikan tap (dulu jadi baris 1970-01-01).
bool waktuSiap() { return time(nullptr) > 1700000000; }

String nowISO() {
  struct tm t;
  char buf[32];
  getLocalTime(&t, 0)
      ? strftime(buf, sizeof(buf), "%Y-%m-%dT%H:%M:%S+07:00", &t)
      : snprintf(buf, sizeof(buf), "1970-01-01T00:00:00+07:00");
  return String(buf);
}

String uidHex(MFRC522::Uid &u) {
  String s;
  for (byte i = 0; i < u.size; i++) {
    if (u.uidByte[i] < 0x10) s += "0";
    s += String(u.uidByte[i], HEX);
  }
  s.toUpperCase();
  return s;
}

// http:// pakai WiFiClient biasa, https:// pakai TLS (Railway)
void beginHttp(HTTPClient &http, const String &url, WiFiClientSecure &tls) {
  if (url.startsWith("https://")) {
    tls.setInsecure();
    http.begin(tls, url);
  } else {
    http.begin(url);
  }
  http.setTimeout(5000);
}

int postJsonHttp(const String &payload, String &respBody) {
  if (WiFi.status() != WL_CONNECTED) return -1;
  HTTPClient http;
  WiFiClientSecure tls;
  beginHttp(http, String(API_URL), tls);
  http.addHeader("Content-Type", "application/json");
  http.addHeader("X-Device-Id", DEVICE_ID);
  http.addHeader("X-Device-Secret", DEVICE_SECRET);
  int code = http.POST(payload);
  if (code > 0) respBody = http.getString();
  http.end();
  return code;
}

// Basis URL API tanpa /scan → untuk /enroll, /health, /device/.../mode.
String apiBase() {
  String b = String(API_URL);
  int i = b.lastIndexOf("/scan");
  return i > 0 ? b.substring(0, i) : b;
}

// Mode ENROLL: UID dikirim ke backend → muncul di dashboard admin untuk diberi nama.
bool postEnroll(const String &uid) {
  if (WiFi.status() != WL_CONNECTED) return false;
  JsonDocument doc;
  doc["uid"] = uid;
  doc["device_id"] = DEVICE_ID;
  String payload;
  serializeJson(doc, payload);

  HTTPClient http;
  WiFiClientSecure tls;
  beginHttp(http, apiBase() + "/enroll", tls);
  http.addHeader("Content-Type", "application/json");
  http.addHeader("X-Device-Id", DEVICE_ID);
  int code = http.POST(payload);
  String body = code > 0 ? http.getString() : "";
  http.end();
  Serial.printf("[enroll] POST /enroll -> %d %s\n", code, body.c_str());
  return code >= 200 && code < 300;
}

// Self-test saat boot + sinkron jam dari header Date backend.
// NTP sering diblokir WiFi kampus; header Date selalu ada dan cukup akurat (±1 s).
void checkServer() {
  String health = String(API_URL);
  int i = health.lastIndexOf("/scan");
  if (i > 0) health = health.substring(0, i) + "/health";
  HTTPClient http;
  WiFiClientSecure tls;
  beginHttp(http, health, tls);
  static const char *headerKeys[] = { "Date" };
  http.collectHeaders(headerKeys, 1); // tanpa ini http.header("Date") selalu kosong
  int code = http.GET();
  String body = code > 0 ? http.getString() : "";
  String dateHdr = http.header("Date");
  http.end();
  Serial.printf("[api] GET %s -> %d %s\n", health.c_str(), code, body.c_str());

  if (!waktuSiap() && dateHdr.length()) {
    struct tm tm = {};
    if (strptime(dateHdr.c_str(), "%a, %d %b %Y %H:%M:%S", &tm)) {
      char tz[16];
      snprintf(tz, sizeof(tz), "WIB-%ld", GMT_OFFSET_SEC / 3600);
      setenv("TZ", "UTC0", 1);
      tzset();
      time_t epoch = mktime(&tm); // header Date = GMT, jadi hitung sebagai UTC
      setenv("TZ", tz, 1);
      tzset();
      timeval tv = { epoch, 0 };
      settimeofday(&tv, nullptr);
      Serial.printf("[jam] disinkron dari header Date: %s\n", dateHdr.c_str());
    }
  }

  showLcd(code == 200 ? "API OK:3000" : "API Err " + String(code), WiFi.localIP().toString());
  delay(1500);
}

void queuePush(const String &line) {
  File f = LittleFS.open("/queue.txt", "a");
  if (f) {
    f.println(line);
    f.close();
  }
}

void queueFlush() {
  if (WiFi.status() != WL_CONNECTED) return;
  if (!LittleFS.exists("/queue.txt")) return;
  File f = LittleFS.open("/queue.txt", "r");
  String rest;
  while (f.available()) {
    String line = f.readStringUntil('\n');
    line.trim();
    if (!line.length()) continue;
    bool ok = false;
#if MQTT_ENABLED
    if (mqtt.connected()) ok = mqtt.publish(MQTT_TOPIC_TAP, line.c_str(), false);
#endif
    if (!ok) {
      String body;
      int code = postJsonHttp(line, body);
      ok = (code >= 200 && code < 300);
      if (code >= 400 && code < 500) {
        // 4xx = payload/UID invalid, percuma diantri ulang → buang biar antrian tidak macet
        Serial.printf("[queue] buang baris invalid (%d): %s\n", code, line.c_str());
        ok = true;
      }
    }
    if (ok) beep(true);
    else rest += line + "\n";
  }
  f.close();
  File w = LittleFS.open("/queue.txt", "w");
  if (w) {
    w.print(rest);
    w.close();
  }
}

bool sendTap(const String &uid) {
  if (!waktuSiap()) {
    showLcd("UID: " + uid, "NTP blm sinkron");
    Serial.println("[tap] ditolak: jam NTP belum sinkron");
    return false;
  }
  JsonDocument doc;
  doc["uid"] = uid;
  doc["arah"] = arah;
  doc["waktu"] = nowISO();
  doc["device_id"] = DEVICE_ID;
  String payload;
  serializeJson(doc, payload);

  bool wasPulang = (arah == "pulang");

#if MQTT_ENABLED
  if (mqtt.connected() && mqtt.publish(MQTT_TOPIC_TAP, payload.c_str(), false)) {
    beep(true);
    showLcd("UID: " + uid, wasPulang ? "Pulang OK" : "MQTT terkirim");
    if (wasPulang) arah = "masuk";
    return true;
  }
#endif

  if (WiFi.status() == WL_CONNECTED) {
    String body;
    int code = postJsonHttp(payload, body);
    Serial.printf("[http] code=%d body=%s\n", code, body.c_str());
    if (code >= 200 && code < 300) {
      beep(true);
      showLcd("UID: " + uid, wasPulang ? "Pulang OK" : "Absen OK (" + String(code) + ")");
      if (wasPulang) arah = "masuk";
      queueFlush();
      return true;
    }
    showLcd("UID: " + uid, code == 404 ? "Kartu blm daftar" : "HTTP Err " + String(code));
    delay(2000); // tahan pesan error di LCD supaya terbaca, bukan sekadar berkedip
  } else {
    showLcd("UID: " + uid, "Offline (Queued)");
  }

  queuePush(payload);
  if (wasPulang) arah = "masuk"; // one-shot tetap tercatat di antrian
  beep(false);
  return false;
}

#if MQTT_ENABLED
void onMqtt(char *topic, byte *pl, unsigned int len) {
  JsonDocument d;
  if (deserializeJson(d, pl, len)) return;
  String cmd = d["cmd"] | "";
  if (cmd == "enroll" || cmd == "mode_enroll") mode = "enroll";
  else if (cmd == "mode_absen") {
    mode = "absen";
    arah = "masuk";
  } else if (cmd == "beep") beep(true);
  else if (cmd == "reboot") ESP.restart();
}
#endif

void showStandby() {
  if (mode == "enroll") {
    showLcd("Mode: ENROLL", "Tempel kartu...");
    return;
  }
  String m = (arah == "pulang") ? "ABSEN | PULANG" : "ABSEN | MASUK";
  showLcd(m, "Tempel kartu...");
}

// Server = sumber kebenaran mode → tombol web dan tombol D13 selalu sinkron.
void pollMode() {
  if (WiFi.status() != WL_CONNECTED) return;
  HTTPClient http;
  WiFiClientSecure tls;
  beginHttp(http, apiBase() + "/device/" + DEVICE_ID + "/mode", tls);
  int code = http.GET();
  if (code != 200) {
    http.end();
    return;
  }
  JsonDocument doc;
  DeserializationError err = deserializeJson(doc, http.getString());
  http.end();
  if (err) return;
  String m = String(doc["mode"] | "");
  String dir = String(doc["direction"] | "");
  if ((m == "absen" || m == "enroll") && m != mode) {
    mode = m;
    if (mode == "absen") arah = "masuk";
    Serial.println("[mode] remote -> " + mode);
    showStandby();
  }
  if (mode == "absen" && (dir == "masuk" || dir == "pulang") && arah != dir) {
    arah = dir;
    Serial.println("[mode] arah remote -> " + arah);
    showStandby();
  }
}

// Firmware melaporkan arah long press ke server agar tidak ditimpa polling.
void pushDirection() {
  if (WiFi.status() != WL_CONNECTED) return;
  String payload = String("{\"direction\":\"") + arah + "\"}";
  HTTPClient http;
  WiFiClientSecure tls;
  beginHttp(http, apiBase() + "/device/" + DEVICE_ID + "/direction", tls);
  http.addHeader("Content-Type", "application/json");
  http.addHeader("X-Device-Id", DEVICE_ID);
  int code = http.POST(payload);
  http.end();
  Serial.printf("[arah] lapor server -> %d direction=%s\n", code, arah.c_str());
}

void pushMode() {
  if (WiFi.status() != WL_CONNECTED) return;
  String payload = String("{\"mode\":\"") + mode + "\"}";
  HTTPClient http;
  WiFiClientSecure tls;
  beginHttp(http, apiBase() + "/device/" + DEVICE_ID + "/mode", tls);
  http.addHeader("Content-Type", "application/json");
  http.addHeader("X-Device-Id", DEVICE_ID);
  int code = http.POST(payload);
  http.end();
  Serial.printf("[mode] lapor server -> %d mode=%s\n", code, mode.c_str());
}

void checkModeButton() {
  static bool pressed = false;
  static unsigned long pressStart = 0;
  static bool longHandled = false;
  bool raw = digitalRead(BTN_MODE_PIN);

  if (raw == LOW) {
    if (!pressed) {
      pressed = true;
      pressStart = millis();
      longHandled = false;
      return;
    }
    if (longHandled || millis() - pressStart < BTN_LONG_MS) return;

    longHandled = true;
    if (mode == "absen") {
      arah = (arah == "pulang") ? "masuk" : "pulang";
      Serial.println("[btn] Arah -> " + arah);
      showStandby();
      beep(true);
      pushDirection();
    } else {
      showLcd("Mode: ENROLL", "Long press n/a");
    }
    return;
  }

  if (!pressed) return;
  unsigned long held = millis() - pressStart;
  pressed = false;
  if (longHandled || held < BTN_DEBOUNCE_MS) return;

  mode = (mode == "absen") ? "enroll" : "absen";
  if (mode == "absen") arah = "masuk";
  Serial.println("[btn] Mode berubah -> " + mode);
  showStandby();
  pushMode();
}

void setup() {
  Serial.begin(115200);
  delay(200);
  Serial.println("\n=== SunnySmile ESP32 Absensi ===");

  pinMode(BTN_MODE_PIN, INPUT_PULLUP);
#if HAS_BUZZER_LED
  pinMode(BUZZER_PIN, OUTPUT);
  pinMode(LED_OK, OUTPUT);
  pinMode(LED_ERR, OUTPUT);
#endif

  Wire.begin();
  uint8_t lcdAddr = findLcdAddr();
  if (lcdAddr) {
    lcd = new LiquidCrystal_I2C(lcdAddr, LCD_COLS, LCD_ROWS);
    lcd->init();
    lcd->backlight();
    lcdOk = true;
    Serial.printf("[lcd] ok, alamat 0x%02X\n", lcdAddr);
  } else {
    Serial.println("[lcd] TIDAK ADA di bus I2C — cek VCC/GND LCD, lalu putar potensi kontras VR1");
  }
  showLcd("SunnySmile", "Init RFID...");

  SPI.begin();
  rfid.PCD_Init();
  byte ver = rfid.PCD_ReadRegister(MFRC522::VersionReg);
  Serial.printf("[rfid] MFRC522 Firmware Version: 0x%02X\n", ver);

  LittleFS.begin(true);

  showLcd("Connect WiFi...", WIFI_SSID);
  WiFi.mode(WIFI_STA);
  WiFi.begin(WIFI_SSID, WIFI_PASS);
  unsigned long start = millis();
  while (WiFi.status() != WL_CONNECTED && millis() - start < 5000) {
    delay(250);
    Serial.print(".");
  }
  Serial.println();

  if (WiFi.status() == WL_CONNECTED) {
    Serial.println("[wifi] Connected, IP: " + WiFi.localIP().toString());
    configTime(GMT_OFFSET_SEC, 0, NTP_SERVER);
    unsigned long ntpStart = millis();
    while (!waktuSiap() && millis() - ntpStart < 3000) delay(200);
    checkServer();
    Serial.println(waktuSiap() ? "[jam] siap" : "[jam] BELUM sinkron — tap ditolak sampai jam benar");
    pollMode(); // ikuti mode terakhir yang diset dari dashboard
  } else {
    Serial.println("[wifi] Offline (mode tes scanner lokal)");
  }

#if MQTT_ENABLED
  mqtt.setServer(MQTT_HOST, MQTT_PORT);
  mqtt.setCallback(onMqtt);
#endif

  showStandby();
  Serial.println("[absensi] Siap! mode=" + mode);
}

void loop() {
  checkModeButton();

  // Sinkron mode dengan server tiap 1 s agar tombol web terasa langsung.
  static unsigned long lastModePoll = 0;
  if (millis() - lastModePoll > 1000) {
    lastModePoll = millis();
    pollMode();
  }

  // Pulih sendiri kalau jam belum benar (mis. WiFi baru connect belakangan).
  static unsigned long lastSyncTry = 0;
  if (!waktuSiap() && WiFi.status() == WL_CONNECTED && millis() - lastSyncTry > 60000) {
    lastSyncTry = millis();
    checkServer();
    showStandby();
  }

#if MQTT_ENABLED
  static unsigned long lastMqttTry = 0;
  if (WiFi.status() == WL_CONNECTED && !mqtt.connected() && millis() - lastMqttTry > 10000) {
    lastMqttTry = millis();
    String cid = String(DEVICE_ID) + "-" + String(random(0xffff), HEX);
    if (mqtt.connect(cid.c_str())) mqtt.subscribe(MQTT_TOPIC_CMD, 0);
  }
  mqtt.loop();
#endif

  if (!rfid.PICC_IsNewCardPresent() || !rfid.PICC_ReadCardSerial()) {
    delay(50);
    return;
  }

  String uid = uidHex(rfid.uid);
  Serial.printf("[tap] UID=%s arah=%s mode=%s\n", uid.c_str(), arah.c_str(), mode.c_str());

  if (mode == "enroll") {
    // UID dikirim ke backend → muncul di panel "Kartu menunggu didaftarkan" pada dashboard.
    showLcd("UID baru:", uid);
    bool sent = postEnroll(uid);
    Serial.println(sent ? "[enroll] terkirim ke web dashboard"
                        : "[enroll] GAGAL kirim - daftarkan manual: " + uid);
    beep(true);
  } else {
    sendTap(uid);
  }

  rfid.PICC_HaltA();
  rfid.PCD_StopCrypto1();
  delay(1200);
  showStandby();
}
