// Vanilla JS kecil: konfirmasi hapus, toggle password, auto-fill UID via SSE.
(function () {
  "use strict";

  // Konfirmasi form destruktif (termasuk form hasil polling).
  document.addEventListener("submit", function (e) {
    var form = e.target.closest("form[data-confirm]");
    if (form && !window.confirm(form.dataset.confirm)) e.preventDefault();
  });

  // Tampilkan/sembunyikan password di halaman login.
  var toggle = document.getElementById("toggle-pass");
  if (toggle) {
    var pass = document.getElementById("password");
    toggle.addEventListener("click", function () {
      var show = pass.type === "password";
      pass.type = show ? "text" : "password";
      toggle.textContent = show ? "Sembunyi" : "Lihat";
    });
  }

  // Toggle password generik (halaman Akun & Keamanan).
  document.querySelectorAll("[data-toggle-pass]").forEach(function (btn) {
    btn.addEventListener("click", function () {
      var target = document.getElementById(btn.dataset.togglePass);
      if (!target) return;
      var show = target.type === "password";
      target.type = show ? "text" : "password";
      btn.textContent = show ? "Sembunyi" : "Lihat";
    });
  });

  // Sidebar mobile.
  var sidebar = document.getElementById("sidebar");
  var overlay = document.getElementById("sidebar-overlay");
  var openBtn = document.getElementById("sidebar-toggle");
  var closeBtn = document.getElementById("sidebar-close");
  function setSidebar(open) {
    if (!sidebar) return;
    sidebar.classList.toggle("open", open);
    if (overlay) overlay.classList.toggle("open", open);
    if (openBtn) openBtn.setAttribute("aria-expanded", open ? "true" : "false");
    document.body.classList.toggle("sidebar-open", open);
  }
  if (openBtn) openBtn.addEventListener("click", function () { setSidebar(true); });
  if (closeBtn) closeBtn.addEventListener("click", function () { setSidebar(false); });
  if (overlay) overlay.addEventListener("click", function () { setSidebar(false); });
  document.addEventListener("keydown", function (e) {
    if (e.key === "Escape") setSidebar(false);
  });

  // Sembunyikan input jam saat status manual (sakit/izin/cuti).
  var status = document.getElementById("status");
  var timeFields = document.getElementById("time-fields");
  function syncTimeFields() {
    if (!status || !timeFields) return;
    var manual = status.value !== "hadir";
    timeFields.style.display = manual ? "none" : "";
    timeFields.querySelectorAll("input").forEach(function (i) {
      i.disabled = manual;
    });
  }
  if (status) {
    status.addEventListener("change", syncTimeFields);
    syncTimeFields();
  }

  // Tombol "Isi ke form" pada kartu pending (delegasi: markup bisa diganti polling).
  document.addEventListener("click", function (e) {
    var btn = e.target.closest("[data-fill-uid]");
    if (btn) fillUID(btn.dataset.fillUid);
  });

  function fillUID(uid) {
    var inputs = Array.prototype.slice.call(document.querySelectorAll("[data-uid]"));
    var legacy = document.getElementById("uid");
    if (inputs.length === 0 && legacy) inputs = [legacy];
    if (inputs.length === 0) return;

    inputs.forEach(function (input) {
      input.value = uid;
      input.classList.add("pulse");
      setTimeout(function () { input.classList.remove("pulse"); }, 1300);
    });
    var hint = document.getElementById("uid-hint");
    if (hint) hint.textContent = "UID " + uid + " terisi otomatis. Lengkapi form lalu simpan.";
    var nama = document.getElementById("nama") || document.getElementById("new-name");
    if (nama) nama.focus();
  }

  // Dashboard live: reload ter-debounce saat tap/register/device berubah.
  if (document.getElementById("dashboard-live")) {
    try {
      var live = new EventSource("/api/events");
      var reloadTimer = null;
      ["tap", "register", "device"].forEach(function (name) {
        live.addEventListener(name, function () {
          if (reloadTimer) clearTimeout(reloadTimer);
          reloadTimer = setTimeout(function () { window.location.reload(); }, 450);
        });
      });
      live.addEventListener("hello", function () {
        document.body.classList.add("live-connected");
      });
    } catch (_) { /* biarkan dashboard tetap berfungsi tanpa SSE */ }
  }

  // Polling ringan untuk blok data yang berubah sendiri (kartu pending ENROLL).
  // Hanya innerHTML region yang diganti, isian form di luar region tidak terganggu.
  document.querySelectorAll("[data-live-src]").forEach(function (el) {
    var every = parseInt(el.dataset.liveEvery, 10) || 5000;
    var busy = false;
    setInterval(function () {
      if (document.hidden || busy || el.contains(document.activeElement)) return;
      busy = true;
      fetch(el.dataset.liveSrc, { headers: { "X-Requested-With": "poll" } })
        .then(function (res) { return res.ok ? res.text() : ""; })
        .then(function (html) {
          if (html && html.trim() !== el.innerHTML.trim()) el.innerHTML = html;
        })
        .catch(function () { /* jaringan putus: coba lagi interval berikutnya */ })
        .then(function () { busy = false; });
    }, every);
  });

  // SSE mode register: UID baru langsung masuk ke form admin.
  // Jangan ganggu form edit: hidden input name="id" berarti sedang mengedit staf lama.
  var editing = document.querySelector('input[name="id"]');
  var registerLive = document.getElementById("cards-live") ||
    (document.getElementById("uid") && !editing);
  if (registerLive) {
    try {
      var es = new EventSource("/api/register/stream");
      es.addEventListener("card", function (ev) {
        try {
          var p = JSON.parse(ev.data);
          fillUID(p.uid);
        } catch (_) { /* abaikan payload rusak */ }
      });
    } catch (_) { /* browser lama tanpa EventSource: form tetap bisa manual */ }
  }
})();
