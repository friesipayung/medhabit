<script lang="ts">
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import {
		Pill,
		Pencil,
		Archive,
		RotateCcw,
		Trash2,
		Package,
		Plus,
		CircleAlert,
		X,
		Clock,
		Info
	} from '@lucide/svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import { Service, errMessage, type MedicationView, type StockView } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { formatQty, scheduleSummary, shortDate, signedQty } from '#lib/utils.ts';

	let med = $state<MedicationView | null>(null);
	let stock = $state<StockView | null>(null);
	let loading = $state(true);
	let error = $state('');
	let loadedFor = '';
	let actionBusy = $state(false);
	let confirmDelete = $state(false);

	const txs = $derived(stock?.transactions ?? []);

	let stockOpen = $state(false);
	let stockKind = $state<'restock' | 'adjust' | 'expire'>('restock');
	let stockDirection = $state<'add' | 'subtract'>('add');
	let stockAmount = $state('');
	let stockReason = $state('');
	let stockError = $state('');
	let stockBusy = $state(false);

	$effect(() => {
		const id = page.params.id ?? '';
		if (!id || loadedFor === id) return;
		void load(id);
	});

	async function load(id: string) {
		loading = true;
		error = '';
		try {
			med = await Service.GetMedication(id);
			stock = await Service.Stock(id);
			loadedFor = id;
		} catch (e) {
			error = errMessage(e);
		} finally {
			loading = false;
		}
	}

	async function reload() {
		if (!med) return;
		try {
			med = await Service.GetMedication(med.id);
			stock = await Service.Stock(med.id);
		} catch (e) {
			toasts.err(errMessage(e));
		}
	}

	async function toggleActive() {
		if (!med) return;
		actionBusy = true;
		try {
			await Service.SetMedicationActive(med.id, !med.active);
			toasts.ok(med.active ? 'Obat diarsipkan.' : 'Obat diaktifkan kembali.');
			await reload();
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			actionBusy = false;
		}
	}

	async function remove() {
		if (!med) return;
		actionBusy = true;
		try {
			await Service.DeleteMedication(med.id);
			toasts.ok('Obat dihapus.');
			await goto('/meds', { replaceState: true });
		} catch (e) {
			toasts.err(errMessage(e));
			actionBusy = false;
		}
	}

	function openStock() {
		stockKind = 'restock';
		stockDirection = 'add';
		stockAmount = '';
		stockReason = '';
		stockError = '';
		stockOpen = true;
	}

	async function submitStock(event: SubmitEvent) {
		event.preventDefault();
		if (!med) return;
		stockError = '';
		const rawAmount = stockAmount.trim().replace(',', '.');
		if (!rawAmount) {
			stockError = 'Jumlah wajib diisi.';
			return;
		}
		if (rawAmount.startsWith('-')) {
			stockError = 'Tulis jumlah tanpa tanda minus. Pilih Tambah atau Kurangi.';
			return;
		}
		const amountText = rawAmount.replace(/^\+/, '');
		if (!/^\d+(\.\d+)?$/.test(amountText) || Number(amountText) <= 0) {
			stockError = 'Jumlah harus berupa angka lebih dari 0.';
			return;
		}
		const signedAmount = stockKind === 'adjust' && stockDirection === 'subtract' ? `-${amountText}` : amountText;
		stockBusy = true;
		try {
			stock = await Service.AddStock({
				patientId: med.patientId,
				medicationId: med.id,
				kind: stockKind,
				amount: signedAmount,
				reason: stockReason.trim()
			});
			med = await Service.GetMedication(med.id);
			toasts.ok('Stok diperbarui.');
			stockOpen = false;
		} catch (e) {
			stockError = errMessage(e);
		} finally {
			stockBusy = false;
		}
	}

	const kindLabel: Record<string, string> = {
		dose: 'Dosis diminum',
		restock: 'Stok masuk',
		expire: 'Kadaluarsa',
		adjust: 'Penyesuaian'
	};
</script>

<svelte:head><title>{med?.name ?? 'Detail obat'} · MedHabit</title></svelte:head>

