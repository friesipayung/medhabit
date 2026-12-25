<script lang="ts">
	import { page } from '$app/state';
	import AppShell from '#lib/components/AppShell.svelte';
	import MedicationForm from '#lib/components/MedicationForm.svelte';
	import { Service, errMessage, type MedicationView } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';

	let med = $state<MedicationView | null>(null);
	let loading = $state(true);
	let error = $state('');
	let loadedFor = '';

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
			loadedFor = id;
		} catch (e) {
			error = errMessage(e);
			toasts.err(error);
		} finally {
			loading = false;
		}
	}
</script>

<svelte:head><title>Ubah obat · MedHabit</title></svelte:head>

<AppShell title="Ubah obat" back={med ? `/meds/${med.id}` : '/meds'} noNav fixedActions>
	{#if loading}
		<div class="card center"><p class="muted">Memuat data obat…</p></div>
	{:else if error && !med}
		<div class="card empty-state">
			<h2>Obat tidak ditemukan</h2>
			<p>{error}</p>
			<a class="btn btn-secondary" href="/meds">Kembali ke daftar obat</a>
		</div>
	{:else if med}
		<MedicationForm medication={med} patientId={med.patientId} />
	{/if}
</AppShell>
