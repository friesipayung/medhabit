<script lang="ts">
	import { Plus, Pill, ChevronRight, Archive, CircleAlert } from '@lucide/svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import { app } from '#lib/state.svelte.ts';
	import { Service, errMessage, type MedicationView } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { formatQty, scheduleSummary, shortDate } from '#lib/utils.ts';

	let meds = $state<MedicationView[]>([]);
	let loading = $state(true);
	let tab = $state<'active' | 'archived'>('active');
	let loadedFor = '';

	async function load(pid: string) {
		loading = true;
		try {
			meds = (await Service.ListMedications(pid, true)) ?? [];
			loadedFor = pid;
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		const pid = app.activePatientId;
		if (!pid || (loadedFor === pid && meds)) return;
		void load(pid);
	});

	const filtered = $derived(meds.filter((m) => (tab === 'active' ? m.active : !m.active)));
</script>

<svelte:head><title>Obat · MedHabit</title></svelte:head>

<AppShell active="meds">
	<div class="page-head">
		<h1>Obat</h1>
		<p class="sub">{app.activePatient?.displayName ?? 'Pasien'} · daftar dan stok</p>
	</div>

	<div class="tabs-row">
		<div class="segmented med-tabs" role="tablist" aria-label="Status obat">
			<button class:active={tab === 'active'} type="button" role="tab" aria-selected={tab === 'active'} class="seg-btn" onclick={() => (tab = 'active')}>
				Aktif
			</button>
			<button class:active={tab === 'archived'} type="button" role="tab" aria-selected={tab === 'archived'} class="seg-btn" onclick={() => (tab = 'archived')}>
				Arsip
			</button>
		</div>
		<a class="btn btn-primary btn-sm" href="/meds/new" aria-label="Tambah obat">
			<Plus size={19} aria-hidden="true" /> Tambah
		</a>
	</div>

	{#if loading && meds.length === 0}
		<div class="card center"><p class="muted">Memuat daftar obat…</p></div>
	{:else if filtered.length === 0}
		<div class="card empty-state">
			{#if tab === 'active'}<Pill size={38} aria-hidden="true" />{:else}<Archive size={38} aria-hidden="true" />{/if}
			<h2>{tab === 'active' ? 'Belum ada obat aktif' : 'Belum ada obat di arsip'}</h2>
			<p>{tab === 'active' ? 'Tambahkan obat agar dosis harian muncul di layar Hari ini.' : 'Obat yang diarsipkan akan tersimpan di sini.'}</p>
			{#if tab === 'active'}
				<a class="btn btn-primary" href="/meds/new"><Plus size={19} aria-hidden="true" /> Tambah obat</a>
			{/if}
		</div>
	{:else}
		<div class="med-list">
			{#each filtered as m (m.id)}
				<a class="med-card" href={`/meds/${m.id}`}>
					<span class="med-card-icon"><Pill size={24} aria-hidden="true" /></span>
					<span class="grow">
						<span class="med-card-title">
							<b>{m.name}</b>
							{#if m.strengthNote}<span class="strength">{m.strengthNote}</span>{/if}
						</span>
						<span class="med-card-meta">{formatQty(m.doseValue)} {m.doseUnit} · {scheduleSummary(m.schedule.pattern, m.schedule.times ?? [])}</span>
						<span class="med-card-foot">
							{#if m.asNeeded}
								<span class="chip chip-private">Sesuai kebutuhan</span>
							{:else}
								<span class="chip chip-muted">Mulai {shortDate(m.startDate)}</span>
							{/if}
							{#if m.stockLow}
								<span class="chip chip-warn"><CircleAlert size={14} aria-hidden="true" /> Stok {formatQty(m.stock)}</span>
							{:else if m.refillThresholdQty}
								<span class="chip chip-ok">Stok {formatQty(m.stock)}</span>
							{/if}
							{#if !m.active}<span class="chip chip-muted">Arsip</span>{/if}
						</span>
					</span>
					<ChevronRight class="chev" size={21} aria-hidden="true" />
				</a>
			{/each}
		</div>
	{/if}
</AppShell>
