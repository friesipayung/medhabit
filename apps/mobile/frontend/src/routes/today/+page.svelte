<script lang="ts">
	import {
		Info,
		Check,
		Ban,
		Clock,
		CircleAlert,
		CircleCheck,
		Package,
		Pill,
		Plus,
		Pencil,
		RefreshCw,
		ChevronRight
	} from '@lucide/svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import RecordedByIcon from '#lib/components/RecordedByIcon.svelte';
	import Time24Input from '#lib/components/Time24Input.svelte';
	import { app } from '#lib/state.svelte.ts';
	import { Service, errMessage, type TodayView, type DoseView } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { formatQty, timeFromISO } from '#lib/utils.ts';

	let view = $state<TodayView | null>(null);
	let loading = $state(true);
	let busyKey = $state('');
	let skipItem = $state<DoseView | null>(null);
	let skipReason = $state('Lupa membawa obat');
	let skipError = $state('');
	let timeItem = $state<DoseView | null>(null);
	let takenTime = $state('');
	let timeError = $state('');
	let loadedFor = '';

	const skipReasons = ['Lupa membawa obat', 'Sedang tidak enak badan', 'Stok habis', 'Dokter menyarankan berhenti', 'Lainnya'];

	async function load(patientID: string): Promise<void> {
		loading = true;
		try {
			view = await Service.Today(patientID, '');
			loadedFor = patientID;
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		const pid = app.activePatientId;
		if (!pid) return;
		if (loadedFor === pid && view) return;
		void load(pid);
	});

	async function record(item: DoseView, action: 'taken' | 'skipped', reason = '') {
		if (!view) return;
		const key = `${item.key}:${action}`;
		busyKey = key;
		try {
			const [hour, minute] = item.time.split(':').map(Number);
			view = await Service.RecordDose({
				patientId: view.patient.id,
				medicationId: item.medicationId,
				timeId: item.timeId,
				slotDate: item.scheduledAt.slice(0, 10),
				hour: hour ?? 0,
				minute: minute ?? 0,
				action,
				reason,
				note: '',
				takenTime: '',
				prn: false
			});
			toasts.ok(action === 'taken' ? `${item.name} tercatat diminum.` : `${item.name} ditandai dilewati.`);
			if (action === 'skipped') {
				skipItem = null;
				skipError = '';
			}
		} catch (e) {
			const msg = errMessage(e);
			toasts.err(msg);
			if (action === 'skipped') skipError = msg;
		} finally {
			busyKey = '';
		}
	}

	async function recordPRN(medicationId: string, name: string) {
		if (!view) return;
		busyKey = `prn:${medicationId}`;
		try {
			view = await Service.RecordDose({
				patientId: view.patient.id,
				medicationId,
				timeId: '',
				slotDate: view.date,
				hour: 0,
				minute: 0,
				action: 'taken',
				reason: '',
				note: '',
				takenTime: '',
				prn: true
			});
			toasts.ok(`Pemakaian ${name} tercatat.`);
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			busyKey = '';
		}
	}

	function chipClass(status: string): string {
		switch (status) {
			case 'taken':
				return 'chip chip-ok';
			case 'late':
				return 'chip chip-warn';
			case 'skipped':
				return 'chip chip-muted';
			case 'missed':
				return 'chip chip-err';
			case 'due':
				return 'chip chip-info';
			default:
				return 'chip chip-muted';
		}
	}

	function statusText(status: string): string {
		switch (status) {
			case 'taken':
				return 'Diminum';
			case 'late':
				return 'Terlambat';
			case 'skipped':
				return 'Dilewati';
			case 'missed':
				return 'Terlewat';
			case 'due':
				return 'Waktunya sekarang';
			default:
				return 'Belum waktunya';
		}
	}

	function rowClass(status: string): string {
		return `dose-row st-${status === 'due' || status === 'later' ? 'pending' : status}`;
	}

	const items = $derived(view?.items ?? []);
	const prnList = $derived(view?.prn ?? []);
	const lowStock = $derived(view?.lowStock ?? []);
	const remaining = $derived(items.filter((it) => it.key !== view?.next?.key));
	const groups = $derived.by(() => {
		const map = new Map<string, { key: string; time: string; label: string; items: DoseView[] }>();
		for (const item of remaining) {
			const existing = map.get(item.time);
			if (existing) {
				existing.items.push(item);
			} else {
				map.set(item.time, { key: item.time, time: item.time, label: item.label, items: [item] });
			}
		}
		return [...map.values()].sort((a, b) => a.time.localeCompare(b.time));
	});
	const syncSummary = $derived.by(() => {
		if (!app.authenticated) return '';
		const parts: string[] = [];
		if (app.sync?.pending) parts.push(`${app.sync.pending} menunggu`);
		if ((app.sync?.conflicts ?? app.conflicts.length) > 0) parts.push(`${app.sync?.conflicts ?? app.conflicts.length} konflik`);
		if (app.sync?.lastError) parts.push('perlu dicek');
		return parts.length > 0 ? parts.join(' · ') : 'Tersinkron';
	});
	const syncWarn = $derived(Boolean(app.sync?.lastError) || (app.sync?.conflicts ?? app.conflicts.length) > 0);

	async function openSkip(item: DoseView) {
		skipItem = item;
		timeItem = null;
		skipReason = 'Lupa membawa obat';
		skipError = '';
	}

	function openTimeEdit(item: DoseView) {
		timeItem = item;
		skipItem = null;
		takenTime = timeFromISO(item.takenAt) || item.time;
		timeError = '';
	}

	async function saveTakenTime() {
		if (!view || !timeItem) return;
		if (!takenTime) {
			timeError = 'Pilih waktu diminum terlebih dahulu.';
			return;
		}
		const item = timeItem;
		const chosenTime = takenTime;
		const [hour, minute] = item.time.split(':').map(Number);
		busyKey = `${item.key}:time`;
		timeError = '';
		try {
			view = await Service.RecordDose({
				patientId: view.patient.id,
				medicationId: item.medicationId,
				timeId: item.timeId,
				slotDate: item.scheduledAt.slice(0, 10),
				hour: hour ?? 0,
				minute: minute ?? 0,
				action: 'taken',
				reason: '',
				note: item.note,
				takenTime: chosenTime,
				prn: false
			});
			timeItem = null;
			toasts.ok(`${item.name} diperbarui ke ${chosenTime}.`);
		} catch (e) {
			const msg = errMessage(e);
			timeError = msg;
			toasts.err(msg);
		} finally {
			busyKey = '';
		}
	}
