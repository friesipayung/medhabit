<script lang="ts">
	import { onMount } from 'svelte';
	import { page as currentPage } from '$app/state';
	import {
		CircleExclamationPoint,
		Inbox,
		LoaderCircle,
		RefreshCw,
		Search,
		UserCheck,
		UserX,
		X
	} from '@lucide/svelte';

	import {
		adminApi,
		type AdminUser,
		type UserDetail,
		type UserListResponse
	} from '#lib/api.ts';
	import { auth, roleLabel, scopeLabel } from '#lib/auth.svelte.ts';
	import AccessDenied from '#lib/components/AccessDenied.svelte';
	import Drawer from '#lib/components/Drawer.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import Pagination from '#lib/components/Pagination.svelte';
	import { toasts } from '#lib/toast.svelte.ts';
	import {
		errorMessage,
		formatDateTime,
		initials,
		providerLabel
	} from '#lib/utils.ts';

	let users = $state<AdminUser[]>([]);
	let total = $state(0);
	let pageNum = $state(1);
	let pageSize = $state(25);
	let loading = $state(true);
	let error = $state('');

	let search = $state('');
	let status = $state('');
	let role = $state('');
	let searchTimer: ReturnType<typeof setTimeout> | undefined;
	let requestSeq = 0;

	let selected = $state<AdminUser | null>(null);
	let detail = $state<UserDetail | null>(null);
	let detailLoading = $state(false);
	let detailError = $state('');
	let actionReason = $state('');
	let actionBusy = $state(false);
	let actionError = $state('');

	const hasFilters = $derived(search.trim() !== '' || status !== '' || role !== '');
	const current = $derived(detail ?? selected);
	const isSelf = $derived(Boolean(current && auth.user && current.id === auth.user.id));

	function scopeSummary(user: AdminUser): string {
		if (user.role !== 'admin') return 'Tidak berlaku';
		if (!user.admin_scope || user.admin_scope.length === 0) return 'Scope penuh';
		return user.admin_scope.map(scopeLabel).join(', ');
	}

	async function loadUsers() {
		const seq = ++requestSeq;
		loading = true;
		error = '';
		const params = new URLSearchParams();
		params.set('page', String(pageNum));
		if (search.trim()) params.set('search', search.trim());
		if (status) params.set('status', status);
		if (role) params.set('role', role);
		try {
			const res = await adminApi<UserListResponse>(`/admin/users?${params.toString()}`);
			if (seq !== requestSeq) return;
			users = res.users ?? [];
			total = res.total;
			pageSize = res.page_size || 25;
			const lastPage = Math.max(1, Math.ceil(total / pageSize));
			if (pageNum > lastPage) {
				pageNum = lastPage;
				await loadUsers();
			}
		} catch (err) {
			if (seq !== requestSeq) return;
			error = errorMessage(err);
			users = [];
			total = 0;
		} finally {
			if (seq === requestSeq) loading = false;
		}
	}

	function setStatus(next: string) {
		if (status === next) return;
		status = next;
		pageNum = 1;
		void loadUsers();
	}

	function setRole(next: string) {
		if (role === next) return;
		role = next;
		pageNum = 1;
		void loadUsers();
	}

	function handleRoleChange(event: Event) {
		setRole((event.currentTarget as HTMLSelectElement).value);
	}

	function handleSearchInput(event: Event) {
		search = (event.currentTarget as HTMLInputElement).value;
		if (searchTimer) clearTimeout(searchTimer);
		searchTimer = setTimeout(() => {
			pageNum = 1;
			void loadUsers();
		}, 320);
	}

	function resetFilters() {
		if (searchTimer) clearTimeout(searchTimer);
		search = '';
		status = '';
		role = '';
		pageNum = 1;
		void loadUsers();
	}

	function closeDrawer() {
		selected = null;
		detail = null;
		detailError = '';
		detailLoading = false;
		actionReason = '';
		actionError = '';
	}

	async function loadDetail(id: string) {
		detailLoading = true;
		detailError = '';
		try {
			detail = await adminApi<UserDetail>(`/admin/users/${id}`);
		} catch (err) {
			detailError = errorMessage(err);
		} finally {
			detailLoading = false;
		}
	}

	function openUser(user: AdminUser) {
		selected = user;
		detail = null;
		detailError = '';
		actionReason = '';
		actionError = '';
		void loadDetail(user.id);
	}

	async function toggleActive() {
		const target = detail ?? selected;
		if (!target || actionBusy) return;
		const reason = actionReason.trim();
		if (!reason) {
			actionError = 'Alasan wajib diisi sebelum mengubah status akun.';
			return;
		}
		actionBusy = true;
		actionError = '';
		try {
			const updated = await adminApi<AdminUser>(`/admin/users/${target.id}`, {
				method: 'PATCH',
				body: { is_active: !target.is_active, reason }
			});
			const matchesFilter =
				(status === '' || (status === 'active' && updated.is_active) || (status === 'inactive' && !updated.is_active)) &&
				(role === '' || role === updated.role);
			if (matchesFilter) {
				users = users.map((u) => (u.id === updated.id ? updated : u));
			} else {
				users = users.filter((u) => u.id !== updated.id);
				total = Math.max(0, total - 1);
			}
			selected = updated;
			detail = detail ? { ...updated, identities: detail.identities } : { ...updated, identities: [] };
			actionReason = '';
			toasts.push(
				'ok',
				updated.is_active
					? `Akun ${updated.display_name} diaktifkan.`
					: `Akun ${updated.display_name} dinonaktifkan dan semua sesinya dicabut.`
			);
			if (users.length === 0 && pageNum > 1) {
				pageNum -= 1;
				void loadUsers();
			}
		} catch (err) {
			actionError = errorMessage(err);
		} finally {
			actionBusy = false;
		}
	}

	onMount(() => {
		const params = currentPage.url.searchParams;
		const s = params.get('status');
		if (s === 'active' || s === 'inactive') status = s;
		const r = params.get('role');
		if (r === 'admin' || r === 'user') role = r;
		search = params.get('search') ?? '';
		void loadUsers();
		return () => {
			if (searchTimer) clearTimeout(searchTimer);
		};
	});
