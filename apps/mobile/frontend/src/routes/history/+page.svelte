<script lang="ts">
	import { History as HistoryIcon, Pill, CircleAlert, CircleCheck, Clock, Ban } from '@lucide/svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import { app } from '#lib/state.svelte.ts';
	import { Service, errMessage, type HistoryView } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { shortDate } from '#lib/utils.ts';

	let history = $state<HistoryView | null>(null);
	let loading = $state(true);
	let days = $state(14);
	let loadedFor = '';

	async function load(pid: string, range: number) {
		loading = true;
		try {
			history = await Service.History(pid, range);
			loadedFor = pid;
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		const pid = app.activePatientId;
		if (!pid) return;
		if (loadedFor === pid && history?.days === days) return;
		void load(pid, days);
	});

	function setRange(n: number) {
		days = n;
		const pid = app.activePatientId;
		if (pid) void load(pid, n);
	}

	function statusLabel(status: string): string {
		switch (status) {
			case 'taken':
				return 'Diminum';
			case 'late':
				return 'Terlambat';
			case 'skipped':
				return 'Dilewati';
			case 'missed':
				return 'Terlewat';
			default:
				return 'Belum';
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
			default:
				return 'chip chip-muted';
		}
	}

	const dailyRecent = $derived((history?.daily ?? []).slice().reverse());
	const meds = $derived(history?.medications ?? []);
	const logs = $derived(history?.logs ?? []);
	const hasData = $derived(Boolean(history && history.summary.scheduled > 0));
</script>

<svelte:head><title>Riwayat · MedHabit</title></svelte:head>

<AppShell active="history">
	<div class="page-head">
		<h1>Riwayat</h1>
		<p class="sub">{app.activePatient?.displayName ?? 'Pasien'} · kepatuhan minum obat</p>
	</div>

	<div class="segmented" role="tablist" aria-label="Rentang riwayat">
		{#each [7, 14, 30] as n (n)}
			<button class:active={days === n} class="seg-btn" type="button" role="tab" aria-selected={days === n} onclick={() => setRange(n)}>
				{n} hari
			</button>
		{/each}
	</div>

	{#if loading && !history}
		<div class="card center"><p class="muted">Memuat riwayat…</p></div>
	{:else if history}
		{#if !hasData}
			<div class="card empty-state">
				<HistoryIcon size={38} aria-hidden="true" />
				<h2>Belum ada riwayat dosis</h2>
				<p>Riwayat akan terisi setelah obat ditambahkan dan dosis dicatat di layar Hari ini.</p>
				<a class="btn btn-primary" href="/meds/new">Tambah obat</a>
			</div>
		{:else}
			<section class="card card-primary">
				<div class="summary">
					<div class="day-progress">
						<div>
							<div class="date-eyebrow" style="font-size:0.86rem;color:var(--muted-foreground)">Kepatuhan {history.days} hari terakhir</div>
							<div class="big">{history.summary.percent}%<span class="of"> dosis terjadwal</span></div>
						</div>
						<span class="chip chip-primary">{history.summary.taken} dari {history.summary.scheduled - history.summary.pending} dosis</span>
					</div>
					<div class="meter" role="progressbar" aria-valuemin="0" aria-valuemax="100" aria-valuenow={history.summary.percent} aria-label="Kepatuhan minum obat">
						<span style={`width:${history.summary.percent}%`}></span>
					</div>
					<p class="tiny muted">
						Dosis yang belum jatuh tempo tidak dihitung. Rentang {shortDate(history.from)} – {shortDate(history.to)}.
					</p>
					<div class="metric-grid">
						<div class="metric"><b>{history.summary.taken}</b><span>Diminum</span></div>
						<div class="metric"><b>{history.summary.late}</b><span>Terlambat</span></div>
						<div class="metric"><b>{history.summary.missed}</b><span>Terlewat</span></div>
						<div class="metric"><b>{history.summary.skipped}</b><span>Dilewati</span></div>
					</div>
				</div>
			</section>

			<section class="card">
				<div class="section-head"><h2>Per hari</h2></div>
				<div class="stack-sm">
					{#each dailyRecent as d (d.date)}
						<div class="day-bar" title={`${d.taken} dari ${d.scheduled - d.pending} dosis`}>
							<span class="day-name">{d.weekday.slice(0, 3)}, {d.date.slice(8)}</span>
							<span class="track" class:missed={d.percent < 80 && d.scheduled > 0}>
								<span style={`width:${d.scheduled > 0 ? d.percent : 0}%`}></span>
							</span>
							<span class="day-pct">{d.scheduled > 0 ? `${d.percent}%` : '-'}</span>
						</div>
					{/each}
				</div>
			</section>

			{#if meds.length > 0}
				<div class="section-head"><h2>Per obat</h2></div>
				<div class="med-list">
					{#each meds as m (m.medicationId)}
						<div class="card card-tight">
							<div class="row-start">
								<span class="med-card-icon"><Pill size={22} aria-hidden="true" /></span>
								<div class="grow">
									<div class="row-between">
										<div>
											<div class="dose-name">{m.name}</div>
											<div class="dose-meta">{m.doseText}</div>
										</div>
										<span class="chip chip-primary">{m.percent}%</span>
									</div>
									<div class="meter" style="margin-top:0.5rem"><span style={`width:${m.percent}%`}></span></div>
									<div class="tiny muted" style="margin-top:0.35rem">
										{m.taken} diminum{ m.late > 0 ? ` · ${m.late} terlambat` : '' } · {m.missed} terlewat · {m.skipped} dilewati
									</div>
								</div>
							</div>
						</div>
					{/each}
				</div>
			{/if}

			{#if logs.length > 0}
				<div class="section-head"><h2>Catatan terbaru</h2></div>
				<div class="stack-sm">
					{#each logs.slice(0, 30) as l (l.id)}
						<div class="card card-tight">
							<div class="row-between">
								<div class="grow">
									<div class="dose-name">{l.name} {#if l.prn}<span class="chip chip-private">PRN</span>{/if}</div>
									<div class="dose-meta">{shortDate(l.date)} · {l.time} · {l.doseText}</div>
									{#if l.reason}<div class="tiny muted">Alasan: {l.reason}</div>{/if}
								</div>
								<span class={chipClass(l.status)}>
									{#if l.status === 'taken'}<CircleCheck size={14} aria-hidden="true" />{:else if l.status === 'late'}<Clock size={14} aria-hidden="true" />{:else if l.status === 'skipped'}<Ban size={14} aria-hidden="true" />{:else}<CircleAlert size={14} aria-hidden="true" />{/if}
									{statusLabel(l.status)}
								</span>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		{/if}
	{/if}
</AppShell>

<style>
	.summary {
		display: flex;
		flex-direction: column;
		gap: 0.7rem;
	}

	.summary .day-progress {
		align-items: flex-end;
		flex-wrap: wrap;
		gap: 0.45rem 0.75rem;
	}

	.summary .day-progress > div {
		min-width: 0;
	}
</style>