</script>

<svelte:head><title>Hari ini · MedHabit</title></svelte:head>

<AppShell active="today">
	{#if loading && !view}
		<div class="page-head"><h1>Hari ini</h1></div>
		<div class="card center"><p class="muted">Memuat jadwal…</p></div>
	{:else if view}
		<div class="page-head">
			<h1>Hari ini</h1>
			<p class="sub">{view.dateLabel}</p>
		</div>

		{#if app.authenticated}
			<div class="sync-line" class:warn={syncWarn}>
				<RefreshCw size={17} aria-hidden="true" />
				<span class="grow">Akun {app.auth?.displayName ?? 'aktif'} · {syncSummary}</span>
				<a class="link" href="/account">Akun</a>
			</div>
		{:else}
			<div class="sync-line">
				<Package size={17} aria-hidden="true" />
				<span class="grow">Mode lokal: data hanya di perangkat ini.</span>
				<a class="link" href="/account">Hubungkan</a>
			</div>
		{/if}

		<section class="card day-card" aria-label="Progres hari ini">
			<div class="day-date">
				Progres hari ini
				<button
					class="info-btn"
					type="button"
					aria-label="Info cara menghitung progres"
					title="Dihitung dari dosis yang sudah jatuh tempo. Dosis yang belum waktunya tidak dihitung."
				>
					<Info size={19} aria-hidden="true" />
				</button>
			</div>
			<div class="day-progress">
				<div>
					<div class="big">{view.taken}<span class="of"> dari {view.totalDue} dosis</span></div>
				</div>
				<span class="chip chip-primary">{view.percent}%</span>
			</div>
			<div
				class="meter"
				role="progressbar"
				aria-valuemin="0"
				aria-valuemax="100"
				aria-valuenow={view.percent}
				aria-label="Progres dosis hari ini"
			>
				<span style={`width:${view.percent}%`}></span>
			</div>
			{#if view.missed || view.late || view.skipped || view.due || view.later}
				<div class="stat-chips">
					{#if view.missed}<span class="chip chip-err"><CircleAlert size={15} aria-hidden="true" />{view.missed} terlewat</span>{/if}
					{#if view.late}<span class="chip chip-warn"><Clock size={15} aria-hidden="true" />{view.late} terlambat</span>{/if}
					{#if view.skipped}<span class="chip chip-muted"><Ban size={15} aria-hidden="true" />{view.skipped} dilewati</span>{/if}
					{#if view.due}<span class="chip chip-info"><Clock size={15} aria-hidden="true" />{view.due} waktunya</span>{/if}
					{#if view.later}<span class="chip chip-muted"><Clock size={15} aria-hidden="true" />{view.later} nanti</span>{/if}
				</div>
			{/if}
		</section>

		{#if lowStock.length > 0}
			<div class="notice notice-warn" role="status">
				<CircleAlert size={20} aria-hidden="true" />
				<div class="grow">
					<b>Stok menipis{lowStock.length > 1 ? ` (${lowStock.length} obat)` : ''}</b>
					<p>
						{lowStock[0]!.name} sisa {formatQty(lowStock[0]!.stock)} {lowStock[0]!.doseUnit}
						· ambang {formatQty(lowStock[0]!.refillThresholdQty)}
						<a class="link" href={`/meds/${lowStock[0]!.id}`}>Atur stok</a>
					</p>
				</div>
			</div>
		{/if}

		{#if view.next}
			<section class="card next-card card-primary" aria-labelledby="next-title">
				<div class="next-top">
					<div>
						<div class="next-eyebrow">
							<Clock size={18} aria-hidden="true" />
							{view.next.status === 'due' ? 'Waktunya sekarang' : 'Berikutnya'}
						</div>
						<div class="next-time">{view.next.time}</div>
					</div>
					<span class="chip chip-primary">Dosis {view.taken + (view.next.status === 'due' ? 1 : 0)} dari {view.totalDue || items.length}</span>
				</div>
				<div class="next-main">
					<span class="med-dot"></span>
					<div>
						<div class="next-name" id="next-title">{view.next.name}</div>
						{#if view.next.strengthNote}<div class="next-strength">{view.next.strengthNote}</div>{/if}
						<div class="next-meta"><span>{view.next.doseText}</span><span class="sep">·</span><span>{view.next.label}</span></div>
					</div>
				</div>
				<div class="next-actions">
					<button
						class="btn btn-primary btn-lg btn-block"
						type="button"
						onclick={() => record(view!.next!, 'taken')}
						disabled={busyKey !== ''}
					>
						<Check size={20} aria-hidden="true" />
						{busyKey === `${view.next.key}:taken` ? 'Menyimpan…' : 'Sudah diminum'}
					</button>
					<div class="next-secondary" style="grid-template-columns:1fr">
						<button class="btn btn-danger-quiet" type="button" onclick={() => openSkip(view!.next!)} disabled={busyKey !== ''}>
							<Ban size={18} aria-hidden="true" /> Lewati
						</button>
					</div>
				</div>
			</section>
		{:else if items.length > 0}
			<section class="card done-card">
				<span class="done-ic">
					{#if view.missed > 0}<CircleAlert size={26} aria-hidden="true" />{:else}<CircleCheck size={26} aria-hidden="true" />{/if}
				</span>
				<div>
					<h2>{view.missed > 0 ? 'Masih ada catatan terlewat' : 'Dosis hari ini sudah tercatat'}</h2>
					<p>
						{view.missed > 0
							? `${view.missed} dosis terlewat. Catat sekarang bila memang diminum.`
							: 'Tidak ada dosis yang tersisa untuk hari ini.'}
					</p>
				</div>
			</section>
		{/if}

		{#if prnList.length > 0}
			<div class="section-head"><h2>Sesuai kebutuhan</h2></div>
			{#each prnList as p (p.medicationId)}
				<div class="card prn-card">
					<div class="prn-top">
						<span class="prn-ic"><Pill size={22} aria-hidden="true" /></span>
						<div class="grow">
							<div class="prn-name">{p.name} <span class="muted"> {p.strengthNote}</span></div>
							<div class="prn-meta">
								Sesuai kebutuhan{p.maxPerDay > 0 ? ` · Maks ${p.maxPerDay}× sehari` : ''} · Stok {formatQty(p.stock)}{p.stockLow ? ' · stok menipis' : ''}
							</div>
						</div>
					</div>
					<div class="prn-actions">
						<span class="chip chip-muted">Hari ini {p.usedToday}{p.maxPerDay > 0 ? ` dari ${p.maxPerDay} kali` : ' kali'}</span>
						<button
							class="btn btn-secondary btn-sm"
							type="button"
							disabled={!p.canRecord || busyKey !== ''}
							onclick={() => recordPRN(p.medicationId, p.name)}
						>
							<Plus size={18} aria-hidden="true" />
							{p.canRecord ? 'Catat pemakaian' : 'Batas tercapai'}
						</button>
					</div>
				</div>
			{/each}
		{/if}

		{#if remaining.length > 0}
			<div class="section-head">
				<h2>{view.next ? 'Dosis lain hari ini' : 'Jadwal hari ini'}</h2>
				<span class="count">{remaining.length} dosis</span>
			</div>
			<div class="time-groups">
				{#each groups as group, gi (group.key)}
					<section class="time-group" aria-labelledby={`schedule-group-${gi}`}>
						<div class="time-group-head">
							<span class="time-group-time" id={`schedule-group-${gi}`}>{group.time}</span>
							<span class="time-group-label">{group.label}</span>
							<span class="count">{group.items.length} obat</span>
						</div>
						<div class="dose-list">
							{#each group.items as item (item.key)}
								<div class={rowClass(item.status)}>
									<div class="dose-body">
										<div class="dose-name">{item.name} <span class="muted" style="font-weight:500">{item.strengthNote}</span></div>
										<div class="dose-meta">{item.doseText}</div>
										<div class="dose-statusline">
											<span class={chipClass(item.status)}>{statusText(item.status)}</span>
											{#if item.status === 'taken' || item.status === 'late'}
												<span class="tiny">
													{item.takenAt ? `Diminum ${timeFromISO(item.takenAt)}` : 'Diminum'}
												</span>
												<RecordedByIcon source={item.recordedBy} />
												<button
													class="text-btn"
													type="button"
													onclick={() => openTimeEdit(item)}
													disabled={busyKey !== ''}
													aria-label={`Ubah waktu diminum ${item.name}`}
												>
													<Pencil size={15} aria-hidden="true" /> Ubah waktu
												</button>
											{:else if item.status === 'skipped'}
												<span class="tiny">Alasan: {item.reason || 'Tidak disebutkan'}</span>
											{:else if item.status === 'missed' || item.status === 'due'}
												<button class="text-btn" type="button" onclick={() => record(item, 'taken')} disabled={busyKey !== ''}>
													<Check size={16} aria-hidden="true" /> Catat diminum
												</button>
												<button class="text-btn danger-link" type="button" onclick={() => openSkip(item)} disabled={busyKey !== ''}>
													Lewati
												</button>
											{/if}
										</div>
									</div>
								</div>
							{/each}
						</div>
					</section>
				{/each}
			</div>
		{/if}

		{#if items.length === 0 && prnList.length === 0}
			<div class="card empty-state">
				<Package size={38} aria-hidden="true" />
				<h2>Belum ada obat</h2>
				<p>Tambahkan obat pertama untuk mulai mencatat dosis harian.</p>
				<a class="btn btn-primary" href="/meds/new"><Plus size={19} aria-hidden="true" /> Tambah obat</a>
			</div>
		{/if}

		<a class="quick-link" href="/meds">
			<span class="q-ic"><Package size={20} aria-hidden="true" /></span>
			<span class="q-copy">
				<b>Semua obat</b>
				<span>Lihat jadwal, stok, dan arsip obat</span>
			</span>
			<ChevronRight size={19} aria-hidden="true" />
		</a>
	{/if}
</AppShell>

{#if skipItem && view}
	<div
		class="sheet-backdrop"
		role="dialog"
		aria-modal="true"
		aria-label="Alasan melewati dosis"
		onclick={(e) => {
			if (e.target === e.currentTarget) skipItem = null;
		}}
	>
		<div class="sheet">
			<div class="sheet-head">
				<h2>Lewati {skipItem.name}?</h2>
				<button class="icon-btn" type="button" aria-label="Tutup" onclick={() => (skipItem = null)}>
					✕
				</button>
			</div>
			<p class="help" style="margin-bottom:0.7rem">Pilih alasan agar catatan tetap jelas untuk dokter.</p>
			<div class="stack-sm">
				{#each skipReasons as r (r)}
					<button
						class="patient-option"
						class:active={skipReason === r}
						type="button"
						onclick={() => (skipReason = r)}
					>
						<span class="patient-copy"><b>{r}</b></span>
						{#if skipReason === r}<Check class="check-ic" size={20} aria-hidden="true" />{/if}
					</button>
				{/each}
			</div>
			{#if skipError}<p class="field-error" role="alert" style="margin-top:0.6rem">{skipError}</p>{/if}
			<div class="btn-row" style="margin-top:0.9rem">
				<button class="btn btn-secondary" type="button" onclick={() => (skipItem = null)}>Batal</button>
				<button
					class="btn btn-danger"
					type="button"
					onclick={() => skipItem && record(skipItem, 'skipped', skipReason)}
					disabled={busyKey !== ''}
				>
					{busyKey.endsWith(':skipped') ? 'Menyimpan…' : 'Tandai dilewati'}
				</button>
			</div>
		</div>
	</div>
{/if}

{#if timeItem && view}
	<div
		class="sheet-backdrop"
		role="dialog"
		aria-modal="true"
		aria-label="Ubah waktu diminum"
		onclick={(e) => {
			if (e.target === e.currentTarget) timeItem = null;
		}}
	>
		<div class="sheet">
			<div class="sheet-head">
				<h2>Waktu diminum {timeItem.name}</h2>
				<button class="icon-btn" type="button" aria-label="Tutup" onclick={() => (timeItem = null)}>
					✕
				</button>
			</div>
			<p class="help" style="margin-bottom:0.7rem">
				Jadwal {timeItem.time}. Pilih waktu saat obat benar-benar diminum. Status dihitung ulang dari waktu ini.
			</p>
			<label class="label" for="dose-taken-time">Waktu diminum</label>
			<Time24Input
				inputId="dose-taken-time"
				ariaLabel={`Waktu diminum ${timeItem.name}`}
				value={takenTime}
				onValueChange={(value) => {
					takenTime = value;
					timeError = '';
				}}
				disabled={busyKey !== ''}
			/>
			{#if timeError}
				<p class="field-error" role="alert" style="margin-top:0.6rem">{timeError}</p>
			{/if}
			<div class="sheet-actions">
				<button class="btn btn-secondary btn-block" type="button" onclick={() => (timeItem = null)}>Batal</button>
				<button
					class="btn btn-primary btn-block"
					type="button"
					onclick={saveTakenTime}
					disabled={busyKey !== ''}
				>
					{busyKey === `${timeItem.key}:time` ? 'Menyimpan…' : 'Simpan waktu'}
				</button>
			</div>
		</div>
	</div>
{/if}
