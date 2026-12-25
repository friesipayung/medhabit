<script lang="ts">
	import { onMount } from 'svelte';
	import {
		Archive,
		CircleExclamationPoint,
		Inbox,
		LoaderCircle,
		Pencil,
		Plus,
		RefreshCw,
		Save,
		Search,
		Send,
		X
	} from '@lucide/svelte';

	import { adminApi, type Preset, type PresetListResponse } from '#lib/api.ts';
	import { auth } from '#lib/auth.svelte.ts';
	import AccessDenied from '#lib/components/AccessDenied.svelte';
	import Drawer from '#lib/components/Drawer.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import Pagination from '#lib/components/Pagination.svelte';
	import { toasts } from '#lib/toast.svelte.ts';
	import { errorMessage, formatDateTime, parseOptionalJson } from '#lib/utils.ts';

	interface PresetForm {
		name: string;
		generic_name: string;
		rxterm: string;
		atc: string;
		dose_value: string;
		dose_unit: string;
		route: string;
		dosage_form: string;
		strength_note: string;
		default_schedule: string;
		extra_meta: string;
	}

	const STATUS_TABS = [
		{ value: '', label: 'Semua' },
		{ value: 'draft', label: 'Draft' },
		{ value: 'published', label: 'Terbit' },
		{ value: 'archived', label: 'Arsip' }
	];

	function blankForm(): PresetForm {
		return {
			name: '',
			generic_name: '',
			rxterm: '',
			atc: '',
			dose_value: '',
			dose_unit: '',
			route: '',
			dosage_form: '',
			strength_note: '',
			default_schedule: '',
			extra_meta: ''
		};
	}

	function jsonText(value: unknown): string {
		if (value === null || value === undefined) return '';
		if (typeof value === 'string') return value;
		try {
			return JSON.stringify(value, null, 2);
		} catch {
			return String(value);
		}
	}

	function fillForm(preset: Preset) {
		form = {
			name: preset.name ?? '',
			generic_name: preset.generic_name ?? '',
			rxterm: preset.rxterm ?? '',
			atc: preset.atc ?? '',
			dose_value: preset.dose_value ?? '',
			dose_unit: preset.dose_unit ?? '',
			route: preset.route ?? '',
			dosage_form: preset.dosage_form ?? '',
			strength_note: preset.strength_note ?? '',
			default_schedule: jsonText(preset.default_schedule),
			extra_meta: jsonText(preset.extra_meta)
		};
	}

	let presets = $state<Preset[]>([]);
	let total = $state(0);
	let pageNum = $state(1);
	let pageSize = $state(25);
	let loading = $state(true);
	let error = $state('');

	let statusFilter = $state('');
	let q = $state('');
	let searchTimer: ReturnType<typeof setTimeout> | undefined;
	let requestSeq = 0;

	let editing = $state<Preset | null>(null);
	let drawerOpen = $state(false);
	let form = $state<PresetForm>(blankForm());
	let reason = $state('');
	let formError = $state('');
	let savingAction = $state<'save' | 'publish' | 'archive' | null>(null);

	const saving = $derived(savingAction !== null);
	const hasFilters = $derived(q.trim() !== '' || statusFilter !== '');
	const readOnly = $derived(editing?.status === 'archived');
	const isCreate = $derived(editing === null);

	function statusBadge(status: Preset['status']): string {
		if (status === 'published') return 'badge-ok';
		if (status === 'draft') return 'badge-info';
		return 'badge-neutral';
	}

	function statusText(status: Preset['status']): string {
		if (status === 'published') return 'Terbit';
		if (status === 'draft') return 'Draft';
		return 'Arsip';
	}

	async function loadPresets() {
		const seq = ++requestSeq;
		loading = true;
		error = '';
		const params = new URLSearchParams();
		params.set('page', String(pageNum));
		if (statusFilter) params.set('status', statusFilter);
		if (q.trim()) params.set('q', q.trim());
		try {
			const res = await adminApi<PresetListResponse>(`/admin/catalog/presets?${params.toString()}`);
			if (seq !== requestSeq) return;
			presets = res.presets ?? [];
			total = res.total;
			pageSize = res.page_size || 25;
			const lastPage = Math.max(1, Math.ceil(total / pageSize));
			if (pageNum > lastPage) {
				pageNum = lastPage;
				await loadPresets();
			}
		} catch (err) {
			if (seq !== requestSeq) return;
			error = errorMessage(err);
			presets = [];
			total = 0;
		} finally {
			if (seq === requestSeq) loading = false;
		}
	}

	function setStatusFilter(next: string) {
		if (statusFilter === next) return;
		statusFilter = next;
		pageNum = 1;
		void loadPresets();
	}

	function handleSearchInput(event: Event) {
		q = (event.currentTarget as HTMLInputElement).value;
		if (searchTimer) clearTimeout(searchTimer);
		searchTimer = setTimeout(() => {
			pageNum = 1;
			void loadPresets();
		}, 320);
	}

	function resetFilters() {
		if (searchTimer) clearTimeout(searchTimer);
		q = '';
		statusFilter = '';
		pageNum = 1;
		void loadPresets();
	}

	function openCreate() {
		editing = null;
		drawerOpen = true;
		form = blankForm();
		reason = '';
		formError = '';
		savingAction = null;
	}

	function openEdit(preset: Preset) {
		editing = preset;
		drawerOpen = true;
		fillForm(preset);
		reason = '';
		formError = '';
		savingAction = null;
	}

	function closeEditor() {
		if (saving) return;
		drawerOpen = false;
		editing = null;
		form = blankForm();
		reason = '';
		formError = '';
		savingAction = null;
	}

	function objectJson(raw: string, label: string): unknown | null {
		const parsed = parseOptionalJson<unknown>(raw, label);
		if (parsed === null) return null;
		if (typeof parsed !== 'object' || Array.isArray(parsed)) {
			throw new Error(`${label} harus berupa objek JSON`);
		}
		return parsed;
	}

	function buildPayload(creating: boolean): Record<string, unknown> {
		const payload: Record<string, unknown> = {
			name: form.name.trim(),
			generic_name: form.generic_name.trim(),
			rxterm: form.rxterm.trim(),
			atc: form.atc.trim(),
			dose_unit: form.dose_unit.trim(),
			route: form.route.trim(),
			dosage_form: form.dosage_form.trim(),
			strength_note: form.strength_note.trim(),
			reason: reason.trim()
		};

		const dose = form.dose_value.trim();
		if (dose) payload.dose_value = dose;
		else if (creating) payload.dose_value = null;

		const scheduleRaw = form.default_schedule.trim();
		if (scheduleRaw) {
			payload.default_schedule = objectJson(scheduleRaw, 'Jadwal bawaan');
		} else if (creating) {
			payload.default_schedule = null;
		}

		const extraRaw = form.extra_meta.trim();
		if (extraRaw) {
			payload.extra_meta = objectJson(extraRaw, 'Metadata tambahan');
		} else {
			payload.extra_meta = {};
		}
		return payload;
	}

	async function savePreset() {
		if (saving) return;
		formError = '';
		if (!reason.trim()) {
			formError = 'Alasan perubahan wajib diisi.';
			return;
		}
		if (!form.name.trim()) {
			formError = 'Nama preset wajib diisi.';
			return;
		}
		let payload: Record<string, unknown>;
		try {
			payload = buildPayload(isCreate);
		} catch (err) {
			formError = errorMessage(err);
			return;
		}
		const wasCreate = isCreate;
		savingAction = 'save';
		try {
			const saved = wasCreate
				? await adminApi<Preset>('/admin/catalog/presets', { method: 'POST', body: payload })
				: await adminApi<Preset>(`/admin/catalog/presets/${editing!.id}`, { method: 'PATCH', body: payload });
			editing = saved;
			fillForm(saved);
			reason = '';
			await loadPresets();
			toasts.push('ok', wasCreate ? 'Preset draft dibuat.' : 'Perubahan preset disimpan.');
		} catch (err) {
			formError = errorMessage(err);
		} finally {
			savingAction = null;
		}
	}

	async function transition(target: 'publish' | 'archive') {
		if (!editing || saving) return;
		formError = '';
		if (!reason.trim()) {
			formError = `Alasan wajib diisi sebelum ${target === 'publish' ? 'menerbitkan' : 'mengarsipkan'} preset.`;
			return;
		}
		savingAction = target === 'publish' ? 'publish' : 'archive';
		try {
			const saved = await adminApi<Preset>(
				`/admin/catalog/presets/${editing.id}/${target}`,
				{ method: 'POST', body: { reason: reason.trim() } }
			);
			editing = saved;
			fillForm(saved);
			reason = '';
			await loadPresets();
			toasts.push('ok', target === 'publish' ? 'Preset diterbitkan.' : 'Preset diarsipkan.');
		} catch (err) {
			formError = errorMessage(err);
		} finally {
			savingAction = null;
		}
	}

	onMount(() => {
		void loadPresets();
		return () => {
			if (searchTimer) clearTimeout(searchTimer);
		};
	});
