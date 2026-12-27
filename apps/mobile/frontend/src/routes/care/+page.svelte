<script lang="ts">
	import { onMount } from 'svelte';
	import {
		Users,
		UserPlus,
		QrCode,
		ChevronRight,
		ShieldCheck,
		Trash2,
		RefreshCw,
		Link2,
		X
	} from '@lucide/svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import { app } from '#lib/state.svelte.ts';
	import { Service, errMessage, type CareLinkView, type CarePatientView } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { initials, careRoleLabel, careRoleDesc, careLinkStatusLabel } from '#lib/utils.ts';

	let links = $state<CareLinkView[]>([]);
	let carePatients = $state<CarePatientView[]>([]);
	let loading = $state(false);
	let error = $state('');
	let busyID = $state('');
	let revokeTarget = $state<CareLinkView | null>(null);
	let online = $state(true);

	let active = $derived(app.activePatient);
	let ownerLinks = $derived(active ? links.filter((l) => l.patientId === active?.id) : []);
	let pendingLinks = $derived(ownerLinks.filter((l) => l.status === 'pending'));
	let acceptedLinks = $derived(ownerLinks.filter((l) => l.status === 'accepted'));
	let supported = $derived(carePatients.filter((p) => !p.isOwner));

	onMount(() => {
		online = navigator.onLine;
		const goOnline = () => (online = true);
		const goOffline = () => (online = false);
		window.addEventListener('online', goOnline);
		window.addEventListener('offline', goOffline);
		if (app.authenticated) void load();
		return () => {
			window.removeEventListener('online', goOnline);
			window.removeEventListener('offline', goOffline);
		};
	});

	async function load() {
		if (!app.authenticated) return;
		loading = true;
		error = '';
		try {
			const [l, p] = await Promise.all([Service.CareLinks(), Service.CarePatients()]);
			links = l ?? [];
			carePatients = p ?? [];
		} catch (e) {
			error = errMessage(e);
		} finally {
			loading = false;
		}
	}

	async function changeRole(link: CareLinkView, role: string) {
		if (role === link.role) return;
		busyID = link.id;
		try {
			const updated = await Service.CareUpdateLinkRole(link.id, role);
			links = links.map((x) => (x.id === updated.id ? updated : x));
			toasts.ok('Izin pendamping diperbarui.');
		} catch (e) {
			toasts.err(errMessage(e));
			links = [...links];
		} finally {
			busyID = '';
		}
	}

	async function revoke() {
		if (!revokeTarget) return;
		const target = revokeTarget;
		busyID = target.id;
		try {
			await Service.CareRevokeLink(target.id);
			links = links.filter((x) => x.id !== target.id);
			revokeTarget = null;
			toasts.ok(target.status === 'pending' ? 'Undangan dibatalkan.' : 'Akses pendamping dicabut.');
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			busyID = '';
		}
	}
</script>

<svelte:head><title>Pendamping · MedHabit</title></svelte:head>

