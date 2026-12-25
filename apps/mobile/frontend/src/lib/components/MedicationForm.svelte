<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { Plus, Trash2, Save, Pill } from '@lucide/svelte';
	import { app } from '#lib/state.svelte.ts';
	import { Service, errMessage, type MedicationView, type ScheduleView, type TimeView, type MedicationInput } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { todayLocal, clockLabel, labelForHour, pad2, scheduleSummary } from '#lib/utils.ts';

	interface Props {
		medication?: MedicationView | null;
		patientId: string;
	}

	let { medication = null, patientId }: Props = $props();

	const patterns = [
		{ key: 'daily', label: 'Harian' },
		{ key: 'interval', label: 'Interval' },
		{ key: 'weekly', label: 'Mingguan' },
		{ key: 'monthly_cycle', label: 'Siklus' },
		{ key: 'prn', label: 'Kebutuhan' }
	];
	const weekdays = [
		{ bit: 1, short: 'Sen', label: 'Senin' },
		{ bit: 2, short: 'Sel', label: 'Selasa' },
		{ bit: 4, short: 'Rab', label: 'Rabu' },
		{ bit: 8, short: 'Kam', label: 'Kamis' },
		{ bit: 16, short: 'Jum', label: 'Jumat' },
		{ bit: 32, short: 'Sab', label: 'Sabtu' },
		{ bit: 64, short: 'Min', label: 'Minggu' }
	];

	function defaultTimes(): TimeView[] {
		return [{ id: '', hour: 8, minute: 0, label: 'morning', weekdays: 0, doseOverride: '', sortOrder: 1 }];
	}

	function initialSchedule(): ScheduleView {
		const s = medication?.schedule;
		if (s) {
			return {
				...s,
				times: (s.times ?? []).map((t) => ({ ...t }))
			};
		}
		return {
			pattern: 'daily',
			scheduleTimezone: app.settings?.timezone ?? 'Asia/Jakarta',
			toleranceMinutes: 30,
			startTime: '08:00',
			timesPerDay: 1,
			intervalHours: 8,
			intervalMinHours: 0,
			daysOfWeek: 127,
			cycleIntakeDays: 21,
			cyclePauseDays: 7,
			cycleAnchor: 'from_start',
			cycleAnchorDom: 1,
			prnMaxPerDay: 3,
			times: defaultTimes()
		};
	}

	let schedule = $state<ScheduleView>(initialSchedule());
	let name = $state(medication?.name ?? '');
	let strengthNote = $state(medication?.strengthNote ?? '');
	let doseValue = $state(medication?.doseValue ?? '1');
	let doseUnit = $state(medication?.doseUnit ?? 'tablet');
	let dosageForm = $state(medication?.dosageForm ?? '');
	let mealRelation = $state(medication?.mealRelation ?? '');
	let startDate = $state(medication?.startDate ?? todayLocal());
	let endDate = $state(medication?.endDate ?? '');
	let mustFinish = $state(medication?.mustFinish ?? false);
	let notes = $state(medication?.notes ?? '');
	let qtyPerDose = $state(medication?.qtyPerDose ?? '1');
	let refillThresholdQty = $state(medication?.refillThresholdQty ?? '');
	let refillReminder = $state(medication?.refillReminder ?? false);
	let notesReminder = $state(medication?.notesReminder ?? '');

	let error = $state('');
	let busy = $state(false);
	let ready = $state(false);

	onMount(() => {
		if (!startDate) startDate = todayLocal();
		ready = true;
	});

	const isPRN = $derived(schedule.pattern === 'prn');
	const isInterval = $derived(schedule.pattern === 'interval');
	const isWeekly = $derived(schedule.pattern === 'weekly');
	const isCycle = $derived(schedule.pattern === 'monthly_cycle');
	const showTimes = $derived(!isPRN);
	const times = $derived(schedule.times ?? []);
	const title = $derived(medication ? 'Ubah obat' : 'Tambah obat');

	function selectPattern(key: string) {
		schedule.pattern = key;
		if (key === 'prn') {
			schedule.times = [];
		} else if (times.length === 0) {
			schedule.times = defaultTimes();
			schedule.startTime = '08:00';
		}
		if (key === 'interval' && times.length > 1) {
			schedule.times = [times[0]!];
		}
		if (key === 'weekly' && schedule.daysOfWeek === 0) schedule.daysOfWeek = 127;
		if (key === 'monthly_cycle' && !schedule.cycleAnchor) schedule.cycleAnchor = 'from_start';
	}

	function toggleWeekday(bit: number) {
		schedule.daysOfWeek = schedule.daysOfWeek & bit ? schedule.daysOfWeek & ~bit : schedule.daysOfWeek | bit;
	}

	function addTime() {
		const candidates: [number, number][] = [
			[8, 0], [12, 0], [17, 0], [20, 0], [6, 0], [22, 0], [10, 0], [14, 0], [16, 0], [19, 0], [21, 0], [23, 0]
		];
		const used = new Set(times.map((t) => `${t.hour}:${t.minute}`));
		const picked = candidates.find(([h, m]) => !used.has(`${h}:${m}`));
		if (!picked) {
			toasts.err('Jam yang tersedia sudah penuh.');
			return;
		}
		schedule.times = [
			...times,
			{ id: '', hour: picked[0], minute: picked[1], label: labelForHour(picked[0]), weekdays: 0, doseOverride: '', sortOrder: times.length + 1 }
		].sort((a, b) => a.hour * 60 + a.minute - (b.hour * 60 + b.minute));
	}

	function removeTime(index: number) {
		if (times.length <= 1) return;
		schedule.times = times.filter((_, i) => i !== index).map((t, i) => ({ ...t, sortOrder: i + 1 }));
	}

	function setTime(t: TimeView, value: string) {
		const [h, m] = value.split(':').map(Number);
		if (!Number.isFinite(h) || !Number.isFinite(m)) return;
		t.hour = h ?? 8;
		t.minute = m ?? 0;
		t.label = labelForHour(t.hour);
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		if (!name.trim()) {
			error = 'Nama obat wajib diisi.';
			return;
		}
		if (isWeekly && schedule.daysOfWeek === 0) {
			error = 'Pilih minimal satu hari untuk jadwal mingguan.';
			return;
		}
		if (isInterval && schedule.intervalHours < 1) {
			error = 'Interval harus minimal 1 jam.';
			return;
		}
		if (showTimes && times.length === 0) {
			error = 'Tambahkan minimal satu jam minum.';
			return;
		}
		busy = true;
		try {
			const sortedTimes = [...times]
				.sort((a, b) => a.hour * 60 + a.minute - (b.hour * 60 + b.minute))
				.map((t, i) => ({ ...t, label: t.label || labelForHour(t.hour), sortOrder: i + 1 }));
			const first = sortedTimes[0];
			const payload: MedicationInput = {
				id: medication?.id ?? '',
				patientId,
				name: name.trim(),
				doseValue: doseValue.trim(),
				doseUnit: doseUnit.trim(),
				strengthNote: strengthNote.trim(),
				route: medication?.route ?? '',
				dosageForm: dosageForm.trim(),
				mealRelation,
				asNeeded: isPRN,
				mustFinish,
				startDate,
				startTime: first ? clockLabel(first.hour, first.minute) : schedule.startTime || '08:00',
				endDate,
				notes: notes.trim(),
				notesReminder: notesReminder.trim(),
				colorTag: medication?.colorTag ?? '',
				qtyPerDose: qtyPerDose.trim() || '1',
				refillThresholdQty: refillThresholdQty.trim(),
				refillReminder,
				active: medication?.active ?? true,
				schedule: {
					...schedule,
					scheduleTimezone: schedule.scheduleTimezone || app.settings?.timezone || 'Asia/Jakarta',
					timesPerDay: isPRN ? 0 : sortedTimes.length,
					startTime: first ? clockLabel(first.hour, first.minute) : '08:00',
					times: sortedTimes
				}
			};
			const saved = await Service.SaveMedication(payload);
			toasts.ok(medication ? 'Perubahan obat disimpan.' : 'Obat ditambahkan.');
			await goto(`/meds/${saved.id}`, { replaceState: true });
		} catch (e) {
			error = errMessage(e);
			toasts.err(error);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>{title} · MedHabit</title></svelte:head>

<section class="stack">
	<form class="form" onsubmit={submit}>
		<div class="field">
			<label class="label" for="med-name">Nama obat</label>
			<input id="med-name" class="input" placeholder="Contoh: Metformin" maxlength="120" bind:value={name} disabled={busy} required />
		</div>

		<div class="field">
			<label class="label" for="med-strength">Kekuatan / keterangan <span class="optional">opsional</span></label>
			<input id="med-strength" class="input" placeholder="Contoh: 500 mg" bind:value={strengthNote} disabled={busy} />
		</div>

		<div class="form-grid-2">
			<div class="field">
				<label class="label" for="med-dose">Dosis</label>
				<input id="med-dose" class="input" inputmode="decimal" placeholder="1" bind:value={doseValue} disabled={busy} required />
			</div>
			<div class="field">
				<label class="label" for="med-unit">Satuan</label>
				<input id="med-unit" class="input" list="dose-units" placeholder="tablet" bind:value={doseUnit} disabled={busy} required />
				<datalist id="dose-units">
					<option value="tablet"></option>
					<option value="kapsul"></option>
					<option value="ml"></option>
					<option value="tetes"></option>
					<option value="sachet"></option>
					<option value="unit"></option>
				</datalist>
			</div>
		</div>

		<div class="field">
			<span class="label">Pola jadwal</span>
			<div class="choice-row">
				{#each patterns as p (p.key)}
					<button
						class="choice-pill"
						type="button"
						aria-pressed={schedule.pattern === p.key}
						onclick={() => selectPattern(p.key)}
						disabled={busy}
					>
						{p.label}
					</button>
				{/each}
			</div>
			<p class="help">{scheduleSummary(schedule.pattern, times)}</p>
		</div>

		{#if isWeekly}
			<div class="field">
				<span class="label">Hari</span>
				<div class="choice-row">
					{#each weekdays as d (d.bit)}
						<button
							class="choice-pill"
							type="button"
							aria-label={d.label}
							aria-pressed={Boolean(schedule.daysOfWeek & d.bit)}
							onclick={() => toggleWeekday(d.bit)}
							disabled={busy}
						>
							{d.short}
						</button>
					{/each}
				</div>
			</div>
		{/if}

		{#if isInterval}
			<div class="field">
				<label class="label" for="med-interval">Tiap berapa jam</label>
				<div class="form-row">
					<div class="field">
						<input id="med-interval" class="input" type="number" min="1" max="168" bind:value={schedule.intervalHours} disabled={busy} />
					</div>
					<p class="help" style="flex:1;padding-bottom:0.65rem">Dihitung dari jam jangkar pertama.</p>
				</div>
			</div>
		{/if}

		{#if isCycle}
			<div class="form-grid-2">
				<div class="field">
					<label class="label" for="med-intake">Hari minum</label>
					<input id="med-intake" class="input" type="number" min="1" max="365" bind:value={schedule.cycleIntakeDays} disabled={busy} />
				</div>
				<div class="field">
					<label class="label" for="med-pause">Hari jeda</label>
					<input id="med-pause" class="input" type="number" min="0" max="365" bind:value={schedule.cyclePauseDays} disabled={busy} />
				</div>
			</div>
			<div class="field">
				<label class="label" for="med-anchor">Mulai siklus dari</label>
				<select id="med-anchor" class="select" bind:value={schedule.cycleAnchor} disabled={busy}>
					<option value="from_start">Tanggal mulai obat</option>
					<option value="dom">Tanggal tertentu tiap bulan</option>
					<option value="end_of_month">Akhir bulan</option>
				</select>
			</div>
			{#if schedule.cycleAnchor === 'dom'}
				<div class="field">
					<label class="label" for="med-dom">Tanggal (1–31)</label>
					<input id="med-dom" class="input" type="number" min="1" max="31" bind:value={schedule.cycleAnchorDom} disabled={busy} />
				</div>
			{/if}
		{/if}

		{#if isPRN}
			<div class="field">
				<label class="label" for="med-prn-max">Batas maksimal per hari <span class="optional">0 = tanpa batas</span></label>
				<input id="med-prn-max" class="input" type="number" min="0" max="24" bind:value={schedule.prnMaxPerDay} disabled={busy} />
			</div>
		{/if}

		{#if showTimes}
			<div class="field">
				<span class="label">{isInterval ? 'Jam jangkar' : 'Jam minum'}</span>
				<div class="schedule-box">
					{#each times as t, i (i)}
						<div class="time-row">
							<input
								class="input"
								type="time"
								aria-label={`Jam minum ${i + 1}`}
								value={clockLabel(t.hour, t.minute)}
								oninput={(e) => setTime(t, e.currentTarget.value)}
								disabled={busy}
							/>
							<span class="time-note">{isInterval ? '' : scheduleSummary(schedule.pattern, [t]).split(' · ')[1] ?? ''}</span>
							{#if times.length > 1 && !isInterval}
								<button
									class="icon-btn"
									type="button"
									aria-label={`Hapus jam ${clockLabel(t.hour, t.minute)}`}
									onclick={() => removeTime(i)}
									disabled={busy}
								>
									<Trash2 size={19} aria-hidden="true" />
								</button>
							{/if}
						</div>
					{/each}
					{#if !isInterval}
						<button class="text-btn" type="button" onclick={addTime} disabled={busy || times.length >= 24}>
							<Plus size={18} aria-hidden="true" /> Tambah jam
						</button>
					{/if}
				</div>
			</div>
		{/if}

		<div class="form-grid-2">
			<div class="field">
				<label class="label" for="med-start">Tanggal mulai</label>
				<input id="med-start" class="input" type="date" bind:value={startDate} disabled={busy} required />
			</div>
			<div class="field">
				<label class="label" for="med-end">Tanggal akhir <span class="optional">opsional</span></label>
				<input id="med-end" class="input" type="date" bind:value={endDate} disabled={busy} />
			</div>
		</div>

		<div class="field">
			<label class="label" for="med-meal">Hubungan dengan makan <span class="optional">opsional</span></label>
			<select id="med-meal" class="select" bind:value={mealRelation} disabled={busy}>
				<option value="">Tidak ditentukan</option>
				<option value="before_meal">Sebelum makan</option>
				<option value="after_meal">Sesudah makan</option>
				<option value="with_meal">Bersama makan</option>
				<option value="not_related">Tidak berkaitan dengan makan</option>
			</select>
		</div>

		<label class="check-row">
			<input type="checkbox" bind:checked={mustFinish} disabled={busy} />
			<span>Habiskan sampai tanggal akhir <span class="help">Jangan berhenti lebih awal kecuali disarankan dokter.</span></span>
		</label>

		<div class="field">
			<label class="label" for="med-notes">Catatan pribadi <span class="optional">opsional</span></label>
			<textarea id="med-notes" class="textarea" rows="2" placeholder="Contoh: minum setelah sarapan" bind:value={notes} disabled={busy}></textarea>
		</div>

		<details class="card card-soft" open={Boolean(medication)}>
			<summary style="font-weight:650;min-height:44px;display:flex;align-items:center;cursor:pointer">Stok & pengaturan lain</summary>
			<div class="stack-sm" style="margin-top:0.7rem">
				<div class="form-grid-2">
					<div class="field">
						<label class="label" for="med-qty">Jumlah per dosis</label>
						<input id="med-qty" class="input" inputmode="decimal" bind:value={qtyPerDose} disabled={busy} />
					</div>
					<div class="field">
						<label class="label" for="med-threshold">Ambang peringatan stok</label>
						<input id="med-threshold" class="input" inputmode="decimal" placeholder="opsional" bind:value={refillThresholdQty} disabled={busy} />
					</div>
				</div>
				<label class="check-row">
					<input type="checkbox" bind:checked={refillReminder} disabled={busy} />
					<span>Ingatkan saat stok menipis</span>
				</label>
				<div class="form-grid-2">
					<div class="field">
						<label class="label" for="med-tolerance">Toleransi terlambat <span class="optional">menit</span></label>
						<input id="med-tolerance" class="input" type="number" min="0" max="120" bind:value={schedule.toleranceMinutes} disabled={busy} />
					</div>
					<div class="field">
						<label class="label" for="med-form">Bentuk obat <span class="optional">opsional</span></label>
						<input id="med-form" class="input" placeholder="tablet, sirup" bind:value={dosageForm} disabled={busy} />
					</div>
				</div>
				<div class="field">
					<label class="label" for="med-reminder-note">Catatan pengingat <span class="optional">opsional</span></label>
					<input id="med-reminder-note" class="input" placeholder="Pesan singkat saat alarm" bind:value={notesReminder} disabled={busy} />
				</div>
			</div>
		</details>

		{#if error}
			<p class="field-error" role="alert">{error}</p>
		{/if}

		<button class="btn btn-primary btn-lg btn-block" type="submit" disabled={busy || !ready}>
			<Save size={20} aria-hidden="true" />
			{busy ? 'Menyimpan…' : medication ? 'Simpan perubahan' : 'Simpan obat'}
		</button>
	</form>
</section>
