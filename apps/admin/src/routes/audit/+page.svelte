<script lang="ts">
	import { onMount } from 'svelte';
	import { page as currentPage } from '$app/state';
	import {
		CircleExclamationPoint,
		Inbox,
		LoaderCircle,
		RefreshCw,
		Search,
		X
	} from '@lucide/svelte';

	import { adminApi, type AuditEntry, type AuditListResponse } from '#lib/api.ts';
	import { auth, roleLabel } from '#lib/auth.svelte.ts';
	import AccessDenied from '#lib/components/AccessDenied.svelte';
	import Drawer from '#lib/components/Drawer.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import Pagination from '#lib/components/Pagination.svelte';
	import {
		entityLabel,
		errorMessage,
		formatDateTime,
		humanAction,
		prettyJson,
		shortId
	} from '#lib/utils.ts';

	interface AuditFilters {
		actor: string;
		action: string;
		entity: string;
		from: string;
		to: string;
	}

	function blankFilters(): AuditFilters {
		return { actor: '', action: '', entity: '', from: '', to: '' };
	}

	let items = $state<AuditEntry[]>([]);
	let total = $state(0);
	let pageNum = $state(1);
	let pageSize = $state(25);
	let loading = $state(true);
	let error = $state('');

	let draft = $state<AuditFilters>(blankFilters());
	let applied = $state<AuditFilters>(blankFilters());
	let requestSeq = 0;
	let selected = $state<AuditEntry | null>(null);

	const filtersActive = $derived(
		applied.actor.trim() !== '' ||
			applied.action.trim() !== '' ||
			applied.entity !== '' ||
			applied.from !== '' ||
			applied.to !== ''
	);

	const draftFilled = $derived(
		draft.actor.trim() !== '' ||
			draft.action.trim() !== '' ||
			draft.entity !== '' ||
			draft.from !== '' ||
			draft.to !== ''
	);

	async function loadAudit() {
		const seq = ++requestSeq;
		loading = true;
		error = '';
		const params = new URLSearchParams();
		params.set('page', String(pageNum));
		if (applied.actor.trim()) params.set('actor', applied.actor.trim());
		if (applied.action.trim()) params.set('action', applied.action.trim());
		if (applied.entity) params.set('entity', applied.entity);
		if (applied.from) params.set('from', applied.from);
		if (applied.to) params.set('to', applied.to);
		try {
			const res = await adminApi<AuditListResponse>(`/admin/audit?${params.toString()}`);
			if (seq !== requestSeq) return;
			items = res.items ?? [];
			total = res.total;
			pageSize = res.page_size || 25;
			const lastPage = Math.max(1, Math.ceil(total / pageSize));
			if (pageNum > lastPage) {
				pageNum = lastPage;
				await loadAudit();
			}
		} catch (err) {
			if (seq !== requestSeq) return;
			error = errorMessage(err);
			items = [];
			total = 0;
		} finally {
			if (seq === requestSeq) loading = false;
		}
	}

	function applyFilters(event: SubmitEvent) {
		event.preventDefault();
		applied = { ...draft };
		pageNum = 1;
		void loadAudit();
	}

	function resetFilters() {
		draft = blankFilters();
		applied = blankFilters();
		pageNum = 1;
		void loadAudit();
	}

	function openEntry(entry: AuditEntry) {
		selected = entry;
	}

	onMount(() => {
		const actor = currentPage.url.searchParams.get('actor');
		if (actor) {
			draft = { ...draft, actor };
			applied = { ...applied, actor };
		}
		void loadAudit();
	});
</script>

<svelte:head>
	<title>Audit · MedHabit Admin</title>
</svelte:head>