<AppShell title="Detail obat" back="/meds" noNav>
	{#if loading && !med}
		<div class="card center"><p class="muted">Memuat data obat…</p></div>
	{:else if error && !med}
		<div class="card empty-state">
			<h2>Obat tidak ditemukan</h2>
			<p>{error}</p>
			<a class="btn btn-secondary" href="/meds">Kembali ke daftar obat</a>
		</div>
	{:else if med}
		<div class="card card-primary">
			<div class="row-start">
				<span class="med-card-icon"><Pill size={26} aria-hidden="true" /></span>
				<div class="grow">
					<div class="next-name" style="font-size:1.2rem">{med.name}</div>
					{#if med.strengthNote}<div class="next-strength">{med.strengthNote}</div>{/if}
					<div class="next-meta"><span>{formatQty(med.doseValue)} {med.doseUnit}</span>{#if med.dosageForm}<span class="sep">·</span><span>{med.dosageForm}</span>{/if}</div>
				</div>
			</div>
			<div class="row-wrap" style="margin-top:0.6rem">
				{#if med.active}<span class="chip chip-ok">Aktif</span>{:else}<span class="chip chip-muted">Arsip</span>{/if}
				{#if med.asNeeded}<span class="chip chip-private">Sesuai kebutuhan</span>{/if}
				{#if med.stockLow}
					<span class="chip chip-warn"><CircleAlert size={14} aria-hidden="true" /> Stok menipis</span>
				{:else}
					<span class="chip chip-muted">Stok {formatQty(med.stock)}</span>
				{/if}
				{#if med.mustFinish}<span class="chip chip-info">Habiskan</span>{/if}
			</div>
		</div>

		{#if !med.active}
			<div class="notice notice-info" role="status">
				<Info size={20} aria-hidden="true" />
				<div class="grow"><b>Obat diarsipkan</b><p>Aktifkan kembali agar muncul di jadwal Hari ini.</p></div>
			</div>
		{/if}

		<section class="card">
			<div class="section-head"><h2>Jadwal</h2></div>
			<div class="stack-sm">
				<div class="row-between">
					<span class="muted">Pola</span>
					<b>{scheduleSummary(med.schedule.pattern, med.schedule.times ?? [])}</b>
				</div>
				{#if med.asNeeded}
					<div class="row-between">
						<span class="muted">Batas harian</span>
						<b>{med.schedule.prnMaxPerDay > 0 ? `${med.schedule.prnMaxPerDay}×` : 'Tanpa batas'}</b>
					</div>
				{/if}
				<div class="row-between">
					<span class="muted">Mulai</span>
					<b>{shortDate(med.startDate)}</b>
				</div>
				{#if med.endDate}
					<div class="row-between">
						<span class="muted">Selesai</span>
						<b>{shortDate(med.endDate)}</b>
					</div>
				{/if}
				{#if med.mealRelation}
					<div class="row-between">
						<span class="muted">Makan</span>
						<b>{med.mealRelation === 'before_meal' ? 'Sebelum makan' : med.mealRelation === 'after_meal' ? 'Sesudah makan' : med.mealRelation === 'with_meal' ? 'Bersama makan' : 'Tidak berkaitan'}</b>
					</div>
				{/if}
				{#if med.notes}
					<div>
						<span class="tiny muted">Catatan pribadi</span>
						<p style="margin-top:0.2rem">{med.notes}</p>
					</div>
				{/if}
			</div>
		</section>

		<section class="card">
			<div class="section-head row-between">
				<h2>Stok</h2>
				<button class="btn btn-secondary btn-sm" type="button" onclick={openStock}>
					<Plus size={18} aria-hidden="true" /> Ubah stok
				</button>
			</div>
			<div class="row-start" style="align-items:center">
				<span class="q-ic" style="width:2.6rem;height:2.6rem;border-radius:0.9rem;display:grid;place-items:center;background:var(--primary-soft);color:var(--primary)">
					<Package size={22} aria-hidden="true" />
				</span>
				<div class="grow">
					<div class="next-name" style="font-size:1.1rem">{formatQty(stock?.balance ?? med.stock)} <span class="muted" style="font-size:0.9rem;font-weight:500">{med.doseUnit}</span></div>
					<div class="tiny muted">
						{med.refillThresholdQty ? `Ambang peringatan ${formatQty(med.refillThresholdQty)} ${med.doseUnit}` : 'Ambang peringatan belum diatur'}
					</div>
				</div>
			</div>
			{#if txs.length > 0}
				<div class="divider"></div>
				<div class="stack-sm">
					{#each txs.slice().reverse().slice(0, 8) as tx (tx.id)}
						<div class="row-between">
							<span class="tiny">
								<b style="font-weight:600">{kindLabel[tx.kind] ?? tx.kind}</b>
								{#if tx.reason}<span class="muted"> · {tx.reason}</span>{/if}
							</span>
							<span class="chip" class:chip-ok={tx.kind === 'restock'} class:chip-muted={tx.kind !== 'restock'}>
								{signedQty(tx.delta)}
							</span>
						</div>
					{/each}
				</div>
			{:else}
				<p class="tiny muted" style="margin-top:0.6rem">Belum ada transaksi stok. Tambahkan stok awal lewat tombol Ubah stok.</p>
			{/if}
		</section>

		<div class="btn-row">
			<a class="btn btn-primary" href={`/meds/${med.id}/edit`}><Pencil size={18} aria-hidden="true" /> Ubah obat</a>
			<button class="btn btn-secondary" type="button" onclick={toggleActive} disabled={actionBusy}>
				{#if med.active}<Archive size={18} aria-hidden="true" /> Arsipkan{:else}<RotateCcw size={18} aria-hidden="true" /> Aktifkan{/if}
			</button>
		</div>
		<button class="btn btn-danger btn-block" type="button" onclick={() => (confirmDelete = true)} disabled={actionBusy}>
			<Trash2 size={18} aria-hidden="true" /> Hapus obat
		</button>
	{/if}
</AppShell>

{#if confirmDelete && med}
	<div
		class="sheet-backdrop"
		role="dialog"
		aria-modal="true"
		aria-label="Hapus obat"
		onclick={(e) => {
			if (e.target === e.currentTarget) confirmDelete = false;
		}}
	>
		<div class="sheet">
			<div class="sheet-head">
				<h2>Hapus {med.name}?</h2>
				<button class="icon-btn" type="button" aria-label="Tutup" onclick={() => (confirmDelete = false)}>
					<X size={22} aria-hidden="true" />
				</button>
			</div>
			<p class="help">Obat dan riwayatnya dihapus dari perangkat ini. Tindakan ini tidak dapat dibatalkan.</p>
			<div class="btn-row" style="margin-top:0.9rem">
				<button class="btn btn-secondary" type="button" onclick={() => (confirmDelete = false)}>Batal</button>
				<button class="btn btn-danger" type="button" onclick={remove} disabled={actionBusy}>Hapus</button>
			</div>
		</div>
	</div>
{/if}

{#if stockOpen && med}
	<div
		class="sheet-backdrop"
		role="dialog"
		aria-modal="true"
		aria-label="Ubah stok"
		onclick={(e) => {
			if (e.target === e.currentTarget) stockOpen = false;
		}}
	>
		<div class="sheet">
			<div class="sheet-head">
				<h2>Ubah stok {med.name}</h2>
				<button class="icon-btn" type="button" aria-label="Tutup" onclick={() => (stockOpen = false)}>
					<X size={22} aria-hidden="true" />
				</button>
			</div>
			<form class="form" onsubmit={submitStock}>
				<div class="field">
					<span class="label">Jenis perubahan</span>
					<div class="choice-row">
						<button class="choice-pill" type="button" aria-pressed={stockKind === 'restock'} onclick={() => (stockKind = 'restock')}>Stok masuk</button>
						<button class="choice-pill" type="button" aria-pressed={stockKind === 'adjust'} onclick={() => (stockKind = 'adjust')}>Penyesuaian</button>
						<button class="choice-pill" type="button" aria-pressed={stockKind === 'expire'} onclick={() => (stockKind = 'expire')}>Kadaluarsa</button>
					</div>
					<p class="help">
						{stockKind === 'restock' ? 'Tambahkan jumlah yang baru dibeli atau diterima.' : stockKind === 'expire' ? 'Kurangi jumlah obat yang dibuang karena kadaluarsa.' : 'Pilih arah penyesuaian di bawah, lalu tulis jumlah positif.'}
					</p>
				</div>
				{#if stockKind === 'adjust'}
					<div class="field">
						<span class="label" id="stock-direction-label">Arah penyesuaian</span>
						<div class="segmented" role="group" aria-labelledby="stock-direction-label">
							<button class="seg-btn" type="button" aria-pressed={stockDirection === 'add'} onclick={() => (stockDirection = 'add')}>Tambah stok</button>
							<button class="seg-btn" type="button" aria-pressed={stockDirection === 'subtract'} onclick={() => (stockDirection = 'subtract')}>Kurangi stok</button>
						</div>
					</div>
				{/if}
				<div class="field">
					<label class="label" for="stock-amount">
						{stockKind === 'adjust' ? (stockDirection === 'add' ? 'Jumlah ditambahkan' : 'Jumlah dikurangi') : stockKind === 'expire' ? 'Jumlah kadaluarsa' : 'Jumlah masuk'}
						({med.doseUnit})
					</label>
					<input id="stock-amount" class="input" inputmode="decimal" placeholder="Contoh: 30" bind:value={stockAmount} disabled={stockBusy} />
				</div>
				<div class="field">
					<label class="label" for="stock-reason">Catatan <span class="optional">opsional</span></label>
					<input id="stock-reason" class="input" placeholder="Contoh: beli di apotek" bind:value={stockReason} disabled={stockBusy} />
				</div>
				{#if stockError}<p class="field-error" role="alert">{stockError}</p>{/if}
				<div class="btn-row">
					<button class="btn btn-secondary" type="button" onclick={() => (stockOpen = false)} disabled={stockBusy}>Batal</button>
					<button class="btn btn-primary" type="submit" disabled={stockBusy}>{stockBusy ? 'Menyimpan…' : 'Simpan stok'}</button>
				</div>
			</form>
		</div>
	</div>
{/if}
