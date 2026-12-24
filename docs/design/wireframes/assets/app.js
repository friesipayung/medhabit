/* ============================================================
   MedHabit · Wireframe · app.js
   Helper bersama: state localStorage, data turunan (hari ini,
   statistik), ikon, toast, sheet, appbar, bottom nav, tema.
   Tanpa dependensi eksternal; semua ikon inline (assets/icons.js).
   ============================================================ */
(function () {
  "use strict";

  var SEED = window.MEDHABIT_SEED;
  var ICONS = window.LUCIDE || {};
  var STORE_KEY = "medhabit.wireframe.v1";
  var THEME_KEY = "medhabit.theme";
  var icSeq = 0;
  var sheetSeq = 0;
  var state = null;

  /* ---------------- Util ---------------- */
  function icon(name, cls) {
    var body = ICONS[name] || ICONS.circle || "";
    return '<svg class="' + (cls || "ic") + '" viewBox="0 0 24 24" fill="none" stroke="currentColor" ' +
      'stroke-width="2" stroke-linecap="round" stroke-linejoin="round" aria-hidden="true">' + body + "</svg>";
  }

  function esc(s) {
    if (s === null || s === undefined) return "";
    return String(s).replace(/[&<>"']/g, function (c) {
      return { "&": "&amp;", "<": "&lt;", ">": "&gt;", '"': "&quot;", "'": "&#39;" }[c];
    });
  }

  function brandMark() {
    return '<img class="logo-img" src="assets/logo.svg" width="64" height="36" alt="" aria-hidden="true">';
  }

  function copyText(text) {
    if (navigator.clipboard && navigator.clipboard.writeText) return navigator.clipboard.writeText(text);
    return new Promise(function (resolve, reject) {
      try {
        var area = document.createElement("textarea");
        area.value = text;
        area.setAttribute("readonly", "");
        area.style.position = "fixed";
        area.style.opacity = "0";
        document.body.appendChild(area);
        area.select();
        var ok = document.execCommand("copy");
        document.body.removeChild(area);
        if (ok) resolve(); else reject(new Error("copy failed"));
      } catch (err) { reject(err); }
    });
  }

  function hydrateIcons(root) {
    (root || document).querySelectorAll("[data-ic]").forEach(function (el) {
      el.innerHTML = icon(el.getAttribute("data-ic"));
    });
  }

  function timeToMin(t) {
    var p = String(t || "00:00").split(":");
    return (parseInt(p[0], 10) || 0) * 60 + (parseInt(p[1], 10) || 0);
  }

  function pad2(n) { return String(n).padStart(2, "0"); }

  function addDays(iso, delta) {
    var d = new Date(iso + "T00:00:00Z");
    d.setUTCDate(d.getUTCDate() + delta);
    return d.getUTCFullYear() + "-" + pad2(d.getUTCMonth() + 1) + "-" + pad2(d.getUTCDate());
  }

  function isInRange(date, start, end) {
    return date >= start && date <= end;
  }

  function dateObj(iso) { return new Date(iso + "T00:00:00Z"); }

  function shortMonth(iso) {
    return new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "short", timeZone: "UTC" })
      .format(dateObj(iso)).replace(".", "");
  }

  function rangeLabel(start, end) {
    if (!start || !end) return "";
    if (start === end) {
      return new Intl.DateTimeFormat("id-ID", { day: "numeric", month: "long", year: "numeric", timeZone: "UTC" })
        .format(dateObj(start));
    }
    var sy = dateObj(start).getUTCFullYear();
    var ey = dateObj(end).getUTCFullYear();
    var left = new Intl.DateTimeFormat("id-ID", {
      day: "numeric", month: "short", year: sy === ey ? undefined : "numeric", timeZone: "UTC"
    }).format(dateObj(start)).replace(".", "");
    var right = new Intl.DateTimeFormat("id-ID", {
      day: "numeric", month: "short", year: "numeric", timeZone: "UTC"
    }).format(dateObj(end)).replace(".", "");
    return left + " – " + right;
  }

  function formatLongDate(iso) {
    return new Intl.DateTimeFormat("id-ID", {
      weekday: "long", day: "numeric", month: "long", year: "numeric", timeZone: "UTC"
    }).format(dateObj(iso));
  }

  function formatDateShort(iso) {
    return new Intl.DateTimeFormat("id-ID", {
      day: "numeric", month: "short", year: "numeric", timeZone: "UTC"
    }).format(dateObj(iso)).replace(".", "");
  }

  function dayNum(iso) { return String(dateObj(iso).getUTCDate()); }

  function firstName(name) { return String(name || "").trim().split(/\s+/)[0] || ""; }

  function initials(name) {
    var parts = String(name || "").trim().split(/\s+/).filter(Boolean);
    if (!parts.length) return "?";
    if (parts.length === 1) return parts[0].slice(0, 1).toUpperCase();
    return (parts[0][0] + parts[parts.length - 1][0]).toUpperCase();
  }

  function relationLabel(rel) {
    return ({
      self: "Saya", parent: "Orang tua", child: "Anak", spouse: "Suami/Istri",
      sibling: "Saudara", friend: "Teman", cadre: "Kader", other: "Lainnya"
    })[rel] || "Lainnya";
  }

  function caregiverRelation(patient) {
    if (!patient || patient.is_self || patient.relation === "self") return "Saya";
    return ({
      parent: "Anak", child: "Orang tua", spouse: "Suami/Istri",
      sibling: "Saudara", friend: "Teman", cadre: "Kader", other: "Lainnya"
    })[patient.relation] || "Pendamping";
  }

  function roleLabel(role) {
    return ({ viewer: "Hanya melihat", helper: "Bantu catat minum", manager: "Kelola jadwal obat" })[role] || role;
  }

  function roleDesc(role) {
    return ({
      viewer: "Bisa melihat jadwal, riwayat, dan catatan. Tidak bisa mencatat atau mengubah apa pun.",
      helper: "Boleh mencatat minum dan menambah catatan keluhan. Tidak bisa mengubah jadwal atau obat.",
      manager: "Boleh mengubah jadwal, stok, dan obat. Tetap tidak bisa melihat catatan pribadi obat."
    })[role] || "";
  }

  function kindLabel(kind) {
    return ({ symptom: "Keluhan", side_effect: "Efek samping", question: "Pertanyaan", other: "Lainnya" })[kind] || "Lainnya";
  }

  function kindTone(kind) {
    return ({ symptom: "kind-err", side_effect: "kind-warn", question: "kind-info", other: "kind-muted" })[kind] || "kind-muted";
  }

  function kindIcon(kind) {
    return ({ symptom: "activity", side_effect: "alert", question: "circle-help", other: "square-pen" })[kind] || "square-pen";
  }

  function sexLabel(sex) {
    return ({ female: "Perempuan", male: "Laki-laki", unknown: "Tidak disebut" })[sex] || "Tidak disebut";
  }

  function ageOf(patient) {
    if (!patient || !patient.birth_date) return null;
    var b = dateObj(patient.birth_date);
    var t = dateObj(SEED.TODAY);
    var age = t.getUTCFullYear() - b.getUTCFullYear();
    var m = t.getUTCMonth() - b.getUTCMonth();
    if (m < 0 || (m === 0 && t.getUTCDate() < b.getUTCDate())) age--;
    return age;
  }

  function initialsFor(patient) { return initials(patient.name); }

  function nowIsoTime() { return SEED.TODAY + "T" + SEED.NOW + ":00+07:00"; }

  /* ---------------- State ---------------- */
  function freshState() { return SEED.seed(); }

  function normalize(s) {
    if (!s || s.version !== 1) return freshState();
    s.settings = s.settings || {};
    s.sync = s.sync || { pending: 0, last_sync: null, state: "offline" };
    s.snoozes = s.snoozes || {};
    s.links = s.links || [];
    s.incoming = s.incoming || [];
    s.incomingInvites = s.incomingInvites || [];
    s.notes = s.notes || [];
    s.logs = s.logs || [];
    s.history = s.history || [];
    return s;
  }

  function loadState() {
    try {
      var raw = localStorage.getItem(STORE_KEY);
      if (raw) return normalize(JSON.parse(raw));
    } catch (e) { /* abaikan */ }
    var seeded = freshState();
    try { localStorage.setItem(STORE_KEY, JSON.stringify(seeded)); } catch (e) {}
    return seeded;
  }

  function saveState() {
    try { localStorage.setItem(STORE_KEY, JSON.stringify(state)); } catch (e) {}
  }

  function resetState() {
    try { localStorage.removeItem(STORE_KEY); } catch (e) {}
    state = freshState();
    saveState();
  }

  function emit() {
    document.dispatchEvent(new CustomEvent("mhb:change"));
  }

  function onChange(fn) { document.addEventListener("mhb:change", fn); }

  function allPatients() { return state.patients || []; }

  function getPatient(id) {
    return (state.patients || []).find(function (p) { return p.id === id; }) || null;
  }

  function activePatient() {
    var id = state.session && state.session.active_patient_id;
    return getPatient(id) || getPatient("p-sari") || state.patients[0];
  }

  function setActivePatient(id) {
    var p = getPatient(id);
    if (!p) return false;
    state.session.active_patient_id = id;
    saveState();
    updateAppbarPatient();
    emit();
    return true;
  }

  function accountFirstName() { return firstName(state.session.account_name || "Sari"); }

  function authorLabel(patient) {
    var rel = caregiverRelation(patient);
    return patient.is_self || rel === "Saya" ? accountFirstName() + " · Saya" : accountFirstName() + " · " + rel;
  }

  function recordedByLabel(patient) {
    var rel = caregiverRelation(patient);
    return patient.is_self || rel === "Saya" ? null : accountFirstName() + " (" + rel + ")";
  }

  /* ---------------- Tema & teks ---------------- */
  function currentTheme() {
    try {
      var t = localStorage.getItem(THEME_KEY);
      if (t === "dark" || t === "light") return t;
    } catch (e) {}
    return (state && state.settings && state.settings.theme) || "light";
  }

  function applyThemeUI() {
    var t = currentTheme();
    document.querySelectorAll("[data-theme-knob]").forEach(function (k) {
      k.innerHTML = icon(t === "light" ? "moon" : "sun");
    });
    document.querySelectorAll("[data-theme-toggle]").forEach(function (b) {
      var label = t === "light" ? "Gunakan tema gelap" : "Gunakan tema terang";
      b.setAttribute("aria-label", label);
      b.setAttribute("title", label);
    });
  }

  function setTheme(t) {
    if (t !== "dark" && t !== "light") t = "light";
    var root = document.documentElement;
    root.dataset.theme = t;
    root.classList.toggle("dark", t === "dark");
    try { localStorage.setItem(THEME_KEY, t); } catch (e) {}
    if (state) {
      state.settings = state.settings || {};
      state.settings.theme = t;
      saveState();
    }
    applyThemeUI();
  }

  function toggleTheme() { setTheme(currentTheme() === "light" ? "dark" : "light"); }

  function applyTextUI() {
    var large = !!(state && state.settings && state.settings.text_large);
    var root = document.documentElement;
    if (large) root.dataset.text = "large"; else root.removeAttribute("data-text");
  }

  function setTextLarge(value) {
    state.settings.text_large = !!value;
    saveState();
    applyTextUI();
    emit();
  }

  /* ---------------- Toast ---------------- */
  function toast(kind, title, body) {
    var box = document.querySelector(".toasts");
    if (!box) {
      box = document.createElement("div");
      box.className = "toasts";
      box.setAttribute("aria-live", "polite");
      document.body.appendChild(box);
    }
    if (!box.getAttribute("aria-live")) box.setAttribute("aria-live", "polite");
    var el = document.createElement("div");
    el.className = "toast " + (kind || "info");
    el.setAttribute("role", "status");
    var ic = { ok: "check", warn: "alert", err: "alert", info: "info" }[kind] || "info";
    el.innerHTML = icon(ic) + "<div class='grow'><b>" + esc(title || "") + "</b>" +
      (body ? "<span>" + esc(body) + "</span>" : "") + "</div>";
    box.appendChild(el);
    var kill = function () {
      if (!el.parentNode) return;
      el.style.opacity = "0";
      el.style.transform = "translateY(0.25rem)";
      setTimeout(function () { if (el.parentNode) el.parentNode.removeChild(el); }, 180);
    };
    setTimeout(kill, kind === "err" ? 5200 : 3800);
    return el;
  }

  function demo(label) {
    toast("info", "Di perangkat", (label ? label + ": " : "") +
      "aksi ini disimulasikan. Wireframe belum terhubung ke aplikasi nyata.");
  }

  /* ---------------- Sheet ---------------- */
  function hydrate(root) { hydrateIcons(root); }

  function sheet(opts) {
    var id = "sheet-title-" + (++sheetSeq);
    var last = document.activeElement;
    var backdrop = document.createElement("div");
    backdrop.className = "sheet-backdrop";
    backdrop.innerHTML =
      '<div class="sheet" role="dialog" aria-modal="true" aria-labelledby="' + id + '" tabindex="-1">' +
        '<div class="sheet-handle"></div>' +
        '<div class="sheet-head"><div class="grow"><div class="sheet-title" id="' + id + '">' + esc(opts.title || "") + '</div>' +
        (opts.sub ? '<div class="sheet-sub">' + esc(opts.sub) + "</div>" : "") +
        '</div><button class="icon-btn sheet-close" type="button" aria-label="Tutup">' + icon("x") + "</button></div>" +
        '<div class="sheet-body">' + (opts.body || "") + "</div>" +
        (opts.actions ? '<div class="sheet-actions">' + opts.actions + "</div>" : "") +
      "</div>";
    document.body.appendChild(backdrop);
    document.body.classList.add("sheet-open");
    hydrateIcons(backdrop);

    var el = backdrop.querySelector(".sheet");
    var closer = function () {
      if (!backdrop.parentNode) return;
      backdrop.parentNode.removeChild(backdrop);
      document.removeEventListener("keydown", onKey);
      if (!document.querySelector(".sheet-backdrop")) document.body.classList.remove("sheet-open");
      if (last && last.focus) { try { last.focus(); } catch (e) {} }
    };
    var onKey = function (e) {
      if (e.key === "Escape") { e.preventDefault(); closer(); return; }
      if (e.key !== "Tab") return;
      var nodes = Array.prototype.slice.call(el.querySelectorAll(
        'a[href], button:not([disabled]), input:not([disabled]):not([type="hidden"]), select:not([disabled]), textarea:not([disabled]), [tabindex]:not([tabindex="-1"])'
      )).filter(function (n) { return n.offsetParent !== null; });
      if (!nodes.length) { e.preventDefault(); el.focus(); return; }
      var first = nodes[0], lastNode = nodes[nodes.length - 1];
      if (e.shiftKey && (document.activeElement === first || !el.contains(document.activeElement))) {
        e.preventDefault(); lastNode.focus();
      } else if (!e.shiftKey && (document.activeElement === lastNode || !el.contains(document.activeElement))) {
        e.preventDefault(); first.focus();
      }
    };
    document.addEventListener("keydown", onKey);
    backdrop.addEventListener("click", function (e) { if (e.target === backdrop) closer(); });
    var closeBtn = backdrop.querySelector(".sheet-close");
    if (closeBtn) closeBtn.addEventListener("click", closer);
    if (opts.onMount) opts.onMount(el, closer);
    setTimeout(function () {
      var target = el.querySelector("[data-autofocus]") || el.querySelector(".sheet-body input:not([type=hidden]), .sheet-body textarea, .sheet-body select") || el;
      try { target.focus(); } catch (e) {}
    }, 40);
    return { el: el, body: el.querySelector(".sheet-body"), actions: el.querySelector(".sheet-actions"), close: closer, hydrate: function () { hydrateIcons(el); } };
  }

  function helpBtn(opts) {
    opts = opts || {};
    return '<button type="button" class="info-btn" data-help-title="' + esc(opts.title || "Penjelasan") +
      '" data-help-body="' + esc(opts.body || "") + '" aria-label="' + esc(opts.label || ("Info: " + (opts.title || "penjelasan"))) + '">' +
      icon("info") + '</button>';
  }

  function openHelp(title, body) {
    var paras = String(body || "").split(/\n\s*\n/).filter(function (p) { return p.trim(); });
    var html = paras.map(function (p) {
      return '<p class="help-tip-copy">' + esc(p.trim()).replace(/\n/g, "<br>") + '</p>';
    }).join("");
    return sheet({
      title: title || "Penjelasan",
      body: html,
      actions: '<button class="btn btn-secondary btn-block" type="button" data-close-help>Tutup</button>',
      onMount: function (el, close) {
        var b = el.querySelector("[data-close-help]");
        if (b) b.addEventListener("click", close);
      }
    });
  }

  function confirmSheet(opts, onConfirm) {
    var sh = sheet({
      title: opts.title,
      sub: opts.sub,
      actions: '<button class="btn ' + (opts.danger ? "btn-danger" : "btn-primary") + ' btn-block" type="button" data-confirm>' + esc(opts.confirmText || "Lanjutkan") + '</button>' +
        '<button class="btn btn-secondary btn-block" type="button" data-cancel>' + esc(opts.cancelText || "Batal") + '</button>',
      onMount: function (el, close) {
        el.querySelector("[data-confirm]").addEventListener("click", function () { close(); onConfirm(); });
        el.querySelector("[data-cancel]").addEventListener("click", close);
      }
    });
    return sh;
  }

  function accountSheet(after) {
    return sheet({
      title: "Masuk atau daftar",
      sub: "Akun diperlukan untuk mencadangkan data dan mengundang pendamping. Mencatat obat tetap bisa tanpa akun.",
      body:
        '<div class="notice notice-info"><span class="ic" data-ic="info"></span><div><b>Di aplikasi nyata</b><p>Anda bisa membuat akun dengan email dan kata sandi atau masuk dengan Google. MedHabit tidak meminta NIK atau nomor BPJS.</p></div></div>' +
        '<p class="help">Wireframe ini memakai akun contoh agar Anda bisa melihat mode akun: sinkronisasi, laporan, dan pendamping.</p>',
      actions:
        '<button class="btn btn-primary btn-block" type="button" data-demo-account>Lanjut dengan akun contoh</button>' +
        '<button class="btn btn-secondary btn-block" type="button" data-back>Kembali</button>',
      onMount: function (el, close) {
        el.querySelector("[data-demo-account]").addEventListener("click", function () {
          setMode("account");
          close();
          toast("ok", "Mode akun contoh", "Data disimpan di perangkat ini untuk wireframe.");
          if (after) setTimeout(after, 350);
        });
        el.querySelector("[data-back]").addEventListener("click", close);
      }
    });
  }

  /* ---------------- Appbar / nav ---------------- */
  function patientSub(p) {
    if (!p) return "";
    if (p.is_self || p.relation === "self") return "Profil saya";
    return relationLabel(p.relation);
  }

  function appbar(opts) {
    opts = opts || {};
    var mount = document.getElementById("appbar");
    if (!mount) return;
    var p = activePatient();
    var right = opts.right || "";
    if (opts.back) {
      var sub = opts.sub || (p.name + " · " + (p.is_self ? "Saya" : relationLabel(p.relation)));
      mount.innerHTML =
        '<a class="icon-btn back-btn" href="' + opts.back + '" aria-label="Kembali">' + icon("arrow-left") + "</a>" +
        '<div class="appbar-title-wrap"><div class="appbar-title">' + esc(opts.title || "") + "</div>" +
        '<div class="appbar-sub">' + esc(sub) + "</div></div>" + right;
    } else {
      mount.innerHTML =
        '<a class="logo" href="02-hari-ini.html" aria-label="MedHabit: Hari ini">' + brandMark() + "</a>" +
        '<button class="patient-btn" type="button" data-switch-patient aria-haspopup="dialog"><span class="avatar">' + initials(p.name) + "</span>" +
        '<span class="patient-copy"><b>' + esc(p.name) + "</b><span>" + esc(patientSub(p)) + "</span></span>" + icon("chev-down", "chev") + "</button>" +
        '<a class="icon-btn" href="10-pengaturan.html" aria-label="Pengaturan">' + icon("settings") + "</a>";
    }
    hydrateIcons(mount);
    bindSwitch();
  }

  function updateAppbarPatient() {
    var mount = document.getElementById("appbar");
    if (!mount) return;
    var p = activePatient();
    var btn = mount.querySelector("[data-switch-patient]");
    if (!btn) return;
    btn.querySelector(".avatar").textContent = initials(p.name);
    btn.querySelector(".patient-copy b").textContent = p.name;
    btn.querySelector(".patient-copy span").textContent = patientSub(p);
  }

  function bindSwitch() {
    var btn = document.querySelector("[data-switch-patient]");
    if (btn) btn.addEventListener("click", openPatientSwitch);
  }

  function newId(prefix) {
    return prefix + "-" + Math.random().toString(36).slice(2, 8) + Date.now().toString(36).slice(-3);
  }

  function newCode() {
    var chars = "ABCDEFGHJKLMNPQRSTUVWXYZ23456789";
    var out = "";
    for (var i = 0; i < 8; i++) out += chars[Math.floor(Math.random() * chars.length)];
    return out;
  }

  function openPatientSwitch() {
    var sheetOpts = {
      title: "Pilih profil pasien",
      sub: "Obat, jadwal, dan catatan tiap profil tersimpan terpisah.",
      onMount: function (el, close) {
        el.querySelectorAll("[data-pid]").forEach(function (b) {
          b.addEventListener("click", function () {
            var p = getPatient(b.getAttribute("data-pid"));
            if (!p) return;
            close();
            if (setActivePatient(p.id)) toast("ok", "Profil diganti", p.name + " · " + (p.is_self ? "Saya" : relationLabel(p.relation)));
          });
        });
      }
    };
    var active = activePatient();
    sheetOpts.body = (state.patients || []).map(function (p) {
      return '<button type="button" class="option-row ' + (p.id === active.id ? "active" : "") + '" data-pid="' + p.id + '">' +
        '<span class="avatar">' + initials(p.name) + "</span>" +
        '<span class="opt-copy"><b>' + esc(p.name) + "</b><span>" + esc(p.is_self ? "Profil saya" : relationLabel(p.relation) + " · " + (ageOf(p) !== null ? ageOf(p) + " tahun" : "Profil terkelola")) + "</span></span>" +
        '<span class="ic opt-check" data-ic="check"></span></button>';
    }).join("");
    sheetOpts.actions = '<a class="btn btn-secondary btn-block" href="09-pasien.html">' + icon("users") + " Kelola profil pasien</a>";
    var sh = sheet(sheetOpts);
    hydrateIcons(sh.el);
  }

  function renderNav(active) {
    var mount = document.getElementById("bottomnav");
    if (!mount) return;
    var items = [
      ["today", "02-hari-ini.html", "Hari ini", "home"],
      ["obat", "03-obat.html", "Obat", "pill"],
      ["riwayat", "05-riwayat.html", "Riwayat", "history"],
      ["pendamping", "08-pendamping.html", "Pendamping", "users"]
    ];
    mount.innerHTML = items.map(function (it) {
      var cur = it[0] === active;
      return '<a class="nav-item ' + (cur ? "active" : "") + '" href="' + it[1] + '"' +
        (cur ? ' aria-current="page"' : "") + '><span class="ic" data-ic="' + it[3] + '"></span><span>' + it[2] + "</span></a>";
    }).join("");
    hydrateIcons(mount);
  }

  function dock() {
    if (!document.querySelector(".app") || document.querySelector(".review-dock")) return;
    var file = location.pathname.split("/").pop() || "index.html";
    var div = document.createElement("div");
    div.className = "review-dock";
    div.innerHTML = '<a class="dock-link" href="index.html">' + icon("arrow-left") + " Semua halaman</a>" +
      '<a class="dock-link" href="' + file + '?state=loading">' + icon("clock") + " State memuat</a>" +
      '<a class="dock-link" href="' + file + '?state=error">' + icon("alert") + " State gagal</a>" +
      '<button class="dock-btn" type="button" data-theme-toggle><span data-theme-knob>' + icon(currentTheme() === "light" ? "moon" : "sun") + "</span> Ganti tema</button>";
    document.body.appendChild(div);
    hydrateIcons(div);
    applyThemeUI();
  }

  function renderStatePreview() {
    var mode = new URLSearchParams(location.search).get("state");
    if (mode !== "loading" && mode !== "error") return;
    var page = document.querySelector("main.page");
    if (!page) return;
    var box = document.createElement("section");
    box.className = "state-preview";
    if (mode === "loading") {
      box.setAttribute("aria-label", "Memuat data contoh");
      box.setAttribute("aria-busy", "true");
      box.innerHTML = '<div class="state-panel" role="status"><h2>Memuat data contoh</h2>' +
        '<div class="skeleton-line w-70"></div><div class="skeleton-line"></div><div class="skeleton-line w-45"></div></div>';
    } else {
      box.setAttribute("aria-label", "Gagal memuat data contoh");
      box.innerHTML = '<div class="state-panel" role="alert"><h2>Data belum bisa dimuat</h2>' +
        '<p class="help">Di aplikasi nyata, sambungkan kembali atau coba lagi. Data yang sudah tercatat di perangkat tidak dihapus.</p>' +
        '<div class="state-actions"><a class="btn btn-primary btn-sm" href="' + pageIdWithoutQuery() + '">Coba lagi</a>' +
        '<a class="btn btn-secondary btn-sm" href="index.html">Kembali ke peta</a></div></div>';
    }
    Array.prototype.slice.call(page.children).forEach(function (child) { child.hidden = true; });
    page.prepend(box);
    var retry = box.querySelector("a.btn-primary");
    if (retry) retry.addEventListener("click", function () { location.reload(); });
  }

  function pageIdWithoutQuery() { return location.pathname.split("/").pop() || "index.html"; }

  /* ---------------- Data pasien & obat ---------------- */
  function isSelf() { return !!activePatient().is_self; }

  function scheduledMedsFor(patientId) {
    var today = SEED.TODAY;
    return (state.meds || []).filter(function (m) {
      return m.patient_id === patientId && m.active && !m.as_needed &&
        (!m.start_date || m.start_date <= today) && (!m.end_date || m.end_date >= today);
    }).sort(function (a, b) {
      var at = a.times && a.times[0] ? timeToMin(a.times[0].time) : 99999;
      var bt = b.times && b.times[0] ? timeToMin(b.times[0].time) : 99999;
      return at - bt;
    });
  }

  function prnMedsFor(patientId) {
    var today = SEED.TODAY;
    return (state.meds || []).filter(function (m) {
      return m.patient_id === patientId && m.active && m.as_needed &&
        (!m.start_date || m.start_date <= today) && (!m.end_date || m.end_date >= today);
    });
  }

  function findLog(date, medId, timeId) {
    return (state.logs || []).find(function (l) {
      return l.date === date && l.med_id === medId && (l.time_id || null) === (timeId || null);
    }) || null;
  }

  function todayItems(patientId) {
    var nowMin = timeToMin(SEED.NOW);
    var items = [];
    scheduledMedsFor(patientId).forEach(function (med) {
      (med.times || []).forEach(function (t) {
        var log = findLog(SEED.TODAY, med.id, t.id);
        var status;
        if (log) status = log.status === "pending" ? (timeToMin(t.time) <= nowMin ? "due" : "later") : log.status;
        else status = timeToMin(t.time) <= nowMin ? "due" : "later";
        items.push({
          patient_id: patientId, med: med, time: t,
          time_id: t.id, log: log, status: status,
          scheduled_time: t.time
        });
      });
    });
    return items.sort(function (a, b) { return timeToMin(a.scheduled_time) - timeToMin(b.scheduled_time); });
  }

  function slotKey(slot) { return [SEED.TODAY, slot.med.id, slot.time.id].join("|"); }

  function snoozeCount(slot) { return (state.snoozes && state.snoozes[slotKey(slot)]) || 0; }

  function statusMeta(status) {
    return ({
      taken: { label: "Sudah diminum", icon: "check", cls: "chip-ok", row: "st-taken" },
      late: { label: "Diminum terlambat", icon: "clock", cls: "chip-warn", row: "st-late" },
      missed: { label: "Terlewat", icon: "clock-alert", cls: "chip-err", row: "st-missed" },
      skipped: { label: "Dilewati", icon: "ban", cls: "chip-muted", row: "st-skipped" },
      due: { label: "Waktunya sekarang", icon: "clock", cls: "chip-info", row: "st-pending" },
      later: { label: "Belum waktunya", icon: "clock", cls: "chip-muted", row: "st-pending" }
    })[status] || { label: status, icon: "circle", cls: "chip-muted", row: "st-pending" };
  }

  function slotAction(slot) {
    if (!slot || !slot.med) return;
    if (slot.patient_id) { /* handled per page */ }
  }

  function upsertTodayLog(slot, fields) {
    var existing = findLog(SEED.TODAY, slot.med.id, slot.time.id);
    var p = activePatient();
    var defaultFields = {
      status: fields.status,
      taken_at: fields.taken_at !== undefined ? fields.taken_at : (existing ? existing.taken_at : null),
      reason: fields.reason !== undefined ? fields.reason : (existing ? existing.reason : null),
      source: p.is_self ? "self" : "caregiver",
      recorded_by: recordedByLabel(p),
      recorded_at: fields.status === "taken" || fields.status === "late" ? nowIsoTime() : null
    };
    if (existing) {
      Object.assign(existing, defaultFields);
    } else {
      existing = {
        id: newId("l"), patient_id: p.id, med_id: slot.med.id, time_id: slot.time.id,
        date: SEED.TODAY, scheduled_time: slot.time.time,
        status: fields.status, taken_at: defaultFields.taken_at, reason: defaultFields.reason,
        source: defaultFields.source, recorded_by: defaultFields.recorded_by, recorded_at: defaultFields.recorded_at
      };
      state.logs.push(existing);
    }
    state.sync.pending = (state.sync.pending || 0) + 1;
    saveState();
    return existing;
  }

  function markTaken(slot) {
    var status = timeToMin(SEED.NOW) - timeToMin(slot.time.time) > 60 ? "late" : "taken";
    upsertTodayLog(slot, { status: status, taken_at: SEED.NOW });
    var p = activePatient();
    var lateNote = status === "late" ? "Tercatat, tetapi lewat dari jadwal." : "Dosis sudah tercatat.";
    toast("ok", "Sudah diminum · " + SEED.NOW, slot.med.name + ": " + lateNote);
    emit();
  }

  function markSkipped(slot, reason) {
    upsertTodayLog(slot, { status: "skipped", taken_at: null, reason: reason || "Lainnya" });
    toast("info", "Dilewati", slot.med.name + " ditandai dilewati: " + (reason || "Lainnya") + ".");
    emit();
  }

  function snoozeSlot(slot) {
    var key = slotKey(slot);
    var n = (state.snoozes[key] || 0) + 1;
    if (n > 3) { toast("warn", "Batas tunda habis", "Satu dosis hanya bisa ditunda 3 kali."); return; }
    state.snoozes[key] = n;
    saveState();
    emit();
    toast("info", "Ditunda 10 menit", "Sisa " + (3 - n) + " kali tunda untuk dosis ini.");
  }

  function openSkipSheet(slot, onDone) {
    var reasons = ["Tidak ada obat", "Efek samping", "Disuruh dokter", "Lainnya"];
    var selected = reasons[0];
    var sh = sheet({
      title: "Lewati dosis ini?",
      sub: slot.med.name + " " + slot.med.strength + " · " + slot.time.time + " · " + slot.time.label,
      body: '<div class="choice-row" role="group" aria-label="Alasan melewati">' +
        reasons.map(function (r, i) {
          return '<button type="button" class="choice-pill" data-reason="' + esc(r) + '" aria-pressed="' + (i === 0 ? "true" : "false") + '">' + esc(r) + "</button>";
        }).join("") + "</div>" +
        '<p class="help">Alasan ini ikut tercatat di riwayat dan laporan dokter.</p>',
      actions: '<button type="button" class="btn btn-primary btn-block" data-skip-confirm>Lewati dosis</button>' +
        '<button type="button" class="btn btn-secondary btn-block" data-cancel>Batal</button>',
      onMount: function (el, close) {
        el.querySelectorAll("[data-reason]").forEach(function (b) {
          b.addEventListener("click", function () {
            selected = b.getAttribute("data-reason");
            el.querySelectorAll("[data-reason]").forEach(function (x) { x.setAttribute("aria-pressed", x === b ? "true" : "false"); });
          });
        });
        el.querySelector(".sheet-close").addEventListener("click", close);
        el.querySelector("[data-cancel]").addEventListener("click", close);
        el.querySelector("[data-skip-confirm]").addEventListener("click", function () {
          close();
          markSkipped(slot, selected);
          if (onDone) onDone(selected);
        });
      }
    });
    return sh;
  }

  function prnCount(patientId, medId, date) {
    return (state.logs || []).filter(function (l) {
      return l.patient_id === patientId && l.med_id === medId && l.date === date && l.status === "taken" &&
        (l.prn === true || l.time_id === null);
    }).length;
  }

  function recordPrn(med) {
    var p = activePatient();
    var used = prnCount(p.id, med.id, SEED.TODAY);
    var max = med.prn_max_per_day || 0;
    if (max && used >= max) {
      toast("warn", "Batas pemakaian tercapai", med.name + " maksimal " + max + " kali sehari.");
      return;
    }
    state.logs.push({
      id: newId("l"), patient_id: p.id, med_id: med.id, time_id: null,
      date: SEED.TODAY, scheduled_time: null, status: "taken", taken_at: SEED.NOW,
      source: p.is_self ? "self" : "caregiver", recorded_by: recordedByLabel(p),
      reason: null, prn: true, recorded_at: nowIsoTime()
    });
    state.sync.pending = (state.sync.pending || 0) + 1;
    saveState();
    toast("ok", "Pemakaian tercatat", med.name + " dicatat " + SEED.NOW + ".");
    emit();
  }

  function stockLabel(med) {
    return med.stock + " " + (med.stock_unit || med.dose_unit || "unit");
  }

  function isLowStock(med) { return med.stock <= (med.refill_threshold || 0); }

  /* ---------------- Riwayat / statistik ---------------- */
  function initStats(start, end) {
    return {
      start: start, end: end, due: 0, taken: 0, late: 0, missed: 0, skipped: 0, pending: 0,
      byMed: {}, timeMissed: {}, meds: []
    };
  }

  function addStat(stats, medId, status, time) {
    var b = stats.byMed[medId];
    if (!b) return;
    if (status === "later") return;
    if (status === "pending") status = "due";
    if (status === "due") status = "pending";
    if (["taken", "late", "missed", "skipped", "pending"].indexOf(status) === -1) return;
    stats.due++;
    b.due++;
    if (status === "taken") { stats.taken++; b.taken++; }
    else if (status === "late") { stats.taken++; b.taken++; stats.late++; b.late++; }
    else if (status === "missed") { stats.missed++; b.missed++; stats.timeMissed[time] = (stats.timeMissed[time] || 0) + 1; }
    else if (status === "skipped") { stats.skipped++; b.skipped++; }
    else if (status === "pending") { stats.pending++; b.pending++; }
  }

  function statsFor(patientId, start, end) {
    var stats = initStats(start, end);
    var meds = scheduledMedsFor(patientId);
    stats.meds = meds;
    var byId = {};
    meds.forEach(function (m) {
      byId[m.id] = m;
      stats.byMed[m.id] = { med: m, due: 0, taken: 0, late: 0, missed: 0, skipped: 0, pending: 0 };
    });
    (state.history || []).forEach(function (it) {
      if (it.patient_id !== patientId || !byId[it.med_id]) return;
      if (!isInRange(it.date, start, end)) return;
      addStat(stats, it.med_id, it.status === "taken" ? "taken" : it.status === "late" ? "late" : it.status, it.time);
    });
    if (isInRange(SEED.TODAY, start, end)) {
      todayItems(patientId).forEach(function (slot) {
        addStat(stats, slot.med.id, slot.status, slot.scheduled_time);
      });
    }
    stats.percent = stats.due ? Math.round((stats.taken / stats.due) * 100) : 0;
    stats.prn = prnMedsFor(patientId).map(function (m) {
      var used = 0;
      (state.logs || []).forEach(function (l) {
        if (l.patient_id === patientId && l.med_id === m.id && l.status === "taken" && isInRange(l.date, start, end) && (l.prn || l.time_id === null)) used++;
      });
      return { med: m, used: used };
    });
    stats.archived = (state.meds || []).filter(function (m) {
      return m.patient_id === patientId && !m.active && m.ended_at && isInRange(m.ended_at, start, end);
    });
    return stats;
  }

  function dailySeries(patientId, days) {
    days = days || 7;
    var nowMin = timeToMin(SEED.NOW);
    var out = [];
    for (var i = days - 1; i >= 0; i--) {
      var date = addDays(SEED.TODAY, -i);
      var items = [];
      if (date === SEED.TODAY) {
        todayItems(patientId).forEach(function (slot) {
          if (slot.status === "later") return;
          items.push({ status: slot.status, med_id: slot.med.id });
        });
      } else {
        var meds = scheduledMedsFor(patientId);
        var activeMap = {};
        meds.forEach(function (m) { activeMap[m.id] = true; });
        (state.history || []).forEach(function (it) {
          if (it.patient_id === patientId && it.date === date && activeMap[it.med_id]) items.push(it);
        });
      }
      var due = 0, taken = 0, missed = 0, skipped = 0, pending = 0;
      items.forEach(function (it) {
        if (it.status === "taken" || it.status === "late") { due++; taken++; }
        else if (it.status === "missed") { due++; missed++; }
        else if (it.status === "skipped") { due++; skipped++; }
        else if (it.status === "due" || it.status === "pending") { due++; pending++; }
      });
      out.push({
        date: date, weekday: new Intl.DateTimeFormat("id-ID", { weekday: "short", timeZone: "UTC" }).format(dateObj(date)).replace(".", ""),
        day: dayNum(date), due: due, taken: taken, missed: missed, skipped: skipped, pending: pending,
        pct: due ? Math.round((taken / due) * 100) : null, today: date === SEED.TODAY
      });
    }
    return out;
  }

  function topMissed(stats) {
    var list = Object.keys(stats.byMed).map(function (k) { return stats.byMed[k]; })
      .filter(function (b) { return b.missed > 0; })
      .sort(function (a, b) { return b.missed - a.missed; });
    return list[0] || null;
  }

  function topMissedTime(stats) {
    var keys = Object.keys(stats.timeMissed);
    if (!keys.length) return null;
    keys.sort(function (a, b) { return stats.timeMissed[b] - stats.timeMissed[a]; });
    return { time: keys[0], count: stats.timeMissed[keys[0]] };
  }

  function periodStats(patientId, days) {
    var start = addDays(SEED.TODAY, -(days - 1));
    return statsFor(patientId, start, SEED.TODAY);
  }

  /* ---------------- Laporan ---------------- */
  function reportSummary(stats) {
    return {
      percent: stats.percent,
      taken: stats.taken,
      due: stats.due,
      late: stats.late,
      missedEffective: stats.missed + stats.pending,
      skipped: stats.skipped,
      pending: stats.pending
    };
  }

  function medicationFrequency(med) {
    if (med.as_needed) return "Sesuai kebutuhan";
    if (!med.times || !med.times.length) return "Tidak dijadwalkan";
    if (med.times.length === 1) return "1× sehari";
    return med.times.length + "× sehari";
  }

  function timesText(med) {
    if (med.as_needed || !med.times || !med.times.length) return "Maks " + (med.prn_max_per_day || 0) + "× sehari";
    return med.times.map(function (t) { return t.time; }).join(", ");
  }

  function reportRange(days) {
    return { start: addDays(SEED.TODAY, -(days - 1)), end: SEED.TODAY, days: days };
  }

  function weeklyTrend(patientId, start, end) {
    var out = [];
    var cursor = start;
    while (cursor <= end) {
      var blockEnd = addDays(cursor, 6);
      if (blockEnd > end) blockEnd = end;
      var s = statsFor(patientId, cursor, blockEnd);
      out.push({ start: cursor, end: blockEnd, pct: s.percent, due: s.due, taken: s.taken });
      cursor = addDays(blockEnd, 1);
    }
    return out;
  }

  function reportFileName(patient, end) {
    var safe = String(patient.name || "pasien").trim().replace(/[^A-Za-z0-9]+/g, "-").replace(/^-+|-+$/g, "");
    return "MedHabit-Laporan-" + safe + "-" + end + ".pdf";
  }

  function reportStats(patientId, start, end) { return statsFor(patientId, start, end); }

  /* ---------------- Aksi pengelolaan ---------------- */
  function saveMed(med) {
    var i = state.meds.findIndex(function (x) { return x.id === med.id; });
    if (i >= 0) state.meds[i] = med; else state.meds.push(med);
    state.sync.pending = (state.sync.pending || 0) + 1;
    saveState();
    toast("ok", "Obat tersimpan", med.name + " " + med.strength + " ada di daftar obat.");
    emit();
  }

  function archiveMed(id) {
    var m = state.meds.find(function (x) { return x.id === id; });
    if (!m) return;
    m.active = false;
    m.ended_at = SEED.TODAY;
    m.end_date = SEED.TODAY;
    state.sync.pending = (state.sync.pending || 0) + 1;
    saveState();
    toast("ok", "Obat dihentikan", m.name + " dipindahkan ke tab Dihentikan.");
    emit();
  }

  function restoreMed(id) {
    var m = state.meds.find(function (x) { return x.id === id; });
    if (!m) return;
    m.active = true;
    m.ended_at = null;
    m.end_date = null;
    state.sync.pending = (state.sync.pending || 0) + 1;
    saveState();
    toast("ok", "Obat aktif lagi", m.name + " kembali ke daftar aktif.");
    emit();
  }

  function restockMed(id, qty) {
    var m = state.meds.find(function (x) { return x.id === id; });
    if (!m) return;
    var n = parseInt(qty, 10);
    if (!n || n <= 0) { toast("err", "Jumlah tidak valid", "Isi jumlah stok lebih dari 0."); return false; }
    m.stock += n;
    state.sync.pending = (state.sync.pending || 0) + 1;
    saveState();
    toast("ok", "Stok diperbarui", m.name + " sekarang " + m.stock + " " + (m.stock_unit || "unit") + ".");
    emit();
    return true;
  }

  function savePatient(input) {
    input = input || {};
    if (!input.name || !input.name.trim()) { toast("err", "Nama diperlukan", "Tulis nama orang yang dirawat."); return null; }
    var p = {
      id: newId("p"), name: input.name.trim(), relation: input.relation || "other", is_self: false,
      birth_date: input.birth_date || null, sex: input.sex || "unknown", timezone: input.timezone || "Asia/Jakarta"
    };
    state.patients.push(p);
    state.sync.pending = (state.sync.pending || 0) + 1;
    saveState();
    toast("ok", "Profil ditambahkan", p.name + " sekarang bisa dipilih di header.");
    emit();
    return p;
  }

  function updatePatient(id, fields) {
    var p = getPatient(id);
    if (!p) return false;
    fields = fields || {};
    if (fields.name !== undefined && fields.name.trim()) p.name = fields.name.trim();
    if (fields.relation !== undefined && !p.is_self) p.relation = fields.relation;
    if (fields.birth_date !== undefined) p.birth_date = fields.birth_date || null;
    if (fields.sex !== undefined) p.sex = fields.sex;
    if (fields.timezone !== undefined) p.timezone = fields.timezone;
    saveState();
    toast("ok", "Profil diperbarui", p.name);
    updateAppbarPatient();
    emit();
    return true;
  }

  function archivePatient(id) {
    var p = getPatient(id);
    if (!p) return false;
    if (p.is_self) { toast("warn", "Profil diri tidak bisa diarsipkan", "Profil ini dipakai untuk akun Anda."); return false; }
    state.patients = state.patients.filter(function (x) { return x.id !== id; });
    state.meds = state.meds.filter(function (x) { return x.patient_id !== id; });
    state.logs = state.logs.filter(function (x) { return x.patient_id !== id; });
    state.history = state.history.filter(function (x) { return x.patient_id !== id; });
    state.notes = state.notes.filter(function (x) { return x.patient_id !== id; });
    state.links = state.links.filter(function (x) { return x.patient_id !== id; });
    if (state.session.active_patient_id === id) state.session.active_patient_id = "p-sari";
    state.sync.pending = (state.sync.pending || 0) + 1;
    saveState();
    toast("ok", "Profil diarsipkan", p.name + " dihapus dari daftar profil.");
    updateAppbarPatient();
    emit();
    return true;
  }

  function addNote(input) {
    var p = activePatient();
    var n = {
      id: newId("n"), patient_id: p.id, kind: input.kind || "symptom", date: input.date || SEED.TODAY,
      text: input.text, author: authorLabel(p), createdAt: nowIsoTime()
    };
    state.notes.push(n);
    state.sync.pending = (state.sync.pending || 0) + 1;
    saveState();
    toast("ok", "Catatan disimpan", "Terlihat oleh pendamping berizin dan bisa disertakan di laporan.");
    emit();
    return n;
  }

  function deleteNote(id) {
    state.notes = state.notes.filter(function (n) { return n.id !== id; });
    state.sync.pending = (state.sync.pending || 0) + 1;
    saveState();
    toast("info", "Catatan dihapus", "");
    emit();
  }

  function createInvite(input) {
    var p = activePatient();
    var l = {
      id: newId("link"), patient_id: p.id,
      name: (input.name || "").trim() || "Calon pendamping",
      relation: input.relation || "other", role: input.role || "viewer",
      status: "pending", code: newCode(), invited_at: SEED.TODAY, accepted_at: null
    };
    state.links.push(l);
    state.sync.pending = (state.sync.pending || 0) + 1;
    saveState();
    emit();
    return l;
  }

  function updateLinkRole(id, role) {
    var l = state.links.find(function (x) { return x.id === id; });
    if (!l) return false;
    l.role = role;
    state.sync.pending = (state.sync.pending || 0) + 1;
    saveState();
    toast("ok", "Akses diperbarui", l.name + " sekarang: " + roleLabel(role) + ".");
    emit();
    return true;
  }

  function revokeLink(id) {
    var l = state.links.find(function (x) { return x.id === id; });
    if (!l) return false;
    state.links = state.links.filter(function (x) { return x.id !== id; });
    state.sync.pending = (state.sync.pending || 0) + 1;
    saveState();
    toast("info", "Akses dicabut", l.name + " tidak lagi bisa melihat data pasien.");
    emit();
    return true;
  }

  function acceptIncoming(id) {
    var idx = state.incomingInvites.findIndex(function (x) { return x.id === id; });
    if (idx < 0) return false;
    var inv = state.incomingInvites.splice(idx, 1)[0];
    state.incoming.push({
      id: newId("inc"), patient_id: inv.patient_id, name: inv.name, relation: inv.relation,
      owner_name: inv.owner_name, owner_relation: inv.owner_relation, role: inv.role,
      status: "accepted", today_taken: 0, today_total: 2, missed_7: 0,
      med_names: ["Menunggu data pasien"], accepted_at: SEED.TODAY
    });
    state.sync.pending = (state.sync.pending || 0) + 1;
    saveState();
    toast("ok", "Undangan diterima", inv.name + " sekarang ada di daftar pasien yang Anda dampingi.");
    emit();
    return true;
  }

  function declineIncoming(id) {
    var idx = state.incomingInvites.findIndex(function (x) { return x.id === id; });
    if (idx < 0) return false;
    var inv = state.incomingInvites.splice(idx, 1)[0];
    saveState();
    toast("info", "Undangan ditolak", inv.name + " tidak ditambahkan.");
    emit();
    return true;
  }

  function setMode(mode) {
    state.session.mode = (mode === "account") ? "account" : "local";
    if (state.session.mode === "account") {
      state.session.account_name = state.session.account_name || "Sari Wulandari";
      state.session.account_email = state.session.account_email || "sari@example.com";
    }
    saveState();
  }

  function syncNow() {
    if (state.session.mode !== "account") {
      toast("info", "Mode lokal", "Masuk ke akun untuk mencadangkan data dan mengundang pendamping.");
      return false;
    }
    state.sync.pending = 0;
    state.sync.state = "online";
    state.sync.last_sync = nowIsoTime();
    saveState();
    toast("ok", "Tersinkron", "Semua perubahan sudah dikirim ke akun.");
    emit();
    return true;
  }

  function verifyInviteCode(code) {
    var c = String(code || "").trim().toUpperCase().replace(/[^A-Z0-9]/g, "");
    var inv = (state.incomingInvites || []).find(function (x) { return x.code === c; });
    return inv ? { found: true, invite: inv } : { found: false };
  }

  /* ---------------- Init global ---------------- */
  function init() {
    state = loadState();
    var savedTheme = null;
    try { savedTheme = localStorage.getItem(THEME_KEY); } catch (e) {}
    var t = savedTheme || (state.settings && state.settings.theme) || "light";
    var root = document.documentElement;
    root.dataset.theme = t;
    root.classList.toggle("dark", t === "dark");
    try { localStorage.setItem(THEME_KEY, t); } catch (e) {}
    state.settings.theme = t;
    applyTextUI();
    hydrateIcons(document);
    dock();
    applyThemeUI();

    document.addEventListener("click", function (e) {
      var tt = e.target.closest ? e.target.closest("[data-theme-toggle]") : null;
      if (tt) { e.preventDefault(); toggleTheme(); return; }
      var hb = e.target.closest ? e.target.closest(".info-btn") : null;
      if (hb) {
        e.preventDefault();
        openHelp(hb.getAttribute("data-help-title"), hb.getAttribute("data-help-body"));
      }
    });
    if (document.readyState === "complete") setTimeout(renderStatePreview, 0);
    else window.addEventListener("load", function () { setTimeout(renderStatePreview, 0); });
  }

  window.MHB = {
    get state() { return state; },
    get today() { return SEED.TODAY; },
    get now() { return SEED.NOW; },
    get seed() { return SEED; },
    icon: icon,
    esc: esc,
    hydrate: hydrate,
    hydrateIcons: hydrateIcons,
    toast: toast,
    demo: demo,
    sheet: sheet,
    confirmSheet: confirmSheet,
    accountSheet: accountSheet,
    helpBtn: helpBtn,
    openHelp: openHelp,
    copyText: copyText,
    brandMark: brandMark,
    renderStatePreview: renderStatePreview,
    resetState: resetState,
    onChange: onChange,
    emit: emit,
    saveState: saveState,
    appbar: appbar,
    updateAppbarPatient: updateAppbarPatient,
    renderNav: renderNav,
    openPatientSwitch: openPatientSwitch,
    theme: { get: currentTheme, set: setTheme, toggle: toggleTheme },
    setTheme: setTheme,
    toggleTheme: toggleTheme,
    setTextLarge: setTextLarge,
    activePatient: activePatient,
    getPatient: getPatient,
    allPatients: allPatients,
    setActivePatient: setActivePatient,
    patientSub: patientSub,
    initials: initials,
    relationLabel: relationLabel,
    caregiverRelation: caregiverRelation,
    roleLabel: roleLabel,
    roleDesc: roleDesc,
    kindLabel: kindLabel,
    kindTone: kindTone,
    kindIcon: kindIcon,
    sexLabel: sexLabel,
    ageOf: ageOf,
    authorLabel: authorLabel,
    recordedByLabel: recordedByLabel,
    timeToMin: timeToMin,
    addDays: addDays,
    isInRange: isInRange,
    rangeLabel: rangeLabel,
    formatLongDate: formatLongDate,
    formatDateShort: formatDateShort,
    dayNum: dayNum,
    shortMonth: shortMonth,
    isSelf: isSelf,
    scheduledMedsFor: scheduledMedsFor,
    prnMedsFor: prnMedsFor,
    todayItems: todayItems,
    findLog: findLog,
    statusMeta: statusMeta,
    snoozeCount: snoozeCount,
    slotKey: slotKey,
    markTaken: markTaken,
    markSkipped: markSkipped,
    snoozeSlot: snoozeSlot,
    openSkipSheet: openSkipSheet,
    prnCount: prnCount,
    recordPrn: recordPrn,
    stockLabel: stockLabel,
    isLowStock: isLowStock,
    statsFor: statsFor,
    dailySeries: dailySeries,
    periodStats: periodStats,
    topMissed: topMissed,
    topMissedTime: topMissedTime,
    reportSummary: reportSummary,
    medicationFrequency: medicationFrequency,
    timesText: timesText,
    reportRange: reportRange,
    weeklyTrend: weeklyTrend,
    reportFileName: reportFileName,
    reportStats: reportStats,
    saveMed: saveMed,
    archiveMed: archiveMed,
    restoreMed: restoreMed,
    restockMed: restockMed,
    savePatient: savePatient,
    updatePatient: updatePatient,
    archivePatient: archivePatient,
    addNote: addNote,
    deleteNote: deleteNote,
    createInvite: createInvite,
    updateLinkRole: updateLinkRole,
    revokeLink: revokeLink,
    acceptIncoming: acceptIncoming,
    declineIncoming: declineIncoming,
    verifyInviteCode: verifyInviteCode,
    setMode: setMode,
    syncNow: syncNow,
    newId: newId,
    newCode: newCode
  };

  init();
})();
