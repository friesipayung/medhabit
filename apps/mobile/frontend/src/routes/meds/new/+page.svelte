<script lang="ts">
	import AppShell from '#lib/components/AppShell.svelte';
	import MedicationForm from '#lib/components/MedicationForm.svelte';
	import { app } from '#lib/state.svelte.ts';

	$effect(() => {
		if (!app.onboarded) {
			// layout menangani onboarding; halaman ini hanya aman bila sudah onboarding
		}
	});
</script>

<svelte:head><title>Tambah obat · MedHabit</title></svelte:head>

<AppShell title="Tambah obat" back="/meds" noNav fixedActions>
	{#if app.activePatientId}
		<MedicationForm patientId={app.activePatientId} />
	{:else}
		<div class="card center"><p class="muted">Pilih profil pasien terlebih dahulu.</p></div>
	{/if}
</AppShell>