</script>

<svelte:head>
	<title>Katalog · MedHabit Admin</title>
</svelte:head>

{#if !auth.can('catalog')}
	<AccessDenied scope="catalog" />
{:else}
	<PageHeader
		title="Katalog"
		description="Kelola preset obat yang dibagikan ke pengguna. Preset baru selalu disimpan sebagai draft, lalu diterbitkan atau diarsipkan dengan alasan yang tercatat di audit."
	>
		<button class="btn btn-outline" type="button" disabled={loading} onclick={loadPresets}>
			{#if loading}
				<LoaderCircle class="spin" size={16} aria-hidden="true" />
			{:else}
				<RefreshCw size={16} aria-hidden="true" />
			{/if}
			Muat ulang
		</button>
		<button class="btn btn-primary" type="button" onclick={openCreate}>
			<Plus size={16} aria-hidden="true" />
			Preset baru
		</button>
	</PageHeader>

	<div class="toolbar">
		<div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap;">
			<div class="tabs" role="tablist" aria-label="Filter status preset">
				{#each STATUS_TABS as tab (tab.value)}
					<button
						class="tab"
						type="button"
						role="tab"
						aria-selected={statusFilter === tab.value}
						onclick={() => setStatusFilter(tab.value)}
					>{tab.label}</button>
				{/each}
			</div>
			{#if hasFilters}
				<button class="btn btn-ghost btn-sm" type="button" onclick={resetFilters}>
					<X size={14} aria-hidden="true" />
					Hapus filter
				</button>
			{/if}
		</div>

		<div class="search-box">
			<Search aria-hidden="true" />
			<label class="sr-only" for="preset-search">Cari preset berdasarkan nama atau nama generik</label>
			<input
				class="input"
				id="preset-search"
				type="search"
				placeholder="Cari nama atau generik"
				value={q}
				oninput={handleSearchInput}
			/>
		</div>
	</div>

	{#if error}
		<div class="error-box" role="alert" style="margin-bottom: 14px;">
			<CircleExclamationPoint aria-hidden="true" />
			<span style="flex: 1;">Daftar preset gagal dimuat: {error}</span>
			<button class="btn btn-outline btn-sm" type="button" onclick={loadPresets}>Coba lagi</button>
		</div>
	{/if}

	<div class="card">
		<div class="table-scroll">
			<table class="data-table" style="min-width: 860px;" aria-busy={loading}>
				<thead>
					<tr>
						<th scope="col">Nama &amp; generik</th>
						<th scope="col">Dosis</th>
						<th scope="col">Bentuk &amp; rute</th>
						<th scope="col">Status</th>
						<th scope="col">Diperbarui</th>
						<th scope="col"><span class="sr-only">Aksi</span></th>
					</tr>
				</thead>
				<tbody>
					{#if loading && presets.length === 0}
						{#each Array(5) as _, i (i)}
							<tr>
								<td><div class="skeleton" style="width: 70%; height: 12px;"></div><div class="skeleton" style="width: 42%; height: 10px; margin-top: 7px;"></div></td>
								<td><div class="skeleton" style="width: 60%; height: 12px;"></div></td>
								<td><div class="skeleton" style="width: 70%; height: 12px;"></div></td>
								<td><div class="skeleton" style="width: 58px; height: 18px;"></div></td>
								<td><div class="skeleton" style="width: 86px; height: 12px;"></div></td>
								<td><div class="skeleton" style="width: 52px; height: 26px; margin-left: auto;"></div></td>
							</tr>
						{/each}
					{:else if !loading && presets.length === 0}
						<tr>
							<td colspan="6">
								<div class="empty">
									<Inbox size={28} aria-hidden="true" />
									{#if hasFilters}
										<p>Tidak ada preset yang cocok dengan filter saat ini. Ubah atau hapus filter untuk melihat preset lain.</p>
										<button class="btn btn-outline btn-sm" type="button" onclick={resetFilters}>Hapus filter</button>
									{:else}
										<p>Belum ada preset katalog. Buat preset draft pertama untuk mulai mengisi katalog pengguna.</p>
										<button class="btn btn-primary btn-sm" type="button" onclick={openCreate}>
											<Plus size={15} aria-hidden="true" />
											Buat preset
										</button>
									{/if}
								</div>
							</td>
						</tr>
					{:else}
						{#each presets as preset (preset.id)}
							<tr class="clickable" onclick={() => openEdit(preset)}>
								<td>
									<div class="cell-main">{preset.name || '—'}</div>
									<div class="cell-sub">
										{preset.generic_name || 'Tanpa nama generik'}
										{#if preset.atc} <span class="mono">· {preset.atc}</span>{/if}
									</div>
								</td>
								<td class="nowrap">
									{#if preset.dose_value}
										<span class="mono">{preset.dose_value}</span> {preset.dose_unit}
									{:else}
										<span class="faint">Tidak diisi</span>
									{/if}
								</td>
								<td>
									<div>{preset.dosage_form || '—'}</div>
									<div class="cell-sub">{preset.route || 'Tanpa rute'}</div>
								</td>
								<td>
									<span class="badge {statusBadge(preset.status)}">{statusText(preset.status)}</span>
								</td>
								<td class="nowrap">
									<span class="muted">{formatDateTime(preset.updated_at)}</span>
								</td>
								<td style="text-align: right;">
									<button
										class="btn btn-outline btn-sm"
										type="button"
										onclick={(event) => {
											event.stopPropagation();
											openEdit(preset);
										}}
									>
										{#if preset.status === 'archived'}
											Lihat
										{:else}
											<Pencil size={14} aria-hidden="true" />
											Ubah
										{/if}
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
					void loadPresets();
				}}
			/>
		{:else if !loading && !error}
			<div class="pagination">
				<span class="faint" style="font-size: 12px;">Tidak ada baris untuk ditampilkan</span>
			</div>
		{/if}
	</div>

	{#if drawerOpen}
		<Drawer
			title={editing ? (readOnly ? 'Lihat preset' : 'Ubah preset') : 'Preset baru'}
			subtitle={editing ? editing.id : 'Preset disimpan sebagai draft'}
			onclose={closeEditor}
		>
			{#if formError}
				<div class="error-box" role="alert" style="margin-bottom: 14px;">
					<CircleExclamationPoint aria-hidden="true" />
					<span>{formError}</span>
				</div>
			{/if}

			<div class="form-grid">
				<div class="span-2">
					<label class="label" for="preset-name">Nama preset <span class="faint">(wajib)</span></label>
					<input
						class="input"
						id="preset-name"
						bind:value={form.name}
						maxlength={200}
						disabled={saving || readOnly}
						placeholder="Nama obat dan kekuatan"
					/>
				</div>
				<div>
					<label class="label" for="preset-generic">Nama generik</label>
					<input
						class="input"
						id="preset-generic"
						bind:value={form.generic_name}
						disabled={saving || readOnly}
						placeholder="Nama generik"
					/>
				</div>
				<div>
					<label class="label" for="preset-rxterm">RxTerm</label>
					<input
						class="input"
						id="preset-rxterm"
						bind:value={form.rxterm}
						disabled={saving || readOnly}
						placeholder="RxTerm"
					/>
				</div>
				<div>
					<label class="label" for="preset-atc">Kode ATC</label>
					<input
						class="input mono"
						id="preset-atc"
						bind:value={form.atc}
						disabled={saving || readOnly}
						placeholder="Kode ATC"
					/>
				</div>
				<div>
					<label class="label" for="preset-dose">Dosis</label>
					<input
						class="input mono"
						id="preset-dose"
						inputmode="decimal"
						bind:value={form.dose_value}
						disabled={saving || readOnly}
						placeholder="Angka dosis"
					/>
					<p class="help">
						{isCreate
							? 'Opsional; harus lebih dari 0.'
							: 'Kosongkan untuk mempertahankan dosis saat ini.'}
					</p>
				</div>
				<div>
					<label class="label" for="preset-dose-unit">Satuan dosis</label>
					<input
						class="input"
						id="preset-dose-unit"
						bind:value={form.dose_unit}
						disabled={saving || readOnly}
						placeholder="mis. mg"
					/>
				</div>
				<div>
					<label class="label" for="preset-route">Rute</label>
					<input
						class="input"
						id="preset-route"
						bind:value={form.route}
						disabled={saving || readOnly}
						placeholder="mis. oral"
					/>
				</div>
				<div>
					<label class="label" for="preset-form">Bentuk sediaan</label>
					<input
						class="input"
						id="preset-form"
						bind:value={form.dosage_form}
						disabled={saving || readOnly}
						placeholder="mis. tablet"
					/>
				</div>
				<div class="span-2">
					<label class="label" for="preset-strength">Catatan kekuatan</label>
					<input
						class="input"
						id="preset-strength"
						bind:value={form.strength_note}
						disabled={saving || readOnly}
						placeholder="Catatan kekuatan sediaan"
					/>
				</div>
				<div class="span-2">
					<label class="label" for="preset-schedule">Jadwal bawaan (JSON)</label>
					<textarea
						class="textarea mono"
						id="preset-schedule"
						style="font-size: 12.5px;"
						bind:value={form.default_schedule}
						disabled={saving || readOnly}
						placeholder="Objek JSON jadwal, kosongkan bila tidak ada"
					></textarea>
					<p class="help">
						{isCreate
							? 'Opsional. Harus berupa objek JSON yang valid.'
							: 'Kosongkan untuk mempertahankan jadwal saat ini.'}
					</p>
				</div>
				<div class="span-2">
					<label class="label" for="preset-extra">Metadata tambahan (JSON)</label>
					<textarea
						class="textarea mono"
						id="preset-extra"
						style="font-size: 12.5px;"
						bind:value={form.extra_meta}
						disabled={saving || readOnly}
						placeholder="Objek JSON metadata, kosongkan bila tidak ada"
					></textarea>
					<p class="help">Objek JSON bebas untuk metadata kategori atau sumber.</p>
				</div>
			</div>

			{#if !readOnly}
				<div class="action-panel">
					<label class="label" for="preset-reason">Alasan perubahan <span class="faint">(wajib)</span></label>
					<textarea
						class="textarea"
						id="preset-reason"
						style="min-height: 78px;"
						placeholder="Contoh: tambah preset paracetamol dari formularium"
						bind:value={reason}
						disabled={saving}
					></textarea>
					<p class="help">Alasan dicatat di audit untuk simpan, terbitkan, dan arsipkan.</p>
				</div>
			{/if}

			{#snippet footer()}
				{#if readOnly}
					<button class="btn btn-outline" type="button" onclick={closeEditor}>Tutup</button>
				{:else if isCreate}
					<button class="btn btn-ghost" type="button" disabled={saving} onclick={closeEditor}>Batal</button>
					<button class="btn btn-primary" type="button" disabled={saving} onclick={savePreset}>
						{#if savingAction === 'save'}
							<LoaderCircle class="spin" size={15} aria-hidden="true" />
						{:else}
							<Save size={15} aria-hidden="true" />
						{/if}
						Simpan draft
					</button>
				{:else}
					<button class="btn btn-outline" type="button" disabled={saving} onclick={savePreset}>
						{#if savingAction === 'save'}
							<LoaderCircle class="spin" size={15} aria-hidden="true" />
						{:else}
							<Save size={15} aria-hidden="true" />
						{/if}
						Simpan perubahan
					</button>
					{#if editing?.status === 'draft'}
						<button class="btn btn-primary" type="button" disabled={saving} onclick={() => transition('publish')}>
							{#if savingAction === 'publish'}
								<LoaderCircle class="spin" size={15} aria-hidden="true" />
							{:else}
								<Send size={15} aria-hidden="true" />
							{/if}
							Terbitkan
						</button>
					{/if}
					<button class="btn btn-danger" type="button" disabled={saving} onclick={() => transition('archive')}>
						{#if savingAction === 'archive'}
							<LoaderCircle class="spin" size={15} aria-hidden="true" />
						{:else}
							<Archive size={15} aria-hidden="true" />
						{/if}
						Arsipkan
					</button>
				{/if}
			{/snippet}
		</Drawer>
	{/if}
{/if}
