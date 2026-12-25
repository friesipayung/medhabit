<script lang="ts">
	import { onMount } from 'svelte';
	import { BellRing, CircleExclamationPoint, LoaderCircle, RefreshCw } from '@lucide/svelte';

	import { adminApi, type JobsResponse } from '#lib/api.ts';
	import { auth } from '#lib/auth.svelte.ts';
	import AccessDenied from '#lib/components/AccessDenied.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import { errorMessage, prettyJson } from '#lib/utils.ts';

	let jobs = $state<unknown[]>([]);
	let loading = $state(true);
	let error = $state('');

	async function loadJobs() {
		loading = true;
		error = '';
		try {
			const res = await adminApi<JobsResponse>('/admin/jobs');
			jobs = res.jobs ?? [];
		} catch (err) {
			error = errorMessage(err);
			jobs = [];
		} finally {
			loading = false;
		}
	}

	onMount(() => {
		if (auth.can('notifications')) void loadJobs();
	});
</script>

<svelte:head>
	<title>Job · MedHabit Admin</title>
</svelte:head>

{#if !auth.can('notifications')}
	<AccessDenied scope="notifications" />
{:else}
	<PageHeader
		title="Job"
		description="Pekerjaan latar untuk notifikasi dan pemeliharaan layanan. Halaman ini membaca daftar job dari server."
	>
		<button class="btn btn-outline" type="button" disabled={loading} onclick={loadJobs}>
			{#if loading}
				<LoaderCircle class="spin" size={16} aria-hidden="true" />
			{:else}
				<RefreshCw size={16} aria-hidden="true" />
			{/if}
			Muat ulang
		</button>
	</PageHeader>

	{#if error}
		<div class="error-box" role="alert" style="margin-bottom: 14px;">
			<CircleExclamationPoint aria-hidden="true" />
			<span style="flex: 1;">Daftar job gagal dimuat: {error}</span>
			<button class="btn btn-outline btn-sm" type="button" onclick={loadJobs}>Coba lagi</button>
		</div>
	{/if}

	{#if loading && jobs.length === 0}
		<div class="card" aria-busy="true">
			{#each Array(3) as _, i (i)}
				<div class="feed-row">
					<div class="feed-main">
						<div class="skeleton" style="width: 36%;"></div>
						<div class="skeleton" style="width: 62%; margin-top: 8px; height: 10px;"></div>
					</div>
				</div>
			{/each}
		</div>
	{:else if jobs.length === 0}
		<div class="card">
			<div class="empty" style="padding: 56px 20px;">
				<BellRing size={30} aria-hidden="true" />
				<div>
					<p style="color: var(--color-ink); font-weight: 600; font-size: 15px;">Belum ada job berjalan</p>
					<p style="margin-top: 6px;">
						Endpoint <span class="mono">/api/v1/admin/jobs</span> sudah aktif, tetapi server belum menjalankan worker
						latar untuk notifikasi atau pemeliharaan. Daftar akan terisi setelah worker tersebut tersedia.
					</p>
				</div>
			</div>
		</div>
	{:else}
		<div class="card">
			<div class="card-head">
				<div>
					<h2 style="margin: 0; font-size: 15px; font-weight: 700;">Daftar job</h2>
					<p class="faint" style="margin: 3px 0 0; font-size: 12px;">
						{ jobs.length } job dikembalikan server
					</p>
				</div>
			</div>
			<div style="padding: 16px 18px; display: flex; flex-direction: column; gap: 12px;">
				{#each jobs as job, index (index)}
					<pre class="code-block" style="max-height: 300px;">{prettyJson(job)}</pre>
				{/each}
			</div>
		</div>
	{/if}
{/if}
