<script lang="ts">
	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { page } from '$app/state';
	import QRCode from 'qrcode';
	import {
		UserPlus,
		ShieldCheck,
		Eye,
		PencilLine,
		Settings,
		Copy,
		Share2,
		Trash2,
		Clock,
		Check,
		RefreshCw
	} from '@lucide/svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import { app } from '#lib/state.svelte.ts';
	import { Service, errMessage, type CareInviteCreated } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { careRoleDesc } from '#lib/utils.ts';

	const roles = [
		{ value: 'helper', label: 'Bantu catat minum', icon: PencilLine },
		{ value: 'viewer', label: 'Hanya melihat', icon: Eye },
		{ value: 'manager', label: 'Kelola jadwal obat', icon: Settings }
	];

	let role = $state('helper');
	let relation = $state('child');
	let busy = $state(false);
	let error = $state('');
	let invite = $state<CareInviteCreated | null>(null);
	let qrData = $state('');
	let now = $state(Date.now());
	let patientID = $state('');

	const patient = $derived(app.patients.find((p) => p.id === patientID) ?? app.activePatient);
	const codeDisplay = $derived(invite ? `${invite.code.slice(0, 3)}-${invite.code.slice(3)}` : '');
	const secondsLeft = $derived(
		invite ? Math.max(0, Math.floor((new Date(invite.expiresAt).getTime() - now) / 1000)) : 0
	);
	const countdown = $derived(
		`${String(Math.floor(secondsLeft / 60)).padStart(2, '0')}:${String(secondsLeft % 60).padStart(2, '0')}`
	);

	$effect(() => {
		if (!invite) return;
		const timer = setInterval(() => (now = Date.now()), 1000);
		return () => clearInterval(timer);
	});

	onMount(() => {
		patientID = page.url.searchParams.get('patient') ?? app.activePatientId;
		if (app.authenticated && patient && patient.relation !== 'self') relation = patient.relation;
	});

	async function create() {
		if (!patient) return;
		busy = true;
		error = '';
		try {
			const created = await Service.CareInviteCreate(patient.id, role, relation, '');
			invite = created;
			qrData = await QRCode.toDataURL(created.qrPayload, {
				width: 560,
				margin: 1,
				errorCorrectionLevel: 'M',
				color: { dark: '#101418', light: '#ffffff' }
			});
			now = Date.now();
			toasts.ok('Undangan dibuat.');
		} catch (e) {
			error = errMessage(e);
		} finally {
			busy = false;
		}
	}

	async function copy(text: string, message: string) {
		try {
			await navigator.clipboard.writeText(text);
			toasts.ok(message);
		} catch {
			const area = document.createElement('textarea');
			area.value = text;
			area.style.position = 'fixed';
			area.style.opacity = '0';
			document.body.appendChild(area);
			area.select();
			const ok = document.execCommand('copy');
			area.remove();
			if (ok) toasts.ok(message);
			else toasts.err('Gagal menyalin. Salin manual dari layar.');
		}
	}

	function qrFile(): File | null {
		if (!qrData) return null;
		const comma = qrData.indexOf(',');
		if (comma < 0) return null;
		const mime = /^data:([^;]+);base64/.exec(qrData)?.[1] ?? 'image/png';
		const binary = atob(qrData.slice(comma + 1));
		const bytes = new Uint8Array(binary.length);
		for (let i = 0; i < binary.length; i++) bytes[i] = binary.charCodeAt(i);
		return new File([bytes], `medhabit-undangan-${invite?.code ?? 'kode'}.png`, { type: mime });
	}

	async function share() {
		if (!invite) return;
		const text = `Halo, saya mengundang Anda menjadi pendamping ${patient?.displayName ?? 'pasien'} di MedHabit.

Pindai QR di gambar atau masukkan kode ${codeDisplay}.
Buka MedHabit, pilih Pendamping lalu Terima undangan.
Berlaku sampai ${new Date(invite.expiresAt).toLocaleTimeString('id-ID', { hour: '2-digit', minute: '2-digit' })}.`;
		const url = invite.qrPayload;

		try {
			if (await Service.ShareInvite(text, url, qrData)) return;
		} catch {
			// lanjut ke Web Share API
		}

		const file = qrFile();
		const base = { title: 'Undangan MedHabit', text, url };
		if (navigator.share) {
			if (file) {
				const withFile = { ...base, files: [file] };
				if (navigator.canShare?.(withFile)) {
					try {
						await navigator.share(withFile);
						return;
					} catch (e) {
						if (e instanceof DOMException && e.name === 'AbortError') return;
					}
				}
			}
			try {
				await navigator.share(base);
				return;
			} catch (e) {
				if (e instanceof DOMException && e.name === 'AbortError') return;
			}
		}
		await copy(`${text}\n\n${url}`, 'Pesan undangan disalin.');
	}

	async function cancel() {
		if (!invite) return;
		busy = true;
		try {
			await Service.CareRevokeLink(invite.id);
			invite = null;
			qrData = '';
			toasts.ok('Undangan dibatalkan.');
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>Undang pendamping · MedHabit</title></svelte:head>

<AppShell title="Undang pendamping" back="/care" noNav>
	<div class="page-head invite-page-head">
		<h1>Undang akun pendamping</h1>
		<p class="sub">Bagikan kode atau QR. Berlaku 15 menit.</p>
	</div>

	{#if !app.authenticated}
		<div class="invite-gate">
			<div class="invite-gate-icon"><ShieldCheck size={26} aria-hidden="true" /></div>
			<h2>Masuk akun untuk mengundang</h2>
			<p>Undangan akun butuh sinkronisasi ke server. Data di perangkat tetap aman setelah Anda masuk.</p>
			<a class="btn btn-primary btn-block" href="/account">Masuk atau buat akun</a>
		</div>
	{:else if !patient}
		<div class="card empty-state">
			<p>Belum ada profil pasien. Tambahkan profil dulu sebelum mengundang pendamping.</p>
			<a class="btn btn-primary btn-block" href="/patients">Tambah profil pasien</a>
		</div>
	{:else if !invite}
		{#if error}
			<div class="notice notice-warn">
				<span class="ic"><RefreshCw size={18} aria-hidden="true" /></span>
				<div><b>Undangan belum dibuat</b><p>{error}</p></div>
			</div>
		{/if}

		<section class="stack-sm">
			<div class="card">
				<div class="row-start" style="align-items:center">
					<span class="avatar">{patient.displayName.slice(0, 1).toUpperCase()}</span>
					<div class="grow">
						<div class="dose-name">{patient.displayName}</div>
						<div class="dose-meta">Pasien yang akan didampingi</div>
					</div>
				</div>
			</div>
		</section>

		<section class="stack-sm">
			<div class="section-head"><h2>Pilih peran</h2></div>
			<div class="stack-sm" role="radiogroup" aria-label="Peran pendamping">
				{#each roles as r (r.value)}
					<button
						class="card role-option"
						class:card-primary={role === r.value}
						class:role-selected={role === r.value}
						type="button"
						role="radio"
						aria-checked={role === r.value}
						onclick={() => (role = r.value)}
					>
						<span class="avatar"><r.icon size={20} aria-hidden="true" /></span>
						<span class="grow">
							<span class="dose-name">{r.label}</span>
							<span class="dose-meta">{careRoleDesc(r.value)}</span>
						</span>
						{#if role === r.value}
							<span class="chip chip-ok"><Check size={14} aria-hidden="true" /> Dipilih</span>
						{/if}
					</button>
				{/each}
			</div>
			<p class="help">Pemilik profil bisa mengubah izin atau mencabut akses kapan saja.</p>
		</section>

		<section class="stack-sm">
			<div class="section-head"><h2>Hubungan dengan pasien</h2></div>
			<select class="select" aria-label="Hubungan dengan pasien" bind:value={relation}>
				<option value="child">Anak</option>
				<option value="parent">Orang tua</option>
				<option value="spouse">Pasangan</option>
				<option value="sibling">Saudara</option>
				<option value="friend">Teman</option>
				<option value="cadre">Kader</option>
				<option value="other">Lainnya</option>
			</select>
		</section>

		<button class="btn btn-primary btn-block btn-lg" type="button" disabled={busy} onclick={create}>
			{#if busy}
				Membuat undangan…
			{:else}
				<UserPlus size={19} aria-hidden="true" /> Buat undangan
			{/if}
		</button>
	{:else}
		<div class="card invite-compact-card">
			<div class="invite-qr-frame">
				{#if qrData}
					<img src={qrData} alt={`QR undangan untuk ${patient.displayName}`} width="560" height="560" />
				{:else}
					<p class="muted">Menyiapkan QR…</p>
				{/if}
			</div>
			<div class="invite-code">{codeDisplay}</div>
			<p class="invite-code-hint">Pindai QR atau masukkan kode.</p>
			<div class="invite-expiry-row">
				{#if secondsLeft > 0}
					<span class="invite-expiry"><Clock size={15} aria-hidden="true" /> Berlaku {countdown}</span>
				{:else}
					<span class="chip chip-warn">Kedaluwarsa</span>
				{/if}
			</div>
		</div>

		<div class="btn-row invite-actions">
			<button class="btn btn-primary btn-block" type="button" disabled={secondsLeft <= 0} onclick={share}>
				<Share2 size={18} aria-hidden="true" /> Bagikan
			</button>
			<button class="btn btn-secondary btn-block" type="button" disabled={secondsLeft <= 0} onclick={() => copy(codeDisplay, 'Kode undangan disalin.')}>
				<Copy size={18} aria-hidden="true" /> Salin
			</button>
			<button class="btn btn-ghost btn-block danger-link" type="button" disabled={busy} onclick={cancel}>
				<Trash2 size={18} aria-hidden="true" /> Batalkan
			</button>
			<button class="btn btn-secondary btn-block" type="button" onclick={() => goto('/care')}>Selesai</button>
		</div>
	{/if}
</AppShell>
