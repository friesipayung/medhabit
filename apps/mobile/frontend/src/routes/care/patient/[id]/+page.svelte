<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import {
		ShieldCheck,
		Check,
		Clock,
		Pill,
		PillBottle,
		StickyNote,
		RefreshCw,
		Pencil,
		Plus,
		X
	} from '@lucide/svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import { app } from '#lib/state.svelte.ts';
	import {
		Service,
		errMessage,
		type CarePatientDetail,
		type CareDoseSlotView,
		type CareMedicationView,
		type CareStockView
	} from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { careRoleLabel, careRoleDesc, formatQty, initials, shortDate } from '#lib/utils.ts';

	let patientID = $state('');
	let detail = $state<CarePatientDetail | null>(null);
	let loading = $state(true);
	let error = $state('');
	let busy = $state(false);
	let doseTarget = $state<CareDoseSlotView | null>(null);
	let medTarget = $state<CareMedicationView | null>(null);
	let medName = $state('');
	let medDose = $state('');
	let medUnit = $state('');
	let medTimes = $state('');
	let medActive = $state(true);
	let stockTarget = $state<CareStockView | null>(null);
	let stockDelta = $state('');
	let stockReason = $state('');
	let online = $state(true);

	const role = $derived(detail?.overview.role ?? 'viewer');
	const canRecord = $derived(role === 'helper' || role === 'manager');
	const canManage = $derived(role === 'manager');
	const activeMeds = $derived((detail?.medications ?? []).filter((m) => m.active));

	onMount(() => {
		patientID = page.params.id ?? '';
		online = navigator.onLine;
		const goOnline = () => (online = true);
		const goOffline = () => (online = false);
		window.addEventListener('online', goOnline);
		window.addEventListener('offline', goOffline);
		if (app.authenticated) void load();
		else loading = false;
		return () => {
			window.removeEventListener('online', goOnline);
			window.removeEventListener('offline', goOffline);
		};
	});

	async function load() {
		loading = true;
		error = '';
		try {
			detail = await Service.CarePatientDetail(patientID);
		} catch (e) {
			error = errMessage(e);
		} finally {
			loading = false;
		}
	}

	function doseStatusLabel(status: string): string {
		switch (status) {
			case 'taken':
				return 'Diminum';
			case 'late':
				return 'Terlambat';
			case 'skipped':
				return 'Dilewati';
			case 'missed':
				return 'Terlewat';
			case 'later':
				return 'Belum jatuh tempo';
			default:
				return 'Belum diminum';
		}
	}

	function doseChipClass(status: string): string {
		if (status === 'taken') return 'chip chip-ok';
		if (status === 'late' || status === 'skipped' || status === 'missed') return 'chip chip-warn';
		if (status === 'later') return 'chip chip-muted';
		return 'chip chip-info';
	}

	async function recordDose() {
		if (!doseTarget || !detail) return;
		busy = true;
		try {
			const updated = await Service.CareRecordDose(
				patientID,
				doseTarget.medicationId,
				doseTarget.timeId,
				detail.today.date,
				doseTarget.hour,
				doseTarget.minute
			);
			detail.today = updated;
			toasts.ok(`Dosis ${doseTarget.medicationName} tercatat.`);
			doseTarget = null;
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			busy = false;
		}
	}

	function openMed(med: CareMedicationView) {
		medTarget = med;
		medName = med.name;
		medDose = formatQty(med.doseValue);
		medUnit = med.doseUnit;
		medTimes = (med.times ?? []).join(', ');
		medActive = med.active;
	}

	async function saveMed() {
		if (!medTarget) return;
		busy = true;
		try {
			await Service.CareUpdateMedication(
				patientID,
				medTarget.id,
				medName,
				medDose,
				medUnit,
				medTimes,
				medActive
			);
			toasts.ok('Obat diperbarui.');
			medTarget = null;
			await load();
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			busy = false;
		}
	}

	function openStock(stock: CareStockView) {
		stockTarget = stock;
		stockDelta = '';
		stockReason = '';
	}

	async function saveStock() {
		if (!stockTarget) return;
		busy = true;
		try {
			await Service.CareAddStock(patientID, stockTarget.medicationId, stockDelta, stockReason);
			toasts.ok('Stok ditambahkan.');
			stockTarget = null;
			await load();
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>Pendamping pasien · MedHabit</title></svelte:head>

<AppShell title="Pendamping pasien" back="/care" noNav>
	{#if !app.authReady || loading}
		<div class="card empty-state">
			<p>Memuat data pasien…</p>
		</div>
	{:else if !app.authenticated}
		<div class="invite-gate">
			<div class="invite-gate-icon"><ShieldCheck size={26} aria-hidden="true" /></div>
			<h2>Masuk akun untuk melihat pasien</h2>
			<p>Data pasien yang didampingi membutuhkan akun yang tersinkron ke server.</p>
			<a class="btn btn-primary btn-block" href="/account">Masuk atau buat akun</a>
		</div>
	{:else if error || !detail}
		<div class="notice notice-warn">
			<span class="ic"><RefreshCw size={18} aria-hidden="true" /></span>
			<div>
				<b>Data pasien belum termuat</b>
				<p>{error || 'Pasien tidak ditemukan.'}</p>
			</div>
		</div>
		<button class="btn btn-secondary btn-block" type="button" onclick={load}>Coba lagi</button>
	{:else}
		<div class="page-head">
			<div class="row-start" style="align-items:center">
				<span class="avatar">{initials(detail.overview.displayName)}</span>
				<div class="grow">
					<h1>{detail.overview.displayName}</h1>
					<p class="sub">{careRoleLabel(role)}</p>
				</div>
			</div>
			<p class="sub">{careRoleDesc(role)}</p>
		</div>

		{#if !online}
			<div class="notice notice-info">
				<span class="ic"><RefreshCw size={18} aria-hidden="true" /></span>
				<div>
					<b>Kamu sedang offline</b>
					<p>Data pendamping dimuat dari server. Sambungkan internet lalu muat ulang untuk melihat data terbaru.</p>
				</div>
			</div>
		{/if}

		<section class="stack-sm">
			<div class="section-head">
				<h2>Ringkasan 7 hari</h2>
				{#if detail.overview.adherencePct !== null}
					<span class="count">{detail.overview.adherencePct}% tepat waktu</span>
				{/if}
			</div>
			<div class="care-summary-grid">
				<div class="care-summary-tile">
					<b>{detail.today.taken} dari {detail.today.total}</b>
					<span>dosis hari ini</span>
				</div>
				<div class="care-summary-tile">
					<b>{detail.overview.missed}</b>
					<span>terlewat 7 hari</span>
				</div>
				<div class="care-summary-tile">
					<b>{detail.overview.takenOnTime + detail.overview.takenLate}</b>
					<span>diminum 7 hari</span>
				</div>
				<div class="care-summary-tile">
					<b>{activeMeds.length}</b>
					<span>obat aktif</span>
				</div>
			</div>
		</section>

		<section class="stack-sm">
			<div class="section-head">
				<h2>Dosis hari ini</h2>
				<span class="count">{shortDate(detail.today.date)}</span>
			</div>
			{#if (detail.today.items ?? []).length === 0}
				<div class="card empty-state">
					<span class="ic"><Clock size={26} aria-hidden="true" /></span>
					<p>Belum ada dosis terjadwal untuk hari ini.</p>
				</div>
			{:else}
				<div class="stack-sm">
					{#each detail.today.items ?? [] as item (item.key)}
						<div class="care-med-row">
							<span>
								<span class="name">{item.medicationName}</span>
								<span class="meta">{item.time} · {item.doseText || 'Sesuai resep'}</span>
							</span>
							<span class="row" style="align-items:center;gap:0.4rem">
								<span class={doseChipClass(item.status)}>{doseStatusLabel(item.status)}</span>
								{#if canRecord && (item.status === 'due' || item.status === 'missed')}
									<button class="btn btn-primary btn-sm" type="button" onclick={() => (doseTarget = item)}>
										<Check size={16} aria-hidden="true" /> Catat
									</button>
								{/if}
							</span>
						</div>
					{/each}
				</div>
			{/if}
		</section>

		<section class="stack-sm">
			<div class="section-head">
				<h2>Obat aktif</h2>
				<span class="count">{activeMeds.length} obat</span>
			</div>
			{#if activeMeds.length === 0}
				<div class="card empty-state">
					<span class="ic"><Pill size={26} aria-hidden="true" /></span>
					<p>Belum ada obat aktif untuk pasien ini.</p>
				</div>
			{:else}
				<div class="stack-sm">
					{#each activeMeds as med (med.id)}
						<div class="care-med-row">
							<span>
								<span class="name">{med.name}</span>
								<span class="meta">{med.doseText}{med.strengthNote ? ` · ${med.strengthNote}` : ''}{med.asNeeded ? ' · sesuai kebutuhan' : ''}</span>
							</span>
							{#if canManage}
								<button class="btn btn-ghost btn-sm" type="button" onclick={() => openMed(med)}>
									<Pencil size={16} aria-hidden="true" /> Ubah
								</button>
							{/if}
						</div>
					{/each}
				</div>
			{/if}
		</section>

		<section class="stack-sm">
			<div class="section-head">
				<h2>Sisa obat</h2>
				<span class="count">{(detail.stock ?? []).length} catatan stok</span>
			</div>
			{#if (detail.stock ?? []).length === 0}
				<div class="card empty-state">
					<span class="ic"><PillBottle size={26} aria-hidden="true" /></span>
					<p>Belum ada data sisa obat.</p>
				</div>
			{:else}
				<div class="stack-sm">
					{#each detail.stock ?? [] as stock (stock.medicationId)}
						<div class="care-stock-row" class:low={stock.refillNeeded}>
							<span>
								<span class="name">{stock.name}</span>
								<span class="meta">Sisa {formatQty(stock.currentQty)} {stock.unit}{stock.refillNeeded ? ' · perlu isi ulang' : ''}</span>
							</span>
							<span class="row" style="align-items:center;gap:0.4rem">
								<span class="chip" class:chip-warn={stock.refillNeeded} class:chip-ok={!stock.refillNeeded}>
									{stock.refillNeeded ? 'Menipis' : 'Aman'}
								</span>
								{#if canManage}
									<button class="btn btn-ghost btn-sm" type="button" onclick={() => openStock(stock)}>
										<Plus size={16} aria-hidden="true" /> Stok
									</button>
								{/if}
							</span>
						</div>
					{/each}
				</div>
			{/if}
		</section>

		<section class="stack-sm">
			<div class="section-head">
				<h2>Catatan pasien</h2>
				<span class="count">{(detail.notes ?? []).length} catatan</span>
			</div>
			{#if (detail.notes ?? []).length === 0}
				<div class="card empty-state">
					<span class="ic"><StickyNote size={26} aria-hidden="true" /></span>
					<p>Belum ada catatan yang dibagikan.</p>
				</div>
			{:else}
				<div class="stack-sm">
					{#each detail.notes ?? [] as note (note.id)}
						<div class="card">
							<div class="row" style="justify-content:space-between;align-items:center">
								<span class="dose-name">{note.kind || 'Catatan'}</span>
								<span class="dose-meta">{shortDate(note.date)}</span>
							</div>
							<p style="margin-top:0.4rem">{note.text}</p>
							<p class="dose-meta" style="margin-top:0.35rem">Ditulis {note.author || 'pengguna'}</p>
						</div>
					{/each}
				</div>
			{/if}
		</section>

		<div class="privacy-note">
			<span class="ic"><ShieldCheck size={17} aria-hidden="true" /></span>
			<span>Catatan pribadi obat tidak pernah dikirim ke pendamping. Pemilik profil bisa mengubah izin atau mencabut akses kapan saja.</span>
		</div>
	{/if}
</AppShell>

{#if medTarget}
	<div
		class="sheet-backdrop"
		role="dialog"
		aria-modal="true"
		aria-label="Kelola obat"
		onclick={(e) => {
			if (e.target === e.currentTarget) medTarget = null;
		}}
	>
		<div class="sheet">
			<div class="sheet-head">
				<h2>Kelola {medTarget.name}</h2>
				<button class="icon-btn" type="button" aria-label="Tutup" onclick={() => (medTarget = null)}>
					<X size={22} aria-hidden="true" />
				</button>
			</div>
			<div class="stack-sm">
				<div class="field">
					<label class="label" for="care-med-name">Nama obat</label>
					<input id="care-med-name" class="input" bind:value={medName} disabled={busy} />
				</div>
				<div class="row" style="gap:0.7rem;align-items:flex-end">
					<div class="field grow">
						<label class="label" for="care-med-dose">Dosis</label>
						<input id="care-med-dose" class="input" inputmode="decimal" bind:value={medDose} disabled={busy} />
					</div>
					<div class="field grow">
						<label class="label" for="care-med-unit">Satuan</label>
						<input id="care-med-unit" class="input" placeholder="tablet" bind:value={medUnit} disabled={busy} />
					</div>
				</div>
				<div class="field">
					<label class="label" for="care-med-times">Jam minum</label>
					<input id="care-med-times" class="input" placeholder="08:00, 20:00" bind:value={medTimes} disabled={busy} />
					<p class="help">Pisahkan dengan koma. Format HH:MM.</p>
				</div>
				<label class="check-row">
					<input type="checkbox" bind:checked={medActive} disabled={busy} />
					<span>Obat aktif</span>
				</label>
			</div>
			<div class="btn-row">
				<button class="btn btn-primary btn-block" type="button" disabled={busy} onclick={saveMed}>
					Simpan perubahan
				</button>
				<button class="btn btn-secondary btn-block" type="button" onclick={() => (medTarget = null)}>Batal</button>
			</div>
		</div>
	</div>
{/if}

{#if stockTarget}
	<div
		class="sheet-backdrop"
		role="dialog"
		aria-modal="true"
		aria-label="Tambah stok"
		onclick={(e) => {
			if (e.target === e.currentTarget) stockTarget = null;
		}}
	>
		<div class="sheet">
			<div class="sheet-head">
				<h2>Tambah stok {stockTarget.name}</h2>
				<button class="icon-btn" type="button" aria-label="Tutup" onclick={() => (stockTarget = null)}>
					<X size={22} aria-hidden="true" />
				</button>
			</div>
			<div class="stack-sm">
				<div class="field">
					<label class="label" for="care-stock-delta">Jumlah</label>
					<input id="care-stock-delta" class="input" inputmode="decimal" placeholder="Contoh: 30" bind:value={stockDelta} disabled={busy} />
				</div>
				<div class="field">
					<label class="label" for="care-stock-reason">Keterangan</label>
					<input id="care-stock-reason" class="input" placeholder="Contoh: beli di apotek" bind:value={stockReason} disabled={busy} />
				</div>
			</div>
			<div class="btn-row">
				<button class="btn btn-primary btn-block" type="button" disabled={busy} onclick={saveStock}>
					Simpan stok
				</button>
				<button class="btn btn-secondary btn-block" type="button" onclick={() => (stockTarget = null)}>Batal</button>
			</div>
		</div>
	</div>
{/if}

{#if doseTarget}
	<div
		class="sheet-backdrop"
		role="dialog"
		aria-modal="true"
		aria-label="Catat minum"
		onclick={(e) => {
			if (e.target === e.currentTarget) doseTarget = null;
		}}
	>
		<div class="sheet">
			<div class="sheet-head">
				<h2>Catat minum {doseTarget.medicationName}?</h2>
				<button class="icon-btn" type="button" aria-label="Tutup" onclick={() => (doseTarget = null)}>
					<X size={22} aria-hidden="true" />
				</button>
			</div>
			<p class="help">
				Dosis {doseTarget.time} akan dicatat sebagai diminum hari ini. Tindakan ini bisa dikoreksi pemilik profil.
			</p>
			<div class="btn-row">
				<button class="btn btn-primary btn-block" type="button" disabled={busy} onclick={recordDose}>
					<Check size={18} aria-hidden="true" /> Catat minum
				</button>
				<button class="btn btn-secondary btn-block" type="button" onclick={() => (doseTarget = null)}>Kembali</button>
			</div>
		</div>
	</div>
{/if}
