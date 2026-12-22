(function () {
  "use strict";

  var state = null;
  var lastTapAt = null;
  var toastTimer = null;

  function $(id) { return document.getElementById(id); }

  function wibParts() {
    var parts = new Intl.DateTimeFormat("en-GB", {
      timeZone: "Asia/Jakarta", hour: "2-digit", minute: "2-digit",
      second: "2-digit", hour12: false,
    }).formatToParts(new Date());
    var out = {};
    parts.forEach(function (p) { if (p.type !== "literal") out[p.type] = p.value; });
    return out;
  }

  function nowMinutes() {
    var p = wibParts();
    return Number(p.hour) * 60 + Number(p.minute);
  }

  function fmtClock() {
    var p = wibParts();
    return p.hour + ":" + p.minute;
  }

  function fmtDate() {
    return new Date().toLocaleDateString("id-ID", {
      timeZone: "Asia/Jakarta", weekday: "long", day: "numeric",
      month: "long", year: "numeric",
    });
  }

  function parseHHMM(s) {
    var m = /^(\d{2}):(\d{2})$/.exec(s || "");
    return m ? Number(m[1]) * 60 + Number(m[2]) : null;
  }

  function fmtDuration(minutes) {
    minutes = Math.max(0, Math.round(minutes));
    var h = Math.floor(minutes / 60);
    var m = minutes % 60;
    if (h > 0) return h + " jam " + m + " menit";
    return m + " menit";
  }

  function setText(id, text) {
    var el = $(id);
    if (el) el.textContent = text;
  }

  function updateClock() {
    setText("clock-big", fmtClock());
    setText("date-big", fmtDate());
    setText("live-clock", fmtClock());
    if (state) {
      updateClinic();
      updateDevice();
    }
  }

  function updateClinic() {
    var c = state.clinic || {};
    var masuk = parseHHMM(c.jam_masuk);
    var pulang = parseHHMM(c.jam_pulang);
    var now = nowMinutes();
    if (masuk === null || pulang === null || pulang <= masuk) return;

    var open = now >= masuk && now < pulang;
    var countdown = "";
    var pct = 0;

    if (open) {
      countdown = "Tutup dalam " + fmtDuration(pulang - now);
      pct = ((now - masuk) / (pulang - masuk)) * 100;
    } else if (now < masuk) {
      countdown = "Buka dalam " + fmtDuration(masuk - now);
    } else {
      countdown = "Buka besok dalam " + fmtDuration(1440 - now + masuk);
      pct = 100;
    }

    setText("clinic-state", open ? "Klinik buka" : "Klinik tutup");
    setText("clinic-countdown", countdown);
    setText("clinic-hours", c.jam_masuk + " – " + c.jam_pulang + " WIB");
    var bar = $("work-progress");
    if (bar) bar.style.width = Math.max(0, Math.min(100, pct)) + "%";
    var stateEl = $("clinic-state");
    if (stateEl) {
      stateEl.classList.toggle("open", open);
      stateEl.classList.toggle("closed", !open);
    }
  }

  function deviceOnline() {
    var d = state && state.device;
    if (!d) return false;
    if (!d.last_seen) return false;
    var age = Date.now() - Date.parse(d.last_seen);
    return age < 30000;
  }

  function setDirection(direction) {
    if (!state || !state.device) return;
    fetch("/api/public/direction", {
      method: "POST",
      headers: { "content-type": "application/json" },
      body: JSON.stringify({ device_id: state.device.id, direction: direction }),
    })
      .then(function (r) { if (!r.ok) throw new Error("direction"); return r.json(); })
      .then(function (data) {
        state.device.direction = data.direction;
        updateDevice();
        showToastText(direction === "pulang" ? "Arah pulang aktif — tap kartu" : "Arah masuk aktif");
      })
      .catch(function () { showToastText("Gagal mengubah arah"); });
  }

  function updateDevice() {
    var d = state && state.device;
    var dot = $("device-dot");
    var card = $("device-card");
    var actions = $("pulang-actions");
    var btnPulang = $("btn-pulang");
    var btnMasuk = $("btn-masuk");

    if (!d) {
      setText("device-state", "Belum ada perangkat");
      setText("device-title", "Alat belum terhubung");
      setText("device-hint", "Hubungi admin untuk memeriksa perangkat.");
      setText("device-last", "—");
      setText("device-mode", "—");
      if (dot) dot.className = "status-dot off";
      if (card) card.classList.add("offline");
      if (actions) actions.hidden = true;
      return;
    }

    var online = deviceOnline();
    var mode = (d.mode || "absen").toLowerCase();
    var direction = (d.direction || "masuk").toLowerCase();
    if (dot) dot.className = "status-dot " + (online ? "on" : "off");
    if (card) card.classList.toggle("offline", !online);

    if (!online) {
      setText("device-state", "Belum terhubung");
      setText("device-title", "Alat belum terhubung");
      setText("device-hint", "Pastikan alat menyala dan WiFi tersambung ke hotspot klinik.");
    } else if (mode === "enroll") {
      setText("device-state", "Mode pendaftaran");
      setText("device-title", "Mode pendaftaran kartu");
      setText("device-hint", "Hubungi admin untuk mendaftarkan kartu baru. Absensi tetap bisa dilakukan setelah mode ABSEN.");
    } else if (direction === "pulang") {
      setText("device-state", "Mode pulang");
      setText("device-title", "Siap pulang — tap kartu");
      setText("device-hint", (d.name || "Reader") + " · " + (d.location || "Pintu masuk") + " — tap kartu untuk absensi pulang.");
    } else {
      setText("device-state", "Alat aktif");
      setText("device-title", "Silakan tempel kartu");
      setText("device-hint", (d.name || "Reader") + " · " + (d.location || "Pintu masuk") + " — tempel kartu RFID Anda.");
    }

    setText("device-mode", "Mode " + mode + " · arah " + direction);

    if (actions) {
      var showActions = online && mode === "absen";
      actions.hidden = !showActions;
      if (btnPulang) btnPulang.hidden = direction === "pulang";
      if (btnMasuk) btnMasuk.hidden = direction !== "pulang";
    }
    if (d.last_seen) {
      var age = Math.max(0, Math.round((Date.now() - Date.parse(d.last_seen)) / 1000));
      setText("device-last", online ? "Online " + age + " detik lalu" : "Terakhir terlihat " + age + " detik lalu");
    } else {
      setText("device-last", "Belum pernah terhubung");
    }
  }

  function updateLastTap() {
    var lt = state && state.last_tap;
    var box = $("last-tap");
    setText("today-taps", state && state.today_taps != null ? String(state.today_taps) : "0");
    if (!box) return;

    if (!lt) {
      box.textContent = "Belum ada tap hari ini.";
      return;
    }

    box.textContent = "";
    var strong = document.createElement("strong");
    strong.textContent = lt.name ? (lt.name + (lt.position ? " · " + lt.position : "")) : "Tap terakhir";
    var time = document.createElement("span");
    time.textContent = lt.time || "";
    box.appendChild(strong);
    box.appendChild(time);

    if (lt.at && lastTapAt !== null && lt.at !== lastTapAt) {
      showToast(lt);
    }
    lastTapAt = lt.at || null;
  }

  function showToast(lt) {
    var who = lt.name ? (lt.name + (lt.position ? " · " + lt.position : "")) : "";
    showToastText((who ? who + " — " : "") + "Absensi tercatat " + (lt.time || ""));
  }

  function showToastText(text) {
    var toast = $("tap-toast");
    if (!toast) return;
    toast.textContent = text;
    toast.hidden = false;
    toast.classList.add("show");
    if (toastTimer) clearTimeout(toastTimer);
    toastTimer = setTimeout(function () {
      toast.classList.remove("show");
      setTimeout(function () { toast.hidden = true; }, 250);
    }, 5000);
  }

  function applyStatus(data) {
    if (!data) return;
    state = data;
    if (lastTapAt === null && data.last_tap) {
      lastTapAt = data.last_tap.at || null;
    }
    updateClinic();
    updateDevice();
    updateLastTap();
  }

  function poll() {
    fetch("/api/public/status", { cache: "no-store" })
      .then(function (r) { if (!r.ok) throw new Error("status"); return r.json(); })
      .then(applyStatus)
      .catch(function () {
        setText("device-state", "Server terputus");
        var dot = $("device-dot");
        if (dot) dot.className = "status-dot off";
      });
  }

  var btnPulang = $("btn-pulang");
  var btnMasuk = $("btn-masuk");
  if (btnPulang) btnPulang.addEventListener("click", function () { setDirection("pulang"); });
  if (btnMasuk) btnMasuk.addEventListener("click", function () { setDirection("masuk"); });

  updateClock();
  poll();
  setInterval(updateClock, 1000);
  setInterval(poll, 5000);
})();
