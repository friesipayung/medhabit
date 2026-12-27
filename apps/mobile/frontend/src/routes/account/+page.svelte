<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { LogIn, RefreshCw, LogOut, UserRound, TriangleAlert, X, Check } from '@lucide/svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import { app } from '#lib/state.svelte.ts';
	import { errMessage } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';

	type Mode = 'login' | 'register';
	let mode = $state<Mode>('login');
	let displayName = $state('');
	let email = $state('');
	let password = $state('');
	let busy = $state(false);
	let syncing = $state(false);
	let error = $state('');
	let logoutOpen = $state(false);
	let claimOpen = $state(false);
	const serverLabel = $derived.by(() => {
		const url = app.boot?.serverUrl ?? '';
		if (!url) return '';
		try {
			return new URL(url).host;
		} catch {
			return url;
		}
	});

	onMount(() => {
		const params = new URLSearchParams(window.location.search);
		if (params.get('mode') === 'register') mode = 'register';
		void app.refreshSync();
		void app.refreshLocalData();
	});

	function choose(next: Mode) {
		mode = next;
		error = '';
	}

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		if (!email.trim() || !password) {
			error = 'Email dan kata sandi wajib diisi.';
			return;
		}
		if (mode === 'register' && !displayName.trim()) {
			error = 'Nama panggilan wajib diisi.';
			return;
		}
		if (app.hasLocalData) {
			claimOpen = true;
			return;
		}
		await execute();
	}

	async function execute() {
		claimOpen = false;
		error = '';
		busy = true;
		try {
			if (mode === 'register') {
				await app.register(displayName.trim(), email.trim(), password);
				toasts.ok('Akun dibuat. Data lokal sudah dihubungkan.');
			} else {
				await app.login(email.trim(), password);
				toasts.ok('Masuk berhasil.');
			}
			password = '';
			await goto('/today', { replaceState: true });
		} catch (e) {
			error = errMessage(e);
		} finally {
			busy = false;
		}
	}

	async function syncNow() {
		syncing = true;
		try {
			const status = await app.syncNow();
			toasts.ok(status?.pending ? 'Sinkronisasi selesai. Masih ada perubahan menunggu.' : 'Sinkronisasi selesai.');
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			syncing = false;
		}
	}

	async function confirmLogout() {
		logoutOpen = false;
		busy = true;
		try {
			await app.logout();
			toasts.ok('Sudah keluar dari akun.');
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			busy = false;
		}
	}

	async function dismiss(id: string) {
		try {
			await app.dismissConflict(id);
		} catch (e) {
			toasts.err(errMessage(e));
		}
	}

	function clockLabel(value: string): string {
		if (!value) return '-';
		const date = new Date(value);
		if (Number.isNaN(date.getTime())) return '-';
		return date.toLocaleString('id-ID', { day: 'numeric', month: 'short', hour: '2-digit', minute: '2-digit' });
	}

	function entityLabel(entity: string): string {
		const names: Record<string, string> = {
			patient: 'Profil',
			patient_note: 'Catatan',
			medication: 'Obat',
			medication_log: 'Catatan dosis',
			stock_tx: 'Stok',
			settings: 'Pengaturan'
		};
		return names[entity] ?? entity;
	}

	function conflictHint(message: string): string {
		const text = message.trim().toLowerCase();
		if (!text || text.includes('basi') || text.includes('rev') || text.includes('server')) {
			return 'Data di server lebih baru. Versi server sudah dipakai.';
		}
		return message;
	}

	const conflicts = $derived(app.conflicts ?? []);
	const conflictCount = $derived(app.sync?.conflicts ?? conflicts.length);
	const pendingCount = $derived(app.sync?.pending ?? 0);
	const reviewCount = $derived(conflicts.length);
</script>

<svelte:head><title>Akun & sinkronisasi · MedHabit</title></svelte:head>

