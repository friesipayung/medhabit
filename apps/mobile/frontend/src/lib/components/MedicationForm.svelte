<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { Plus, Trash2, Save, Check, ChevronDown, X, Info } from '@lucide/svelte';
	import { app } from '#lib/state.svelte.ts';
	import { Service, errMessage, type MedicationView, type ScheduleView, type TimeView, type MedicationInput } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { todayLocal, clockLabel, labelForHour } from '#lib/utils.ts';
	import { registerBackHandler } from '#lib/back.ts';
	import Time24Input from '#lib/components/Time24Input.svelte';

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
	const unitOptions = [
		{ key: 'tablet', label: 'Tablet', hint: 'Pil atau tablet' },
		{ key: 'kapsul', label: 'Kapsul', hint: 'Kapsul oral' },
		{ key: 'ml', label: 'mL', hint: 'Sirup atau cairan' },
		{ key: 'tetes', label: 'Tetes', hint: 'Obat tetes' },
		{ key: 'sachet', label: 'Sachet', hint: 'Bubuk atau sachet' },
		{ key: 'unit', label: 'Unit', hint: 'Dihitung per unit' }
	];
	const steps = [
		{
			key: 'identity',
			short: 'Nama & dosis',
			title: 'Nama dan dosis obat',
			desc: 'Tulis sesuai resep atau kemasan. Dosis tidak dihitung otomatis dari berat badan atau usia.'
		},
		{
			key: 'rules',
			short: 'Aturan pakai',
			title: 'Aturan pakai',
			desc: 'Pilih pola jadwal yang paling dekat. Jam dan tanggal bisa diubah di langkah berikutnya.'
		},
		{
			key: 'times',
			short: 'Jam minum',
			title: 'Jam minum',
			desc: 'Atur jam dan tanggal terapi. Untuk obat sesuai kebutuhan, tidak ada jam tetap.'
		},
		{
			key: 'stock',
			short: 'Stok',
			title: 'Stok dan catatan',
			desc: 'Isi stok yang Anda punya. Stok berkurang setiap dosis tercatat.'
		}
	];
	const lastStep = steps.length - 1;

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
	let unitSheetOpen = $state(false);
	let customUnit = $state('');
	let dosageForm = $state(medication?.dosageForm ?? '');
	let mealRelation = $state(medication?.mealRelation ?? '');
	let startDate = $state(medication?.startDate ?? todayLocal());
	let endDate = $state(medication?.endDate ?? '');
	let mustFinish = $state(medication?.mustFinish ?? false);
	let notes = $state(medication?.notes ?? '');
	let qtyPerDose = $state(medication?.qtyPerDose ?? '1');
	let initialStock = $state('');
	let refillThresholdQty = $state(medication?.refillThresholdQty ?? '');
	let refillReminder = $state(medication?.refillReminder ?? false);
	let notesReminder = $state(medication?.notesReminder ?? '');

	let step = $state(0);
	let error = $state('');
	let busy = $state(false);
	let ready = $state(false);
	let draftReady = $state(false);
	let draftRestored = $state(false);
	// Lewati penyimpanan pertama setelah mount/reset supaya membuka form
	// tanpa mengubah apa pun tidak meninggalkan draft kosong.
	let skipDraftSave = true;

	const draftKey = `medhabit.medicationDraft.v1:${patientId}:${medication?.id ?? 'new'}`;
	const backPath = $derived(medication ? `/meds/${medication.id}` : '/meds');
	const currentStep = $derived(steps[step] ?? steps[0]!);

	const isPRN = $derived(schedule.pattern === 'prn');
	const isInterval = $derived(schedule.pattern === 'interval');
	const isWeekly = $derived(schedule.pattern === 'weekly');
	const isCycle = $derived(schedule.pattern === 'monthly_cycle');
	const showTimes = $derived(!isPRN);
	const patternHint = $derived(
		isPRN
			? 'Dipakai saat dibutuhkan, tanpa jam tetap.'
			: isInterval
				? `Diminum setiap ${schedule.intervalHours} jam. Jam jangkar diatur di langkah berikutnya.`
				: isWeekly
					? 'Diminum pada hari yang dipilih. Jam diatur di langkah berikutnya.'
					: isCycle
						? `Diminum ${schedule.cycleIntakeDays} hari, lalu jeda ${schedule.cyclePauseDays} hari. Jam diatur di langkah berikutnya.`
						: 'Diminum setiap hari. Jam diatur di langkah berikutnya.'
	);
	const times = $derived(schedule.times ?? []);
	const title = $derived(medication ? 'Ubah obat' : 'Tambah obat');
	const unitOption = $derived(unitOptions.find((u) => u.key === doseUnit.trim().toLowerCase()) ?? null);
	const unitDisplay = $derived(unitOption?.label ?? (doseUnit.trim() || 'Pilih satuan'));

	interface MedicationDraft {
		version: 1;
		step: number;
		name: string;
		strengthNote: string;
		doseValue: string;
		doseUnit: string;
		dosageForm: string;
		mealRelation: string;
		startDate: string;
		endDate: string;
		mustFinish: boolean;
		notes: string;
		qtyPerDose: string;
		initialStock: string;
		refillThresholdQty: string;
		refillReminder: boolean;
		notesReminder: string;
		schedule: ScheduleView;
	}

	function draftSnapshot(): MedicationDraft {
		return {
			version: 1,
			step,
			name,
			strengthNote,
			doseValue,
			doseUnit,
			dosageForm,
			mealRelation,
			startDate,
			endDate,
			mustFinish,
			notes,
			qtyPerDose,
			initialStock,
			refillThresholdQty,
			refillReminder,
			notesReminder,
			schedule: {
				...schedule,
				times: (schedule.times ?? []).map((t) => ({ ...t }))
			}
		};
	}

	function writeDraft(snapshot: MedicationDraft) {
		try {
			localStorage.setItem(draftKey, JSON.stringify(snapshot));
		} catch {
			// Draft tidak wajib; jangan blokir pengisian bila storage penuh.
		}
	}

	function clearDraft() {
		try {
			localStorage.removeItem(draftKey);
		} catch {
			// abaikan
		}
	}

	function loadDraft() {
		try {
			const raw = localStorage.getItem(draftKey);
			if (!raw) return;
			const d = JSON.parse(raw) as Partial<MedicationDraft>;
			if (!d || d.version !== 1) return;
			if (typeof d.name === 'string') name = d.name;
			if (typeof d.strengthNote === 'string') strengthNote = d.strengthNote;
			if (typeof d.doseValue === 'string') doseValue = d.doseValue;
			if (typeof d.doseUnit === 'string') doseUnit = d.doseUnit;
			if (typeof d.dosageForm === 'string') dosageForm = d.dosageForm;
			if (typeof d.mealRelation === 'string') mealRelation = d.mealRelation;
			if (typeof d.startDate === 'string') startDate = d.startDate;
			if (typeof d.endDate === 'string') endDate = d.endDate;
			if (typeof d.mustFinish === 'boolean') mustFinish = d.mustFinish;
			if (typeof d.notes === 'string') notes = d.notes;
			if (typeof d.qtyPerDose === 'string') qtyPerDose = d.qtyPerDose;
			if (typeof d.initialStock === 'string') initialStock = d.initialStock;
			if (typeof d.refillThresholdQty === 'string') refillThresholdQty = d.refillThresholdQty;
			if (typeof d.refillReminder === 'boolean') refillReminder = d.refillReminder;
			if (typeof d.notesReminder === 'string') notesReminder = d.notesReminder;
			if (d.schedule && typeof d.schedule === 'object') {
				const base = initialSchedule();
				const incoming = d.schedule as Partial<ScheduleView>;
				schedule = {
					...base,
					...incoming,
					times: Array.isArray(incoming.times) ? incoming.times.map((t) => ({ ...t })) : base.times
				};
			}
			if (typeof d.step === 'number') {
				step = Math.min(Math.max(Math.trunc(d.step), 0), lastStep);
			}
			draftRestored = true;
		} catch {
			// Draft rusak diabaikan; form mulai dari data awal.
		}
	}

	function resetDraft() {
		schedule = initialSchedule();
		name = medication?.name ?? '';
		strengthNote = medication?.strengthNote ?? '';
		doseValue = medication?.doseValue ?? '1';
		doseUnit = medication?.doseUnit ?? 'tablet';
		dosageForm = medication?.dosageForm ?? '';
		mealRelation = medication?.mealRelation ?? '';
		startDate = medication?.startDate ?? todayLocal();
		endDate = medication?.endDate ?? '';
		mustFinish = medication?.mustFinish ?? false;
		notes = medication?.notes ?? '';
		qtyPerDose = medication?.qtyPerDose ?? '1';
		initialStock = '';
		refillThresholdQty = medication?.refillThresholdQty ?? '';
		refillReminder = medication?.refillReminder ?? false;
		notesReminder = medication?.notesReminder ?? '';
		step = 0;
		error = '';
		unitSheetOpen = false;
		customUnit = '';
		draftRestored = false;
		skipDraftSave = true;
		clearDraft();
	}

	function scrollToTop() {
		if (typeof window !== 'undefined') {
			window.scrollTo({ top: 0, behavior: 'smooth' });
		}
	}

	onMount(() => {
		if (!startDate) startDate = todayLocal();
		loadDraft();
		draftReady = true;
		ready = true;
		const unregister = registerBackHandler(() => {
			if (busy) return true;
			if (unitSheetOpen) {
				closeUnitSheet();
				return true;
			}
			if (step > 0) {
				step -= 1;
				error = '';
				scrollToTop();
				return true;
			}
			void goto(backPath, { replaceState: true });
			return true;
		});
		return unregister;
	});

	$effect(() => {
		if (!draftReady) return;
		const snapshot = draftSnapshot();
		if (skipDraftSave) {
			skipDraftSave = false;
			return;
		}
		writeDraft(snapshot);
	});

	function openUnitSheet() {
		customUnit = unitOption ? '' : doseUnit;
		unitSheetOpen = true;
	}

	function closeUnitSheet() {
		unitSheetOpen = false;
	}

	function chooseUnit(key: string) {
		doseUnit = key;
		unitSheetOpen = false;
	}

	function applyCustomUnit() {
		const value = customUnit.trim();
		if (!value) return;
		doseUnit = value;
		unitSheetOpen = false;
	}

	function onUnitKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape' && unitSheetOpen) closeUnitSheet();
	}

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

	function validateStep(index: number): string {
		if (index === 0) {
			if (!name.trim()) return 'Nama obat wajib diisi.';
			if (!doseValue.trim()) return 'Dosis wajib diisi.';
			if (!doseUnit.trim()) return 'Satuan wajib dipilih.';
		}
		if (index === 1) {
			if (isWeekly && schedule.daysOfWeek === 0) return 'Pilih minimal satu hari untuk jadwal mingguan.';
			if (isInterval && schedule.intervalHours < 1) return 'Interval harus minimal 1 jam.';
			if (isCycle && schedule.cycleIntakeDays < 1) return 'Hari minum minimal 1.';
			if (isCycle && schedule.cyclePauseDays < 0) return 'Hari jeda tidak boleh negatif.';
			if (isCycle && schedule.cycleAnchor === 'dom' && (schedule.cycleAnchorDom < 1 || schedule.cycleAnchorDom > 31)) {
				return 'Tanggal siklus harus 1–31.';
			}
			if (isPRN && schedule.prnMaxPerDay < 0) return 'Batas harian tidak boleh negatif.';
		}
		if (index === 2) {
			if (showTimes && times.length === 0) return 'Tambahkan minimal satu jam minum.';
			if (!startDate) return 'Tanggal mulai wajib diisi.';
			if (endDate && endDate < startDate) return 'Tanggal akhir tidak boleh sebelum tanggal mulai.';
			if (showTimes && (schedule.toleranceMinutes < 0 || schedule.toleranceMinutes > 120)) {
				return 'Toleransi terlambat harus 0–120 menit.';
			}
		}
		if (index === 3) {
			if (!qtyPerDose.trim()) return 'Jumlah per dosis wajib diisi.';
			if (!medication && initialStock.trim()) {
				const amount = Number(initialStock.trim().replace(',', '.'));
				if (!Number.isFinite(amount) || amount < 0) return 'Stok awal harus berupa angka 0 atau lebih.';
			}
		}
		return '';
	}

	function goNext() {
		if (busy) return;
		error = '';
		const message = validateStep(step);
		if (message) {
			error = message;
			toasts.err(message);
			return;
		}
		if (step < lastStep) {
			step += 1;
			scrollToTop();
		} else {
			void saveMedication();
		}
	}

	function goBack() {
		if (busy) return;
		error = '';
		if (step > 0) {
			step -= 1;
			scrollToTop();
			return;
		}
		void goto(backPath, { replaceState: true });
	}

	async function handleSubmit(event: SubmitEvent) {
		event.preventDefault();
		if (busy) return;
		if (step < lastStep) {
			goNext();
			return;
		}
		await saveMedication();
	}

	async function saveMedication() {
		error = '';
		for (let i = 0; i < steps.length; i += 1) {
			const message = validateStep(i);
			if (message) {
				step = i;
				error = message;
				toasts.err(message);
				scrollToTop();
				return;
			}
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
			let stockWarning = '';
			if (!medication) {
				const rawStock = initialStock.trim().replace(',', '.');
				const amount = Number(rawStock);
				if (rawStock && Number.isFinite(amount) && amount > 0) {
					try {
						await Service.AddStock({
							patientId,
							medicationId: saved.id,
							kind: 'restock',
							amount: rawStock,
							reason: 'Stok awal'
						});
					} catch (e) {
						stockWarning = errMessage(e);
					}
				}
			}
			draftReady = false;
			clearDraft();
			if (stockWarning) {
				toasts.ok(medication ? 'Perubahan obat disimpan.' : 'Obat ditambahkan.');
				toasts.err(`Stok awal belum tercatat: ${stockWarning}`);
			} else {
				toasts.ok(medication ? 'Perubahan obat disimpan.' : 'Obat ditambahkan.');
			}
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
<svelte:window onkeydown={onUnitKeydown} />

<section class="stack">
	<form id="medication-form" class="form" onsubmit={handleSubmit}>
		<div class="stepper" aria-label="Langkah pengisian obat">
			{#each steps as s, i (s.key)}
				<div
					class="step-item"
					class:done={i < step}
					class:active={i === step}
					aria-current={i === step ? 'step' : undefined}
				>
					<span class="step-dot">
						{#if i < step}
							<Check size={16} aria-hidden="true" />
						{:else}
							{i + 1}
						{/if}
					</span>
					<span class="step-label">{s.short}</span>
				</div>
			{/each}
		</div>

		{#if draftRestored}
			<div class="notice notice-info draft-notice" role="status">
				<Info size={19} aria-hidden="true" />
				<div class="grow"><p>Draft sebelumnya dipulihkan.</p></div>
				<button class="btn btn-ghost btn-sm" type="button" onclick={resetDraft} disabled={busy}>Mulai baru</button>
			</div>
		{/if}

		{#if step === 0}
			<div class="step-panel">
				<span class="step-count">Langkah {step + 1} dari {steps.length}</span>
				<h2>{currentStep.title}</h2>
				<p class="step-desc">{currentStep.desc}</p>

				<div class="field">
					<label class="label" for="med-name">Nama obat</label>
					<input id="med-name" class="input" placeholder="Contoh: Metformin" maxlength="120" bind:value={name} disabled={busy} required />
				</div>

				<div class="form-grid-2">
					<div class="field">
						<label class="label" for="med-strength">Kekuatan / keterangan <span class="optional">opsional</span></label>
						<input id="med-strength" class="input" placeholder="Contoh: 500 mg" bind:value={strengthNote} disabled={busy} />
					</div>
					<div class="field">
						<label class="label" for="med-form">Bentuk obat <span class="optional">opsional</span></label>
						<input id="med-form" class="input" placeholder="tablet, sirup" bind:value={dosageForm} disabled={busy} />
					</div>
				</div>

				<div class="form-grid-2">
					<div class="field">
						<label class="label" for="med-dose">Dosis</label>
						<input id="med-dose" class="input" inputmode="decimal" placeholder="1" bind:value={doseValue} disabled={busy} required />
					</div>
					<div class="field">
						<span class="label">Satuan</span>
						<button
							id="med-unit"
							class="input unit-trigger"
							type="button"
							aria-haspopup="dialog"
							aria-expanded={unitSheetOpen}
							aria-controls="unit-sheet"
							aria-label={`Satuan: ${unitDisplay}`}
							onclick={openUnitSheet}
							disabled={busy}
						>
							<span class="unit-value">{unitDisplay}</span>
							<ChevronDown size={18} aria-hidden="true" />
						</button>
					</div>
				</div>
			</div>
		{:else if step === 1}
			<div class="step-panel">
				<span class="step-count">Langkah {step + 1} dari {steps.length}</span>
				<h2>{currentStep.title}</h2>
				<p class="step-desc">{currentStep.desc}</p>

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
					<p class="help">{patternHint}</p>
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

				{#if !isPRN}
					<label class="check-row">
						<input type="checkbox" bind:checked={mustFinish} disabled={busy} />
						<span>Habiskan sampai tanggal akhir <span class="help">Jangan berhenti lebih awal kecuali disarankan dokter.</span></span>
					</label>
				{/if}
			</div>
		{:else if step === 2}
			<div class="step-panel">
				<span class="step-count">Langkah {step + 1} dari {steps.length}</span>
				<h2>{currentStep.title}</h2>
				<p class="step-desc">{currentStep.desc}</p>

				{#if showTimes}
					<div class="field">
						<span class="label">{isInterval ? 'Jam jangkar' : 'Jam minum'}</span>
						<div class="schedule-box">
							{#each times as t, i (i)}
								<div class="time-row">
									<Time24Input
										value={clockLabel(t.hour, t.minute)}
										ariaLabel={`Jam minum ${i + 1}`}
										disabled={busy}
										onValueChange={(value) => setTime(t, value)}
									/>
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
				{:else}
					<p class="help">Obat ini dipakai sesuai kebutuhan. Tidak ada jam tetap. Catat saat diminum di layar Hari ini.</p>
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

				{#if showTimes}
					<div class="field">
						<label class="label" for="med-tolerance">Toleransi terlambat <span class="optional">menit</span></label>
						<input id="med-tolerance" class="input" type="number" min="0" max="120" bind:value={schedule.toleranceMinutes} disabled={busy} />
						<p class="help">Dosis yang dicatat setelah batas ini dianggap terlambat.</p>
					</div>
				{/if}
			</div>
		{:else}
			<div class="step-panel">
				<span class="step-count">Langkah {step + 1} dari {steps.length}</span>
				<h2>{currentStep.title}</h2>
				<p class="step-desc">{currentStep.desc}</p>

				{#if !medication}
					<div class="field">
						<label class="label" for="med-initial-stock">Stok awal <span class="optional">opsional</span></label>
						<input
							id="med-initial-stock"
							class="input"
							inputmode="decimal"
							placeholder="0"
							bind:value={initialStock}
							disabled={busy}
						/>
						<p class="help">Jumlah yang ada sekarang dalam {unitDisplay.toLowerCase()}. Kosongkan jika belum punya stok.</p>
					</div>
				{/if}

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

				<div class="field">
					<label class="label" for="med-notes">Catatan pribadi <span class="optional">opsional</span></label>
					<textarea id="med-notes" class="textarea" rows="2" placeholder="Contoh: minum setelah sarapan" bind:value={notes} disabled={busy}></textarea>
				</div>

				<div class="field">
					<label class="label" for="med-reminder-note">Catatan pengingat <span class="optional">opsional</span></label>
					<input id="med-reminder-note" class="input" placeholder="Pesan singkat saat alarm" bind:value={notesReminder} disabled={busy} />
				</div>
			</div>
		{/if}

		{#if error}
			<p class="field-error" role="alert">{error}</p>
		{/if}

		<div class="form-footer-space"></div>

		<div class="fixed-actions">
			{#if step < lastStep}
				<button class="btn btn-primary btn-block" type="button" onclick={goNext} disabled={busy || !ready}>Lanjut</button>
			{:else}
				<button class="btn btn-primary btn-block" type="submit" disabled={busy || !ready}>
					<Save size={20} aria-hidden="true" />
					{busy ? 'Menyimpan…' : medication ? 'Simpan perubahan' : 'Simpan obat'}
				</button>
			{/if}
			<button class="btn btn-ghost btn-block" type="button" onclick={goBack} disabled={busy}>
				{step === 0 ? 'Batal' : 'Kembali'}
			</button>
		</div>
	</form>

	{#if unitSheetOpen}
		<div class="sheet-backdrop">
			<button class="unit-sheet-scrim" type="button" aria-label="Tutup pemilih satuan" onclick={closeUnitSheet}></button>
			<div class="sheet" id="unit-sheet" role="dialog" aria-modal="true" aria-labelledby="unit-sheet-title" tabindex="-1">
				<div class="sheet-handle"></div>
				<div class="sheet-head">
					<div>
						<h2 class="sheet-title" id="unit-sheet-title">Satuan obat</h2>
						<p class="sheet-sub">Pilih satuan yang tertulis di resep.</p>
					</div>
					<button class="icon-btn sheet-close" type="button" aria-label="Tutup" onclick={closeUnitSheet}>
						<X size={22} aria-hidden="true" />
					</button>
				</div>

				<div class="unit-grid">
					{#each unitOptions as unit (unit.key)}
						<button
							class="unit-option"
							type="button"
							aria-pressed={doseUnit.trim().toLowerCase() === unit.key}
							onclick={() => chooseUnit(unit.key)}
						>
							<span class="unit-copy">
								<b>{unit.label}</b>
								<span>{unit.hint}</span>
							</span>
							<span class="unit-check"><Check size={20} aria-hidden="true" /></span>
						</button>
					{/each}
				</div>

				<div class="unit-custom">
					<div class="field">
						<label class="label" for="med-unit-custom">Satuan lain <span class="optional">opsional</span></label>
						<input
							id="med-unit-custom"
							class="input"
							placeholder="mis. sendok takar"
							maxlength="24"
							bind:value={customUnit}
							onkeydown={(event) => {
								if (event.key === 'Enter') {
									event.preventDefault();
									applyCustomUnit();
								}
							}}
						/>
					</div>
					<button class="btn btn-secondary" type="button" onclick={applyCustomUnit} disabled={!customUnit.trim()}>
						Pakai
					</button>
				</div>
			</div>
		</div>
	{/if}
</section>

<style>
	.unit-trigger {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		width: 100%;
		text-align: left;
		cursor: pointer;
		font: inherit;
		color: var(--foreground);
	}

	.unit-trigger :global(svg) {
		flex: none;
		color: var(--muted-foreground);
	}

	.unit-trigger:disabled {
		cursor: not-allowed;
		opacity: 0.62;
	}

	.unit-value {
		overflow: hidden;
		text-overflow: ellipsis;
		white-space: nowrap;
	}

	.draft-notice {
		align-items: center;
	}

	.draft-notice .btn {
		flex: none;
	}

	.unit-grid {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 0.55rem;
	}

	.unit-option {
		display: flex;
		align-items: center;
		gap: 0.55rem;
		min-height: 64px;
		padding: 0.65rem 0.7rem;
		border: 1px solid var(--border);
		border-radius: var(--radius-lg);
		background: var(--card);
		color: var(--foreground);
		text-align: left;
		cursor: pointer;
		font: inherit;
	}

	.unit-option:hover {
		border-color: color-mix(in oklab, var(--primary) 45%, var(--border));
	}

	.unit-option[aria-pressed='true'] {
		border-color: var(--primary);
		background: var(--primary-soft);
	}

	.unit-copy {
		display: flex;
		flex-direction: column;
		gap: 0.1rem;
		min-width: 0;
		flex: 1;
	}

	.unit-copy b {
		font-size: 0.95rem;
		font-weight: 680;
		line-height: 1.25;
	}

	.unit-copy > span {
		font-size: 0.76rem;
		line-height: 1.3;
		color: var(--muted-foreground);
	}

	.unit-check {
		flex: none;
		display: inline-flex;
		color: var(--primary);
		opacity: 0;
	}

	.unit-option[aria-pressed='true'] .unit-check {
		opacity: 1;
	}

	.unit-custom {
		display: flex;
		align-items: flex-end;
		gap: 0.5rem;
		margin-top: 0.85rem;
	}

	.unit-custom .field {
		flex: 1;
		min-width: 0;
	}

	.unit-custom .btn {
		flex: none;
		min-height: 48px;
		padding-inline: 1rem;
	}

	.unit-sheet-scrim {
		position: absolute;
		inset: 0;
		border: 0;
		padding: 0;
		background: transparent;
		cursor: default;
	}

	.sheet {
		position: relative;
		z-index: 1;
	}
</style>