{#if !auth.canAny('reports', 'users')}
	<AccessDenied scope="reports" label="Laporan atau Pengguna" />
{:else}
	<PageHeader
		title="Audit"
		description="Jejak aksi admin: masuk, perubahan status pengguna, dan perubahan katalog. Setiap baris menyimpan snapshot sebelum dan sesudah beserta alasannya."
	>
		<button class="btn btn-outline" type="button" disabled={loading} onclick={loadAudit}>
			{#if loading}
				<LoaderCircle class="spin" size={16} aria-hidden="true" />
			{:else}
				<RefreshCw size={16} aria-hidden="true" />
			{/if}
			Muat ulang
		</button>
	</PageHeader>

	<form class="card filter-card" onsubmit={applyFilters} novalidate>
		<div class="filter-grid">
			<div>
				<label class="label" for="audit-actor">ID aktor</label>
				<input
					class="input mono"
					id="audit-actor"
					type="text"
					placeholder="UUID aktor"
					bind:value={draft.actor}
				/>
			</div>
			<div>
				<label class="label" for="audit-action">Aksi</label>
				<input
					class="input mono"
					id="audit-action"
					type="text"
					placeholder="mis. user.deactivate"
					list="audit-action-list"
					bind:value={draft.action}
				/>
				<datalist id="audit-action-list">
					<option value="admin.login"></option>
					<option value="user.activate"></option>
					<option value="user.deactivate"></option>
					<option value="catalog.create"></option>
					<option value="catalog.update"></option>
					<option value="catalog.publish"></option>
					<option value="catalog.archive"></option>
				</datalist>
			</div>
			<div>
				<label class="label" for="audit-entity">Entitas</label>
				<select class="select" id="audit-entity" bind:value={draft.entity}>
					<option value="">Semua entitas</option>
					<option value="user">Pengguna</option>
					<option value="session">Sesi</option>
					<option value="catalog_preset">Preset katalog</option>
				</select>
			</div>
			<div>
				<label class="label" for="audit-from">Dari tanggal</label>
				<input class="input" id="audit-from" type="date" bind:value={draft.from} />
			</div>
			<div>
				<label class="label" for="audit-to">Sampai tanggal</label>
				<input class="input" id="audit-to" type="date" bind:value={draft.to} />
			</div>
		</div>
		<div class="filter-foot">
			<button class="btn btn-primary" type="submit" disabled={loading}>
				{#if loading}
					<LoaderCircle class="spin" size={15} aria-hidden="true" />
				{:else}
					<Search size={15} aria-hidden="true" />
				{/if}
				Terapkan filter
			</button>
			{#if filtersActive || draftFilled}
				<button class="btn btn-ghost" type="button" onclick={resetFilters}>
					<X size={15} aria-hidden="true" />
					Hapus filter
				</button>
			{/if}
		</div>
	</form>

	{#if error}
		<div class="error-box" role="alert" style="margin-bottom: 14px;">
			<CircleExclamationPoint aria-hidden="true" />
			<span style="flex: 1;">Audit gagal dimuat: {error}</span>
			<button class="btn btn-outline btn-sm" type="button" onclick={loadAudit}>Coba lagi</button>
		</div>
	{/if}

	<div class="card">
		<div class="table-scroll">
			<table class="data-table" style="min-width: 930px;" aria-busy={loading}>
				<thead>
					<tr>
						<th scope="col">Waktu</th>
						<th scope="col">Aktor</th>
						<th scope="col">Aksi</th>
						<th scope="col">Entitas</th>
						<th scope="col">Alasan</th>
						<th scope="col"><span class="sr-only">Detail</span></th>
					</tr>
				</thead>
				<tbody>
					{#if loading && items.length === 0}
						{#each Array(5) as _, i (i)}
							<tr>
								<td><div class="skeleton" style="width: 96px;"></div></td>
								<td><div class="skeleton" style="width: 78px;"></div></td>
								<td><div class="skeleton" style="width: 110px;"></div></td>
								<td><div class="skeleton" style="width: 100px;"></div></td>
								<td><div class="skeleton" style="width: 160px;"></div></td>
								<td><div class="skeleton" style="width: 50px; height: 26px; margin-left: auto;"></div></td>
							</tr>
						{/each}
					{:else if !loading && items.length === 0}
						<tr>
							<td colspan="6">
								<div class="empty">
									<Inbox size={28} aria-hidden="true" />
									{#if filtersActive}
										<p>Tidak ada catatan audit yang cocok dengan filter ini. Longgarkan atau hapus filter untuk melihat catatan lain.</p>
										<button class="btn btn-outline btn-sm" type="button" onclick={resetFilters}>Hapus filter</button>
									{:else}
										<p>Belum ada catatan audit. Catatan muncul setelah admin masuk atau mengubah pengguna maupun katalog.</p>
									{/if}
								</div>
							</td>
						</tr>
					{:else}
						{#each items as entry (entry.id)}
							<tr class="clickable" onclick={() => openEntry(entry)}>
								<td class="nowrap">
									<span class="muted">{formatDateTime(entry.created_at)}</span>
								</td>
								<td>
									<div class="mono" style="font-size: 12.5px;">{shortId(entry.actor_id)}</div>
									<div class="cell-sub">{entry.actor_role ? roleLabel(entry.actor_role) : '—'}</div>
								</td>
								<td>
									<div class="cell-main">{humanAction(entry.action)}</div>
									<div class="cell-sub mono">{entry.action}</div>
								</td>
								<td>
									<div>{entry.entity_type ? entityLabel(entry.entity_type) : '—'}</div>
									<div class="cell-sub mono">{shortId(entry.entity_id)}</div>
								</td>
								<td style="max-width: 300px;">
									<span class="muted" title={entry.reason ?? undefined} style="display: block; overflow: hidden; text-overflow: ellipsis; white-space: nowrap;">
										{entry.reason || '—'}
									</span>
								</td>
								<td style="text-align: right;">
									<button
										class="btn btn-outline btn-sm"
										type="button"
										onclick={(event) => {
											event.stopPropagation();
											openEntry(entry);
										}}
									>
										Detail
									</button>
								</td>
							</tr>
						{/each}
					{/if}
				</tbody>
			</table>
		</div>
		{#if total > 0}
			<Pagination
				page={pageNum}
				{total}
				{pageSize}
				onpage={(next) => {
					pageNum = next;
					void loadAudit();
				}}
			/>
		{:else if !loading && !error}
			<div class="pagination">
				<span class="faint" style="font-size: 12px;">Tidak ada baris untuk ditampilkan</span>
			</div>
		{/if}
	</div>

	{#if selected}
		<Drawer title={humanAction(selected.action)} subtitle={selected.id} onclose={() => (selected = null)}>
			<div class="kv-grid">
				<div>
					<div class="kv-label">Waktu</div>
					<div class="kv-value">{formatDateTime(selected.created_at)}</div>
				</div>
				<div>
					<div class="kv-label">Aktor</div>
					<div class="kv-value mono">{selected.actor_id}</div>
					<div class="cell-sub">{selected.actor_role ? roleLabel(selected.actor_role) : '—'}</div>
				</div>
				<div>
					<div class="kv-label">Aksi</div>
					<div class="kv-value">{humanAction(selected.action)}</div>
					<div class="cell-sub mono">{selected.action}</div>
				</div>
				<div>
					<div class="kv-label">Entitas</div>
					<div class="kv-value">{selected.entity_type ? entityLabel(selected.entity_type) : '—'}</div>
					<div class="cell-sub mono">{selected.entity_id || '—'}</div>
				</div>
			</div>

			{#if selected.patient_id}
				<div style="margin-top: 18px;">
					<div class="kv-label">ID pasien terkait</div>
					<div class="kv-value mono">{selected.patient_id}</div>
				</div>
			{/if}

			<div style="margin-top: 20px;">
				<h3 class="section-title">Alasan</h3>
				<p class="muted" style="margin: 0; font-size: 13px; overflow-wrap: anywhere;">
					{selected.reason || 'Tidak ada alasan tercatat.'}
				</p>
			</div>

			<div style="margin-top: 20px;">
				<h3 class="section-title">Keadaan sebelum</h3>
				{#if selected.before_state === null || selected.before_state === undefined}
					<p class="muted" style="margin: 0; font-size: 13px;">Tidak ada snapshot sebelum aksi ini.</p>
				{:else}
					<pre class="code-block">{prettyJson(selected.before_state)}</pre>
				{/if}
			</div>

			<div style="margin-top: 18px;">
				<h3 class="section-title">Keadaan sesudah</h3>
				{#if selected.after_state === null || selected.after_state === undefined}
					<p class="muted" style="margin: 0; font-size: 13px;">Tidak ada snapshot sesudah aksi ini.</p>
				{:else}
					<pre class="code-block">{prettyJson(selected.after_state)}</pre>
				{/if}
			</div>

			{#snippet footer()}
				<button class="btn btn-outline" type="button" onclick={() => (selected = null)}>Tutup</button>
			{/snippet}
		</Drawer>
	{/if}
{/if}