<AppShell title="Akun" back={app.onboarded ? '/settings' : '/'} noNav>
	<div class="page-head">
		<h1>Akun & sinkronisasi</h1>
		<p class="sub">Cadangkan data ke server dan pakai di perangkat lain.</p>
	</div>

	{#if !app.authReady}
		<div class="card center">
			<p class="muted">Memeriksa sesi…</p>
		</div>
	{:else if !app.authenticated}
		<section class="stack-sm">
			<div class="card">
				<div class="segmented" role="tablist" aria-label="Pilih mode akun">
					<button class:active={mode === 'login'} class="seg-btn" type="button" role="tab" aria-selected={mode === 'login'} onclick={() => choose('login')}>
						<LogIn size={17} aria-hidden="true" style="display:inline;vertical-align:-3px;margin-right:0.25rem" /> Masuk
					</button>
					<button class:active={mode === 'register'} class="seg-btn" type="button" role="tab" aria-selected={mode === 'register'} onclick={() => choose('register')}>
						<UserRound size={17} aria-hidden="true" style="display:inline;vertical-align:-3px;margin-right:0.25rem" /> Daftar
					</button>
				</div>
				<p class="help" style="margin-top:0.6rem">
					{mode === 'login'
						? 'Data server akan diambil dan digabung dengan data di perangkat ini.'
						: 'Profil, obat, catatan, dan riwayat lokal akan diunggah ke akun baru.'}
				</p>
			</div>

			<form class="stack-sm" onsubmit={submit}>
				<div class="card">
					{#if mode === 'register'}
						<label class="field" for="account-name">
							<span class="label">Nama panggilan</span>
							<input id="account-name" class="input" autocomplete="name" maxlength="80" placeholder="Contoh: Ibu Sari" bind:value={displayName} disabled={busy} />
						</label>
					{/if}
					<label class="field" for="account-email">
						<span class="label">Email</span>
						<input id="account-email" class="input" type="email" autocomplete="email" placeholder="nama@contoh.id" bind:value={email} disabled={busy} />
					</label>
					<label class="field" for="account-password">
						<span class="label">Kata sandi</span>
						<input id="account-password" class="input" type="password" autocomplete={mode === 'login' ? 'current-password' : 'new-password'} placeholder="Minimal 8 karakter" bind:value={password} disabled={busy} />
					</label>
					{#if error}<p class="field-error" role="alert">{error}</p>{/if}
				</div>
				<button class="btn btn-primary btn-lg btn-block" type="submit" disabled={busy}>
					{busy ? 'Memproses…' : mode === 'login' ? 'Masuk' : 'Buat akun'}
				</button>
				{#if serverLabel}<p class="help center">Server: {serverLabel}</p>{/if}
			</form>
		</section>
	{:else}
		<section class="stack-sm">
			<div class="card">
				<div class="row-start" style="align-items:center">
					<span class="avatar">{app.auth?.displayName?.slice(0, 2).toUpperCase() ?? 'AK'}</span>
					<div class="grow">
						<b>{app.auth?.displayName ?? 'Akun'}</b>
						<p class="tiny muted">{app.auth?.email ?? '-'}</p>
					</div>
				</div>
				<div class="divider"></div>
				<div class="stat-list" style="margin-top:0.8rem">
					<div class="stat-tile" class:stat-err={Boolean(app.sync?.lastError)}>
						<b>{app.sync?.lastError ? 'Gagal' : 'Aktif'}</b>
						<span>{app.sync?.lastError ? 'Perlu dicek' : 'Tersambung'}</span>
					</div>
					<div class="stat-tile" class:stat-warn={pendingCount > 0}>
						<b>{pendingCount}</b>
						<span>Menunggu</span>
					</div>
					<div class="stat-tile" class:stat-err={conflictCount > 0}>
						<b>{conflictCount}</b>
						<span>Konflik</span>
					</div>
				</div>
				{#if app.sync?.lastError}
					<div class="notice notice-warn" style="margin-top:0.7rem">
						<TriangleAlert size={19} aria-hidden="true" />
						<div class="grow"><p>{app.sync.lastError}</p></div>
					</div>
				{/if}
				<p class="help" style="margin-top:0.7rem">
					Sinkron terakhir: {clockLabel(app.sync?.lastPullAt ?? '')}. Perubahan tersimpan otomatis saat internet tersedia.
				</p>
				<button class="btn btn-primary btn-block" type="button" onclick={syncNow} disabled={syncing}>
					<RefreshCw size={19} aria-hidden="true" /> {syncing ? 'Menyinkronkan…' : 'Sinkronkan sekarang'}
				</button>
			</div>
		</section>

		{#if conflicts.length > 0}
			<section class="stack-sm">
				<div class="section-head">
					<h2>Perlu ditinjau</h2>
					<span class="count">{reviewCount} konflik</span>
				</div>
				{#each conflicts as item (item.id)}
					<div class="card conflict-card">
						<div class="row-start" style="align-items:center">
							<div class="grow">
								<b>{entityLabel(item.entity)}</b>
								<p class="tiny muted">{conflictHint(item.message || '')}</p>
								<p class="tiny muted">{clockLabel(item.createdAt)}</p>
							</div>
							<button class="btn btn-secondary btn-sm" type="button" onclick={() => dismiss(item.id)}>
								<Check size={17} aria-hidden="true" /> Tandai selesai
							</button>
						</div>
					</div>
				{/each}
			</section>
		{/if}

		<section class="stack-sm">
			<div class="section-head"><h2>Keluar</h2></div>
			<div class="card">
				<p class="help">
					Keluar menghapus data akun dari perangkat ini. Data di server tetap aman.
					{#if conflicts.length > 0}
						{conflicts.length} konflik yang belum ditandai selesai ikut dihapus dari perangkat ini.
					{/if}
				</p>
				<button class="btn btn-danger btn-block" type="button" onclick={() => (logoutOpen = true)} disabled={busy}>
					<LogOut size={19} aria-hidden="true" /> Keluar dari akun
				</button>
			</div>
		</section>
	{/if}
</AppShell>

{#if claimOpen}
	<div class="sheet-backdrop" role="dialog" aria-modal="true" aria-label="Konfirmasi data lokal" onclick={(e) => { if (e.target === e.currentTarget) claimOpen = false; }}>
		<div class="sheet">
			<div class="sheet-head">
				<h2>Pakai data lokal?</h2>
				<button class="icon-btn" type="button" aria-label="Tutup" onclick={() => (claimOpen = false)}>
					<X size={22} aria-hidden="true" />
				</button>
			</div>
			<p class="help">
				{mode === 'register'
					? 'Profil, obat, catatan, dan riwayat di perangkat ini akan diunggah ke akun baru.'
					: 'Data lokal akan digabung dengan data akun. Jika ada perubahan yang bertabrakan, versi server yang dipakai.'}
			</p>
			<div class="sheet-actions">
				<button class="btn btn-secondary btn-block" type="button" onclick={() => (claimOpen = false)}>Batal</button>
				<button class="btn btn-primary btn-block" type="button" onclick={execute}>Lanjut</button>
			</div>
		</div>
	</div>
{/if}

{#if logoutOpen}
	<div class="sheet-backdrop" role="dialog" aria-modal="true" aria-label="Keluar dari akun" onclick={(e) => { if (e.target === e.currentTarget) logoutOpen = false; }}>
		<div class="sheet">
			<div class="sheet-head">
				<h2>Keluar dari akun?</h2>
				<button class="icon-btn" type="button" aria-label="Tutup" onclick={() => (logoutOpen = false)}>
					<X size={22} aria-hidden="true" />
				</button>
			</div>
			<p class="help">Pastikan semua perubahan sudah tersinkron. Perubahan yang masih menunggu akan menahan proses keluar.</p>
			<div class="sheet-actions">
				<button class="btn btn-secondary btn-block" type="button" onclick={() => (logoutOpen = false)}>Batal</button>
				<button class="btn btn-danger btn-block" type="button" onclick={confirmLogout}>Keluar</button>
			</div>
		</div>
	</div>
{/if}
