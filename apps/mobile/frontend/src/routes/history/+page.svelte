<script lang="ts">
	import { History as HistoryIcon, Pill, CircleAlert, CircleCheck, Clock, Ban, ChevronRight, Circle, X } from '@lucide/svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import RecordedByIcon from '#lib/components/RecordedByIcon.svelte';
	import { app } from '#lib/state.svelte.ts';
	import { Service, errMessage, type DayAdherenceView, type HistoryDoseView, type HistoryView } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { shortDate } from '#lib/utils.ts';
	import { registerBackHandler } from '#lib/back.ts';

	let history = $state<HistoryView | null>(null);
	let loading = $state(true);
	let days = $state(14);
	let loadedFor = '';
	let selectedDate = $state('');
	let unregisterBack: (() => void) | null = null;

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
		closeDayDetail();
		days = n;
		const pid = app.activePatientId;
		if (pid) void load(pid, n);
	}

	const monthNames = ['Januari', 'Februari', 'Maret', 'April', 'Mei', 'Juni', 'Juli', 'Agustus', 'September', 'Oktober', 'November', 'Desember'];

	function dayTitle(day: DayAdherenceView): string {
		const parts = day.date.split('-');
		const month = monthNames[Number(parts[1]) - 1] ?? '';
		return `${day.weekday}, ${Number(parts[2])} ${month} ${parts[0]}`;
	}

	function daySummary(day: DayAdherenceView): string {
		const parts: string[] = [];
		if (day.scheduled > 0) {
			parts.push(`${day.taken} diminum${day.late > 0 ? ` (${day.late} terlambat)` : ''}`);
			if (day.missed > 0) parts.push(`${day.missed} terlewat`);
			if (day.skipped > 0) parts.push(`${day.skipped} dilewati`);
			if (day.pending > 0) parts.push(`${day.pending} belum jatuh tempo`);
		} else {
			parts.push('Tidak ada dosis terjadwal');
		}
		const prnCount = (day.items ?? []).filter((item) => item.prn).length;
		if (prnCount > 0) parts.push(`${prnCount} pemakaian PRN`);
		return parts.join(' · ');
	}

	function itemDetail(item: HistoryDoseView): string {
		if (item.status === 'taken' || item.status === 'late') {
			return item.takenTime ? `Diminum ${item.takenTime}` : 'Sudah diminum';
		}
		if (item.status === 'skipped') return item.reason ? `Alasan: ${item.reason}` : 'Dilewati';
		if (item.status === 'missed') return 'Tidak ada catatan';
		return '';
	}

	function openDayDetail(day: DayAdherenceView) {
		selectedDate = day.date;
		unregisterBack?.();
		unregisterBack = registerBackHandler(() => {
			if (!selectedDate) return false;
			closeDayDetail();
			return true;
		});
	}

	function closeDayDetail() {
		selectedDate = '';
		unregisterBack?.();
		unregisterBack = null;
	}

	function handleKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape' && selectedDate) {
			event.preventDefault();
			closeDayDetail();
		}
	}

	$effect(() => {
		return () => {
			unregisterBack?.();
		};
	});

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
	const selectedDay = $derived((history?.daily ?? []).find((d) => d.date === selectedDate) ?? null);
	const selectedGroups = $derived.by(() => {
		const groups: { time: string; items: HistoryDoseView[] }[] = [];
		for (const item of selectedDay?.items ?? []) {
			const last = groups[groups.length - 1];
			if (last && last.time === item.time) {
				last.items.push(item);
			} else {
				groups.push({ time: item.time, items: [item] });
			}
		}
		return groups;
	});
	const meds = $derived(history?.medications ?? []);
	const logs = $derived(history?.logs ?? []);
	const hasData = $derived(Boolean(history && history.summary.scheduled > 0));
</script>