</script>

<svelte:head>
	<title>Pengguna · MedHabit Admin</title>
</svelte:head>

{#if !auth.can('users')}
	<AccessDenied scope="users" />
{:else}
	<PageHeader
		title="Pengguna"
		description="Cari dan periksa akun, lalu aktifkan atau nonaktifkan bila perlu. Setiap perubahan status wajib beralasan dan tercatat di audit."
	>
		<button class="btn btn-outline" type="button" disabled={loading} onclick={loadUsers}>
			{#if loading}
				<LoaderCircle class="spin" size={16} aria-hidden="true" />
			{:else}
				<RefreshCw size={16} aria-hidden="true" />
			{/if}
			Muat ulang
		</button>
	</PageHeader>

	<div class="toolbar">
		<div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap;">
			<div class="tabs" role="tablist" aria-label="Filter status pengguna">
				<button class="tab" type="button" role="tab" aria-selected={status === ''} onclick={() => setStatus('')}>Semua</button>
				<button class="tab" type="button" role="tab" aria-selected={status === 'active'} onclick={() => setStatus('active')}>Aktif</button>
				<button class="tab" type="button" role="tab" aria-selected={status === 'inactive'} onclick={() => setStatus('inactive')}>Nonaktif</button>
			</div>
			{#if hasFilters}
				<button class="btn btn-ghost btn-sm" type="button" onclick={resetFilters}>
					<X size={14} aria-hidden="true" />
					Hapus filter
				</button>
			{/if}
		</div>

		<div style="display: flex; align-items: center; gap: 8px; flex-wrap: wrap;">
			<div class="search-box">
				<Search aria-hidden="true" />
				<label class="sr-only" for="user-search">Cari pengguna berdasarkan nama atau email</label>
				<input
					class="input"
					id="user-search"
					type="search"
					placeholder="Cari nama atau email"
					value={search}
					oninput={handleSearchInput}
				/>
			</div>
			<div>
				<label class="sr-only" for="user-role">Filter peran</label>
				<select
					class="select"
					id="user-role"
					style="width: auto; min-width: 148px;"
					value={role}
					onchange={handleRoleChange}
				>
					<option value="">Semua peran</option>
					<option value="user">Pengguna</option>
					<option value="admin">Admin</option>
				</select>
			</div>
		</div>
	</div>

	{#if error}
		<div class="error-box" role="alert" style="margin-bottom: 14px;">
			<CircleExclamationPoint aria-hidden="true" />
			<span style="flex: 1;">Daftar pengguna gagal dimuat: {error}</span>
			<button class="btn btn-outline btn-sm" type="button" onclick={loadUsers}>Coba lagi</button>
		</div>
	{/if}

	<div class="card">
		<div class="table-scroll">
			<table class="data-table" aria-busy={loading}>
				<thead>
					<tr>
						<th scope="col">Pengguna</th>
						<th scope="col">Peran &amp; scope</th>
						<th scope="col">Status</th>
						<th scope="col">Terakhir masuk</th>
						<th scope="col"><span class="sr-only">Aksi</span></th>
					</tr>
				</thead>
				<tbody>
					{#if loading && users.length === 0}
						{#each Array(5) as _, i (i)}
							<tr>
								<td><div class="skeleton" style="width: 62%; height: 12px;"></div><div class="skeleton" style="width: 42%; height: 10px; margin-top: 7px;"></div></td>
								<td><div class="skeleton" style="width: 55%; height: 12px;"></div></td>
								<td><div class="skeleton" style="width: 54px; height: 18px;"></div></td>
								<td><div class="skeleton" style="width: 84px; height: 12px;"></div></td>
								<td><div class="skeleton" style="width: 52px; height: 26px; margin-left: auto;"></div></td>
							</tr>
						{/each}
					{:else if !loading && users.length === 0}
						<tr>
							<td colspan="5">
								<div class="empty">
									<Inbox size={28} aria-hidden="true" />
									{#if hasFilters}
										<p>Tidak ada pengguna yang cocok dengan filter saat ini. Ubah atau hapus filter untuk melihat akun lain.</p>
										<button class="btn btn-outline btn-sm" type="button" onclick={resetFilters}>Hapus filter</button>
									{:else}
										<p>Belum ada pengguna terdaftar. Akun akan muncul di sini setelah pengguna mendaftar lewat aplikasi.</p>
									{/if}
								</div>
							</td>
						</tr>
					{:else}
						{#each users as user (user.id)}
							<tr class="clickable" onclick={() => openUser(user)}>
								<td>
									<div class="cell-main">{user.display_name || '—'}</div>
									<div class="cell-sub">{user.email || '—'}</div>
								</td>
								<td>
									<span class="badge {user.role === 'admin' ? 'badge-accent' : 'badge-neutral'}">{roleLabel(user.role)}</span>
									<div class="cell-sub">{scopeSummary(user)}</div>
								</td>
								<td>
									<span class="badge {user.is_active ? 'badge-ok' : 'badge-neutral'}">
										{user.is_active ? 'Aktif' : 'Nonaktif'}
									</span>
								</td>
								<td class="nowrap">
									<span class="muted">{user.last_login_at ? formatDateTime(user.last_login_at) : 'Belum pernah'}</span>
								</td>
								<td style="text-align: right;">
									<button
										class="btn btn-outline btn-sm"
										type="button"
										onclick={(event) => {
											event.stopPropagation();
											openUser(user);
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
					void loadUsers();
				}}
			/>
		{:else if !loading && !error}
			<div class="pagination">
				<span class="faint" style="font-size: 12px;">Tidak ada baris untuk ditampilkan</span>
			</div>
		{/if}
	</div>

	{#if selected}
		<Drawer
			title={selected.display_name || 'Detail pengguna'}
			subtitle={selected.email || selected.id}
			onclose={closeDrawer}
		>
			{#if detailError}
				<div class="error-box" role="alert">
					<CircleExclamationPoint aria-hidden="true" />
					<span style="flex: 1;">Detail pengguna gagal dimuat: {detailError}</span>
					<button class="btn btn-outline btn-sm" type="button" onclick={() => selected && loadDetail(selected.id)}>Coba lagi</button>
				</div>
			{:else if detailLoading && !detail}
				<div aria-busy="true">
					<div class="skeleton" style="width: 100%; height: 58px;"></div>
					<div class="skeleton" style="width: 82%; height: 44px; margin-top: 18px;"></div>
					<div class="skeleton" style="width: 100%; height: 92px; margin-top: 20px;"></div>
				</div>
			{:else if detail}
				<div class="profile-head">
					<span class="avatar avatar-lg" aria-hidden="true">{initials(detail.display_name)}</span>
					<div style="min-width: 0;">
						<div style="font-size: 15px; font-weight: 700;">{detail.display_name || '—'}</div>
						<div class="faint" style="margin-top: 3px; font-size: 12px; overflow-wrap: anywhere;">{detail.email || '—'}</div>
						<div style="display: flex; gap: 6px; flex-wrap: wrap; margin-top: 8px;">
							<span class="badge {detail.role === 'admin' ? 'badge-accent' : 'badge-neutral'}">{roleLabel(detail.role)}</span>
							<span class="badge {detail.is_active ? 'badge-ok' : 'badge-neutral'}">
								{detail.is_active ? 'Aktif' : 'Nonaktif'}
							</span>
						</div>
					</div>
				</div>

				<div class="kv-grid" style="margin-top: 18px;">
					<div>
						<div class="kv-label">ID pengguna</div>
						<div class="kv-value mono">{detail.id}</div>
					</div>
					<div>
						<div class="kv-label">Scope admin</div>
						<div class="kv-value">
							{#if detail.role !== 'admin'}
								Tidak berlaku
							{:else if !detail.admin_scope || detail.admin_scope.length === 0}
								<span class="badge badge-accent">Scope penuh</span>
							{:else}
								<span style="display: flex; gap: 5px; flex-wrap: wrap;">
									{#each detail.admin_scope as scope (scope)}
										<span class="badge badge-info">{scopeLabel(scope)}</span>
									{/each}
								</span>
							{/if}
						</div>
					</div>
					<div>
						<div class="kv-label">Terdaftar</div>
						<div class="kv-value">{formatDateTime(detail.created_at)}</div>
					</div>
					<div>
						<div class="kv-label">Terakhir masuk</div>
						<div class="kv-value">{detail.last_login_at ? formatDateTime(detail.last_login_at) : 'Belum pernah'}</div>
					</div>
				</div>

				<div style="margin-top: 22px;">
					<h3 class="section-title">Identitas masuk</h3>
					{#if detail.identities.length === 0}
						<p class="muted" style="margin: 0; font-size: 13px;">Tidak ada identitas tercatat untuk akun ini.</p>
					{:else}
						{#each detail.identities as identity (identity.provider + identity.email)}
							<div class="identity-row">
								<div style="min-width: 0;">
									<div style="font-size: 13px; font-weight: 600;">{providerLabel(identity.provider)}</div>
									<div class="faint" style="margin-top: 2px; font-size: 12px; overflow-wrap: anywhere;">
										{identity.email || 'Tanpa email'}
									</div>
								</div>
								<div style="display: flex; align-items: center; gap: 6px; flex-wrap: wrap;">
									<span class="badge {identity.email_verified ? 'badge-ok' : 'badge-warn'}">
										{identity.email_verified ? 'Terverifikasi' : 'Belum terverifikasi'}
									</span>
									<span class="faint" style="font-size: 11.5px;">{formatDateTime(identity.created_at)}</span>
								</div>
							</div>
						{/each}
					{/if}
				</div>

				<div class="action-panel">
					{#if isSelf}
						<h3 class="section-title">Ubah status akun</h3>
						<p class="muted" style="margin: 0; font-size: 13px;">
							Ini akun Anda sendiri. Admin tidak dapat menonaktifkan akun yang sedang dipakai untuk masuk.
						</p>
					{:else}
						<h3 class="section-title">{detail.is_active ? 'Nonaktifkan akun' : 'Aktifkan akun'}</h3>
						<p class="muted" style="margin: 0 0 12px; font-size: 13px;">
							{detail.is_active
								? 'Akun tidak dapat masuk dan semua sesi aktifnya dicabut.'
								: 'Akun dapat masuk kembali setelah diaktifkan.'}
							Tindakan ini dicatat di audit beserta alasannya.
						</p>
						<label class="label" for="user-action-reason">Alasan</label>
						<textarea
							class="textarea"
							id="user-action-reason"
							placeholder={detail.is_active ? 'Contoh: akun dipakai untuk spam undangan' : 'Contoh: banding pengguna diterima'}
							bind:value={actionReason}
							disabled={actionBusy}
							aria-invalid={actionError ? 'true' : undefined}
							aria-describedby="user-action-help"
						></textarea>
						<p class="help" id="user-action-help">Alasan wajib diisi dan disimpan di jejak audit.</p>
						{#if actionError}
							<p class="field-error" role="alert">{actionError}</p>
						{/if}
						<button
							class="btn {detail.is_active ? 'btn-danger' : 'btn-primary'}"
							type="button"
							disabled={actionBusy || !actionReason.trim()}
							onclick={toggleActive}
							style="margin-top: 12px;"
						>
							{#if actionBusy}
								<LoaderCircle class="spin" size={16} aria-hidden="true" />
								Menyimpan…
							{:else if detail.is_active}
								<UserX size={16} aria-hidden="true" />
								Nonaktifkan akun
							{:else}
								<UserCheck size={16} aria-hidden="true" />
								Aktifkan akun
							{/if}
						</button>
					{/if}
				</div>
			{/if}

			{#snippet footer()}
				<button class="btn btn-outline" type="button" onclick={closeDrawer}>Tutup</button>
			{/snippet}
		</Drawer>
	{/if}
{/if}