<AppShell title="Pendamping" active="care">
	<div class="page-head">
		<h1>Pendamping</h1>
		<p class="sub">Undang akun lain untuk membantu merawat pasien.</p>
	</div>

	{#if !app.authReady}
		<div class="card empty-state">
			<p>Memeriksa sesi akun…</p>
		</div>
	{:else if !app.authenticated}
		<div class="invite-gate">
			<div class="invite-gate-icon"><ShieldCheck size={26} aria-hidden="true" /></div>
			<h2>Masuk akun untuk memakai undangan</h2>
			<p>Undangan akun butuh sinkronisasi ke server. Data yang tersimpan di perangkat tetap aman setelah Anda masuk.</p>
			<a class="btn btn-primary btn-block" href="/account">Masuk atau buat akun</a>
		</div>
	{:else}
		{#if !online}
			<div class="notice notice-info">
				<span class="ic"><RefreshCw size={18} aria-hidden="true" /></span>
				<div>
					<b>Kamu sedang offline</b>
					<p>Undangan dan data pendamping butuh koneksi internet. Sambungkan lalu muat ulang.</p>
				</div>
			</div>
		{/if}

		{#if error}
			<div class="notice notice-warn">
				<span class="ic"><RefreshCw size={18} aria-hidden="true" /></span>
				<div>
					<b>Data pendamping belum termuat</b>
					<p>{error}</p>
				</div>
			</div>
		{/if}

		<section class="stack-sm">
			<div class="card invite-card">
				<div class="invite-head">
					<span class="avatar"><Users size={20} aria-hidden="true" /></span>
					<div class="grow">
						<h2>Undang akun pendamping</h2>
						<p>Pilih peran lalu bagikan kode enam karakter atau QR. Undangan berlaku 15 menit dan hanya bisa dipakai sekali.</p>
					</div>
				</div>
				{#if active}
					<a class="btn btn-primary btn-block" href={`/care/invite?patient=${active.id}`}>
						<UserPlus size={19} aria-hidden="true" /> Undang untuk {active.displayName}
					</a>
					<a class="btn btn-secondary btn-block" href="/care/accept">
						<QrCode size={19} aria-hidden="true" /> Terima undangan
					</a>
				{:else}
					<p class="help">Belum ada profil pasien. Tambahkan profil dulu sebelum mengundang.</p>
					<a class="btn btn-primary btn-block" href="/patients">Tambah profil pasien</a>
				{/if}
			</div>
		</section>

		<section class="stack-sm">
			<div class="section-head">
				<h2>Undangan dan akses</h2>
				{#if loading}
					<span class="count">Memuat…</span>
				{:else}
					<span class="count">{ownerLinks.length} tautan</span>
				{/if}
			</div>
			{#if !active}
				<p class="muted">Pilih profil pasien untuk melihat undangan dan aksesnya.</p>
			{:else if ownerLinks.length === 0}
				<div class="card empty-state">
					<span class="ic"><Link2 size={26} aria-hidden="true" /></span>
					<p>Belum ada undangan untuk {active.displayName}. Undangan yang masih menunggu dan pendamping aktif akan tampil di sini.</p>
				</div>
			{:else}
				<div class="pend-list">
					{#each ownerLinks as link (link.id)}
						<div class="card pend-card">
							<div class="pend-top">
								<span class="avatar">{initials(link.caregiverName || link.inviteEmail || 'P')}</span>
								<div class="grow">
									<div class="pend-name">{link.caregiverName || link.inviteEmail || 'Pendamping'}</div>
									<div class="pend-rel">{careLinkStatusLabel(link.status)} · {link.relation || 'Keluarga'}</div>
								</div>
								<span class="chip" class:chip-ok={link.status === 'accepted'} class:chip-warn={link.status === 'pending'}>
									{careLinkStatusLabel(link.status)}
								</span>
							</div>
							{#if link.status === 'accepted'}
								<div class="invite-role-line">
									<span class="ic"><ShieldCheck size={16} aria-hidden="true" /></span>
									<span><b>{careRoleLabel(link.role)}</b>. {careRoleDesc(link.role)}</span>
								</div>
								<div class="field">
									<label class="label" for={`role-${link.id}`}>Izin pendamping</label>
									<select
										id={`role-${link.id}`}
										class="select"
										value={link.role}
										disabled={busyID === link.id}
										onchange={(e) => changeRole(link, (e.currentTarget as HTMLSelectElement).value)}
									>
										<option value="viewer">Hanya melihat</option>
										<option value="helper">Bantu catat minum</option>
										<option value="manager">Kelola jadwal obat</option>
									</select>
								</div>
							{:else}
								<p class="help">Bagikan kode atau QR yang tampil saat undangan dibuat. Undangan berakhir dalam 15 menit.</p>
							{/if}
							<div class="btn-row">
								<button class="btn btn-ghost btn-sm danger-link" type="button" disabled={busyID === link.id} onclick={() => (revokeTarget = link)}>
									<Trash2 size={17} aria-hidden="true" /> {link.status === 'pending' ? 'Batalkan undangan' : 'Cabut akses'}
								</button>
							</div>
						</div>
					{/each}
				</div>
			{/if}
		</section>

		<section class="stack-sm">
			<div class="section-head">
				<h2>Saya mendampingi</h2>
				<span class="count">{supported.length} pasien</span>
			</div>
			{#if supported.length === 0}
				<div class="card empty-state">
					<span class="ic"><Users size={26} aria-hidden="true" /></span>
					<p>Belum ada pasien yang Anda dampingi. Terima undangan dari pemilik profil untuk mulai membantu.</p>
					<a class="btn btn-primary btn-block" href="/care/accept">
						<QrCode size={19} aria-hidden="true" /> Terima undangan
					</a>
				</div>
			{:else}
				<div class="pend-list">
					{#each supported as p (p.id)}
						<a class="card pend-card" href={`/care/patient/${p.id}`}>
							<div class="pend-top">
								<span class="avatar">{initials(p.displayName)}</span>
								<div class="grow">
									<div class="pend-name">{p.displayName}</div>
									<div class="pend-rel">{careRoleLabel(p.role)} · {p.relation || 'Keluarga'}</div>
								</div>
								<ChevronRight size={19} aria-hidden="true" />
							</div>
							<div class="row row-wrap">
								{#if p.adherence7d !== null}
									<span class="chip chip-info">Kepatuhan 7 hari {p.adherence7d}%</span>
								{:else}
									<span class="chip chip-muted">Belum ada data 7 hari</span>
								{/if}
							</div>
						</a>
					{/each}
				</div>
			{/if}
		</section>

		<div class="privacy-note">
			<span class="ic"><ShieldCheck size={17} aria-hidden="true" /></span>
			<span>Catatan pribadi obat tidak pernah dikirim ke pendamping. Pemilik profil bisa mengubah izin atau mencabut akses kapan saja.</span>
		</div>
	{/if}
</AppShell>

{#if revokeTarget}
	<div
		class="sheet-backdrop"
		role="dialog"
		aria-modal="true"
		aria-label={revokeTarget.status === 'pending' ? 'Batalkan undangan' : 'Cabut akses'}
		onclick={(e) => {
			if (e.target === e.currentTarget) revokeTarget = null;
		}}
	>
		<div class="sheet">
			<div class="sheet-head">
				<h2>{revokeTarget.status === 'pending' ? 'Batalkan undangan?' : 'Cabut akses pendamping?'}</h2>
				<button class="icon-btn" type="button" aria-label="Tutup" onclick={() => (revokeTarget = null)}>
					<X size={22} aria-hidden="true" />
				</button>
			</div>
			<p class="help">
				{#if revokeTarget.status === 'pending'}
					Kode dan QR undangan ini langsung tidak berlaku.
				{:else}
					{revokeTarget.caregiverName || revokeTarget.inviteEmail || 'Pendamping'} tidak lagi bisa melihat atau mencatat data {revokeTarget.patientName}.
				{/if}
			</p>
			<div class="btn-row">
				<button class="btn btn-danger btn-block" type="button" disabled={busyID === revokeTarget.id} onclick={revoke}>
					{revokeTarget.status === 'pending' ? 'Batalkan undangan' : 'Cabut akses'}
				</button>
				<button class="btn btn-secondary btn-block" type="button" onclick={() => (revokeTarget = null)}>Kembali</button>
			</div>
		</div>
	</div>
{/if}