<svelte:head><title>Riwayat · MedHabit</title></svelte:head>
<svelte:window onkeydown={handleKeydown} />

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
						<button
							class="day-bar day-bar-btn"
							type="button"
							title={`${d.taken} dari ${d.scheduled - d.pending} dosis`}
							aria-label={`Lihat detail ${d.weekday}, ${shortDate(d.date)}`}
							onclick={() => openDayDetail(d)}
						>
							<span class="day-name">{d.weekday.slice(0, 3)}, {d.date.slice(8)}</span>
							<span class="track" class:missed={d.percent < 80 && d.scheduled > 0}>
								<span style={`width:${d.scheduled > 0 ? d.percent : 0}%`}></span>
							</span>
							<span class="day-pct">
								{d.scheduled > 0 ? `${d.percent}%` : '-'}
								<ChevronRight size={15} aria-hidden="true" />
							</span>
						</button>
					{/each}
				</div>
			</section>

			{#if selectedDay}
				<div class="sheet-backdrop">
					<button class="day-sheet-scrim" type="button" aria-label="Tutup detail hari" onclick={closeDayDetail}></button>
					<div class="sheet day-sheet" role="dialog" aria-modal="true" aria-labelledby="day-sheet-title">
						<div class="sheet-handle"></div>
						<div class="sheet-head">
							<div>
								<h2 class="sheet-title" id="day-sheet-title">{dayTitle(selectedDay)}</h2>
								<p class="sheet-sub">{daySummary(selectedDay)}</p>
							</div>
							<button class="icon-btn sheet-close" type="button" aria-label="Tutup" onclick={closeDayDetail}>
								<X size={22} aria-hidden="true" />
							</button>
						</div>

						{#if (selectedDay.items ?? []).length === 0}
							<div class="empty-state day-empty">
								<HistoryIcon size={32} aria-hidden="true" />
								<p>Tidak ada dosis terjadwal pada hari ini.</p>
							</div>
						{:else}
							<div class="day-time-groups">
								{#each selectedGroups as group (group.time)}
									<section class="day-time-group">
										<div class="time-group-head">
											<span class="time-group-time">{group.time}</span>
											<span class="count">{group.items.length} dosis</span>
										</div>
										<ol class="day-timeline" aria-label={`Dosis ${group.time} ${dayTitle(selectedDay)}`}>
											{#each group.items as item}
												<li class="timeline-row">
													<span class="timeline-rail" aria-hidden="true"><span class={`timeline-dot dot-${item.status}`}></span></span>
													<div class="timeline-card">
														<div class="row-between">
															<div class="grow">
																<div class="dose-name">{item.name} {#if item.prn}<span class="chip chip-private">PRN</span>{/if}</div>
																<div class="dose-meta">{item.doseText}</div>
															</div>
															<span class={chipClass(item.status)}>
																{#if item.status === 'taken'}<CircleCheck size={14} aria-hidden="true" />{:else if item.status === 'late'}<Clock size={14} aria-hidden="true" />{:else if item.status === 'skipped'}<Ban size={14} aria-hidden="true" />{:else if item.status === 'missed'}<CircleAlert size={14} aria-hidden="true" />{:else}<Circle size={14} aria-hidden="true" />{/if}
																{statusLabel(item.status)}
															</span>
														</div>
														{#if itemDetail(item)}
															<div class="timeline-detail">
																<span>{itemDetail(item)}</span>
																<RecordedByIcon source={item.recordedBy} />
															</div>
														{/if}
														{#if item.note}<div class="tiny muted">Catatan: {item.note}</div>{/if}
													</div>
												</li>
											{/each}
										</ol>
									</section>
								{/each}
							</div>
						{/if}
					</div>
				</div>
			{/if}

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
									<div class="dose-meta log-meta">{shortDate(l.date)} · {l.time} · {l.doseText} <RecordedByIcon source={l.recordedBy} /></div>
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

	.day-bar {
		grid-template-columns: 3.6rem 1fr 3.4rem;
	}

	.day-bar-btn {
		width: 100%;
		min-height: 44px;
		padding: 0;
		border: 0;
		background: transparent;
		color: inherit;
		font: inherit;
		text-align: left;
		cursor: pointer;
		-webkit-appearance: none;
		appearance: none;
	}

	.day-bar-btn:hover .day-pct,
	.day-bar-btn:hover .day-pct :global(svg) {
		color: var(--primary);
	}

	.day-bar-btn:focus-visible {
		outline: 2px solid var(--primary);
		outline-offset: 4px;
		border-radius: var(--radius-md);
	}

	.day-bar .day-pct {
		display: inline-flex;
		align-items: center;
		justify-content: flex-end;
		gap: 0.1rem;
	}

	.day-bar .day-pct :global(svg) {
		flex: none;
		color: var(--muted-foreground);
	}

	.day-sheet-scrim {
		position: absolute;
		inset: 0;
		border: 0;
		padding: 0;
		background: transparent;
		cursor: default;
	}

	.day-sheet {
		position: relative;
		z-index: 1;
	}

	.day-empty {
		padding: 1.2rem 0 0.5rem;
	}

	.day-time-groups {
		display: flex;
		flex-direction: column;
		gap: 0.95rem;
		margin-top: 0.45rem;
	}

	.day-time-group {
		min-width: 0;
	}

	.day-time-group .time-group-head {
		padding: 0;
	}

	.day-timeline {
		display: flex;
		flex-direction: column;
		gap: 0.6rem;
		margin: 0.35rem 0 0;
		padding: 0;
		list-style: none;
	}

	.timeline-row {
		display: grid;
		grid-template-columns: 1rem minmax(0, 1fr);
		column-gap: 0.55rem;
	}

	.timeline-rail {
		position: relative;
		display: flex;
		justify-content: center;
	}

	.timeline-rail::before {
		content: '';
		position: absolute;
		top: 0;
		bottom: -0.7rem;
		width: 2px;
		background: var(--border);
	}

	.timeline-row:first-child .timeline-rail::before {
		top: 0.45rem;
	}

	.timeline-row:last-child .timeline-rail::before {
		bottom: auto;
		height: 0.55rem;
	}

	.timeline-dot {
		position: relative;
		z-index: 1;
		width: 0.7rem;
		height: 0.7rem;
		margin-top: 0.38rem;
		border-radius: 50%;
		background: var(--na);
		box-shadow: 0 0 0 3px var(--background);
	}

	.timeline-dot.dot-taken {
		background: var(--ok);
	}

	.timeline-dot.dot-late {
		background: var(--warn);
	}

	.timeline-dot.dot-missed {
		background: var(--err);
	}

	.timeline-dot.dot-skipped {
		background: var(--na);
	}

	.timeline-dot.dot-pending {
		background: var(--info);
	}

	.timeline-card {
		display: flex;
		flex-direction: column;
		gap: 0.25rem;
		padding: 0.65rem 0.75rem;
		border: 1px solid var(--border);
		border-radius: var(--radius-lg);
		background: var(--card);
	}

	.timeline-detail {
		display: flex;
		align-items: center;
		gap: 0.3rem;
		font-size: 0.83rem;
		color: var(--muted-foreground);
		line-height: 1.4;
	}

	.log-meta {
		display: flex;
		align-items: center;
		gap: 0.3rem;
	}
</style>
