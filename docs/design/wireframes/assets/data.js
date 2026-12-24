/* ============================================================
   MedHabit · Wireframe · data contoh
   Semua data fiktif. Disimpan di localStorage oleh app.js.
   Tanggal demo dibekukan: Rabu, 23 Desember 2026, 13:05 WIB.
   ============================================================ */
(function () {
  "use strict";

  var TODAY = "2026-12-23";
  var NOW = "13:05";

  function pad2(n) { return String(n).padStart(2, "0"); }

  function isoDaysAgo(n) {
    var d = new Date(Date.UTC(2026, 11, 23));
    d.setUTCDate(d.getUTCDate() - n);
    return d.getUTCFullYear() + "-" + pad2(d.getUTCMonth() + 1) + "-" + pad2(d.getUTCDate());
  }

  function dateObj(iso) { return new Date(iso + "T00:00:00Z"); }

  function longDate(iso) {
    return new Intl.DateTimeFormat("id-ID", {
      weekday: "long", day: "numeric", month: "long", year: "numeric", timeZone: "UTC"
    }).format(dateObj(iso));
  }

  function shortDate(iso) {
    return new Intl.DateTimeFormat("id-ID", {
      day: "numeric", month: "short", year: "numeric", timeZone: "UTC"
    }).format(dateObj(iso)).replace(".", "");
  }

  function dayMonth(iso) {
    return new Intl.DateTimeFormat("id-ID", {
      day: "numeric", month: "short", timeZone: "UTC"
    }).format(dateObj(iso)).replace(".", "");
  }

  function weekdayShort(iso) {
    return new Intl.DateTimeFormat("id-ID", { weekday: "short", timeZone: "UTC" })
      .format(dateObj(iso)).replace(".", "");
  }

  function rec(med) {
    return {
      med_id: med.id,
      time_id: med.times[0] ? med.times[0].id : null,
      time: med.times[0] ? med.times[0].time : null
    };
  }

  function seedHistory() {
    var items = [];
    var sumarniMeds = ["m-amlod", "m-metf", "m-furo", "m-simva"];
    var sumarniTimes = {
      "m-amlod": "t-amlod-07",
      "m-metf": "t-metf-13",
      "m-furo": "t-furo-09",
      "m-simva": "t-simva-20"
    };
    var sumarniTime = {
      "m-amlod": "07:00",
      "m-metf": "13:00",
      "m-furo": "09:00",
      "m-simva": "20:00"
    };

    for (var k = 29; k >= 1; k--) {
      var date = isoDaysAgo(k);

      sumarniMeds.forEach(function (mid) {
        var taken = true;
        if (k <= 6) {
          if (k === 5 && mid === "m-simva") taken = false;
          if (k === 2 && mid === "m-furo") taken = false;
        } else {
          if (mid === "m-amlod" && k % 13 === 0) taken = false;
          if (mid === "m-metf" && k % 8 === 0) taken = false;
          if (mid === "m-furo" && k % 5 === 0) taken = false;
          if (mid === "m-simva" && k % 4 === 0) taken = false;
        }
        items.push({
          date: date, patient_id: "p-sumarni", med_id: mid,
          time_id: sumarniTimes[mid], time: sumarniTime[mid],
          status: taken ? "taken" : "missed"
        });
      });

      // Sari: vitamin D hampir selalu diminum; sesekali terlewat.
      items.push({
        date: date, patient_id: "p-sari", med_id: "m-vitd",
        time_id: "t-vitd-08", time: "08:00",
        status: (k % 9 === 0) ? "missed" : "taken"
      });

      // Raka: Amoxicillin dimulai 22 Des, 3× sehari.
      if (date >= "2026-12-22") {
        ["07:00", "13:00", "19:00"].forEach(function (t, i) {
          items.push({
            date: date, patient_id: "p-raka", med_id: "m-amox",
            time_id: "t-amox-" + i, time: t, status: "taken"
          });
        });
      }
    }
    return items;
  }

  function seed() {
    return {
      version: 1,
      session: {
        mode: "local",
        account_name: "Sari Wulandari",
        account_email: "sari@example.com",
        active_patient_id: "p-sumarni",
        since: "2026-12-01"
      },
      patients: [
        {
          id: "p-sari", name: "Sari Wulandari", relation: "self", is_self: true,
          birth_date: "1984-03-12", sex: "female", timezone: "Asia/Jakarta"
        },
        {
          id: "p-sumarni", name: "Ibu Sumarni", relation: "parent", is_self: false,
          birth_date: "1954-08-17", sex: "female", timezone: "Asia/Jakarta"
        },
        {
          id: "p-raka", name: "Raka", relation: "child", is_self: false,
          birth_date: "2020-05-02", sex: "male", timezone: "Asia/Jakarta"
        }
      ],
      meds: [
        {
          id: "m-amlod", patient_id: "p-sumarni", name: "Amlodipine", strength: "5 mg",
          dose_amount: 1, dose_unit: "tablet", form: "tablet", color: "teal",
          times: [{ id: "t-amlod-07", time: "07:00", label: "Sesudah sarapan" }],
          as_needed: false, prn_max_per_day: 0, must_finish: false,
          start_date: "2026-11-01", end_date: null, active: true,
          stock: 14, stock_unit: "tablet", refill_threshold: 5,
          private_note: "Sering pusing kalau diminum sebelum sarapan."
        },
        {
          id: "m-furo", patient_id: "p-sumarni", name: "Furosemide", strength: "40 mg",
          dose_amount: 1, dose_unit: "tablet", form: "tablet", color: "blue",
          times: [{ id: "t-furo-09", time: "09:00", label: "Pagi" }],
          as_needed: false, prn_max_per_day: 0, must_finish: false,
          start_date: "2026-11-01", end_date: null, active: true,
          stock: 6, stock_unit: "tablet", refill_threshold: 7,
          private_note: ""
        },
        {
          id: "m-metf", patient_id: "p-sumarni", name: "Metformin", strength: "500 mg",
          dose_amount: 1, dose_unit: "tablet", form: "tablet", color: "green",
          times: [{ id: "t-metf-13", time: "13:00", label: "Sesudah makan siang" }],
          as_needed: false, prn_max_per_day: 0, must_finish: false,
          start_date: "2026-11-01", end_date: null, active: true,
          stock: 8, stock_unit: "tablet", refill_threshold: 5,
          private_note: ""
        },
        {
          id: "m-simva", patient_id: "p-sumarni", name: "Simvastatin", strength: "20 mg",
          dose_amount: 1, dose_unit: "tablet", form: "tablet", color: "amber",
          times: [{ id: "t-simva-20", time: "20:00", label: "Sesudah makan malam" }],
          as_needed: false, prn_max_per_day: 0, must_finish: false,
          start_date: "2026-11-01", end_date: null, active: true,
          stock: 21, stock_unit: "tablet", refill_threshold: 5,
          private_note: ""
        },
        {
          id: "m-para", patient_id: "p-sumarni", name: "Paracetamol", strength: "500 mg",
          dose_amount: 1, dose_unit: "tablet", form: "tablet", color: "violet",
          times: [], as_needed: true, prn_max_per_day: 4, must_finish: false,
          start_date: "2026-11-10", end_date: null, active: true,
          stock: 32, stock_unit: "tablet", refill_threshold: 8,
          private_note: ""
        },
        {
          id: "m-lanso", patient_id: "p-sumarni", name: "Lansoprazole", strength: "30 mg",
          dose_amount: 1, dose_unit: "kapsul", form: "kapsul", color: "amber",
          times: [{ id: "t-lanso-07", time: "07:00", label: "Sebelum makan" }],
          as_needed: false, prn_max_per_day: 0, must_finish: false,
          start_date: "2026-11-02", end_date: "2026-12-10", active: false,
          stock: 0, stock_unit: "kapsul", refill_threshold: 4,
          private_note: "", ended_reason: "Dokter menghentikan setelah keluhan membaik"
        },
        {
          id: "m-vitd", patient_id: "p-sari", name: "Vitamin D3", strength: "1000 IU",
          dose_amount: 1, dose_unit: "kapsul", form: "kapsul", color: "amber",
          times: [{ id: "t-vitd-08", time: "08:00", label: "Sesudah sarapan" }],
          as_needed: false, prn_max_per_day: 0, must_finish: false,
          start_date: "2026-11-01", end_date: null, active: true,
          stock: 20, stock_unit: "kapsul", refill_threshold: 6,
          private_note: ""
        },
        {
          id: "m-amox", patient_id: "p-raka", name: "Amoxicillin", strength: "250 mg",
          dose_amount: 1, dose_unit: "kapsul", form: "kapsul", color: "green",
          times: [
            { id: "t-amox-0", time: "07:00", label: "Sesudah sarapan" },
            { id: "t-amox-1", time: "13:00", label: "Sesudah makan siang" },
            { id: "t-amox-2", time: "19:00", label: "Sesudah makan malam" }
          ],
          as_needed: false, prn_max_per_day: 0, must_finish: true,
          start_date: "2026-12-22", end_date: "2026-12-26", active: true,
          stock: 18, stock_unit: "kapsul", refill_threshold: 4,
          private_note: ""
        }
      ],
      logs: [
        {
          id: "l-sum-amlod", patient_id: "p-sumarni", med_id: "m-amlod",
          time_id: "t-amlod-07", date: TODAY, scheduled_time: "07:00",
          status: "taken", taken_at: "07:10", source: "caregiver", recorded_by: "Sari (Anak)",
          reason: null, recorded_at: "2026-12-23T07:10:00+07:00"
          },
        {
          id: "l-sum-furo", patient_id: "p-sumarni", med_id: "m-furo",
          time_id: "t-furo-09", date: TODAY, scheduled_time: "09:00",
          status: "missed", taken_at: null, source: "self", recorded_by: null,
          reason: null, recorded_at: null
        },
        {
          id: "l-sum-vitd", patient_id: "p-sari", med_id: "m-vitd",
          time_id: "t-vitd-08", date: TODAY, scheduled_time: "08:00",
          status: "taken", taken_at: "08:05", source: "self", recorded_by: null,
          reason: null, recorded_at: "2026-12-23T08:05:00+07:00"
        },
        {
          id: "l-raka-amox-0", patient_id: "p-raka", med_id: "m-amox",
          time_id: "t-amox-0", date: TODAY, scheduled_time: "07:00",
          status: "taken", taken_at: "07:05", source: "caregiver", recorded_by: "Sari (Orang tua)",
          reason: null, recorded_at: "2026-12-23T07:05:00+07:00"
        }
      ],
      history: seedHistory(),
      notes: [
        {
          id: "n-1", patient_id: "p-sumarni", kind: "side_effect", date: "2026-12-22",
          text: "Pusing ringan sekitar 30 menit setelah minum obat pagi. Mau ditanyakan saat kontrol.",
          author: "Sari · Anak", createdAt: "2026-12-22T08:15:00+07:00"
        },
        {
          id: "n-2", patient_id: "p-sumarni", kind: "question", date: "2026-12-20",
          text: "Bolehkah jam obat pagi dimajukan saat hari libur?",
          author: "Sari · Anak", createdAt: "2026-12-20T19:40:00+07:00"
        },
        {
          id: "n-3", patient_id: "p-raka", kind: "symptom", date: "2026-12-22",
          text: "Raka rewel saat diminta minum obat siang; perlu dibujuk sambil makan.",
          author: "Sari · Orang tua", createdAt: "2026-12-22T13:20:00+07:00"
        }
      ],
      links: [
        {
          id: "link-1", patient_id: "p-sumarni", name: "Andi", relation: "Saudara",
          role: "helper", status: "accepted", code: "AGL2N8KD",
          invited_at: "2026-12-10", accepted_at: "2026-12-11"
        },
        {
          id: "link-2", patient_id: "p-sumarni", name: "Dewi", relation: "Kader",
          role: "viewer", status: "accepted", code: "DEW5M2PJ",
          invited_at: "2026-12-12", accepted_at: "2026-12-13"
        },
        {
          id: "link-3", patient_id: "p-sumarni", name: "Rina", relation: "Teman",
          role: "viewer", status: "pending", code: "RIN4T7KP",
          invited_at: "2026-12-21", accepted_at: null
        }
      ],
      incoming: [
        {
          id: "inc-1", patient_id: "ext-hendra", name: "Bapak Hendra", relation: "Orang tua",
          owner_name: "Rina", owner_relation: "Anak", role: "viewer", status: "accepted",
          today_taken: 2, today_total: 3, missed_7: 1,
          med_names: ["Amlodipine 5 mg", "Metformin 500 mg", "Simvastatin 20 mg"],
          accepted_at: "2026-12-08"
        }
      ],
      incomingInvites: [
        {
          id: "in-inv-1", patient_id: "ext-tini", name: "Ibu Tini", relation: "Orang tua",
          owner_name: "Budi", owner_relation: "Anak", role: "helper", status: "pending",
          code: "TINI8H4Q", invited_at: "2026-12-22"
        }
      ],
      settings: {
        text_large: false,
        notif: true,
        exact_alarm: true,
        hide_med_on_lock: false,
        theme: "light"
      },
      sync: {
        pending: 2,
        last_sync: "2026-12-23T12:40:00+07:00",
        state: "offline"
      },
      snoozes: {}
    };
  }

  window.MEDHABIT_SEED = {
    TODAY: TODAY,
    NOW: NOW,
    seed: seed,
    longDate: longDate,
    shortDate: shortDate,
    dayMonth: dayMonth,
    weekdayShort: weekdayShort,
    isoDaysAgo: isoDaysAgo
  };
})();
