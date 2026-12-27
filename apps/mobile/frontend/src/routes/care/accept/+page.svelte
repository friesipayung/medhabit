<script lang="ts">
	import { onMount } from 'svelte';
	import { page } from '$app/state';
	import { ShieldCheck, Check, X, RefreshCw, UserPlus } from '@lucide/svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import InviteCodeInput from '#lib/components/InviteCodeInput.svelte';
	import QRScanner from '#lib/components/QRScanner.svelte';
	import { app } from '#lib/state.svelte.ts';
	import { Service, errMessage, type CareInvitePreview } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { careRoleLabel, careRoleDesc, relationLabel } from '#lib/utils.ts';

	let code = $state('');
	let token = $state('');
	let preview = $state<CareInvitePreview | null>(null);
	let busy = $state(false);
	let resolving = $state(false);
	let error = $state('');
	let result = $state<'' | 'accepted' | 'rejected'>('');
	let resultPatient = $state('');
	let resultPatientID = $state('');

	onMount(() => {
		const fromLink = page.url.searchParams.get('token') ?? '';
		if (fromLink) {
			token = fromLink;
			void resolveToken(fromLink);
		}
	});

	async function resolveToken(value: string) {
		await resolveWith('', value);
	}

	async function resolveWith(codeValue: string, tokenValue: string) {
		resolving = true;
		error = '';
		preview = null;
		try {
			preview = await Service.CareInviteResolve(codeValue, tokenValue);
		} catch (e) {
			error = errMessage(e);
		} finally {
			resolving = false;
		}
	}

	async function accept() {
		if (!preview) return;
		busy = true;
		try {
			await Service.CareInviteAccept(code, token);
			resultPatient = preview.patientName;
			resultPatientID = preview.patientId;
			result = 'accepted';
			preview = null;
			code = '';
			token = '';
			toasts.ok(`Undangan diterima. Anda sekarang mendampingi ${resultPatient}.`);
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			busy = false;
		}
	}

	async function reject() {
		if (!preview) return;
		busy = true;
		try {
			await Service.CareInviteReject(code, token);
			resultPatient = preview.patientName;
			result = 'rejected';
			preview = null;
			code = '';
			token = '';
			toasts.ok('Undangan ditolak.');
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			busy = false;
		}
	}

</script>

<svelte:head><title>Terima undangan · MedHabit</title></svelte:head>

<AppShell title="Terima undangan" back="/care" noNav>
	<div class="page-head">
		<h1>Terima undangan</h1>
		<p class="sub">Pindai QR atau masukkan kode enam karakter dari pemilik profil.</p>
	</div>

	{#if !app.authenticated}
		<div class="invite-gate">
			<div class="invite-gate-icon"><ShieldCheck size={26} aria-hidden="true" /></div>
			<h2>Masuk akun untuk menerima undangan</h2>
			<p>Undangan akun butuh sinkronisasi ke server. Data yang tersimpan di perangkat tetap aman setelah Anda masuk.</p>
			<a class="btn btn-primary btn-block" href="/account">Masuk atau buat akun</a>
		</div>
	{:else if preview}
		<div class="card invite-preview">
			<div class="row-start" style="align-items:center">
				<span class="avatar"><UserPlus size={20} aria-hidden="true" /></span>
				<div class="grow">
					<div class="dose-name">{preview.patientName}</div>
					<div class="dose-meta">Diundang oleh {preview.ownerName}</div>
				</div>
			</div>
			<div class="invite-preview-row">
				<span class="k">Hubungan</span>
				<span class="v">{relationLabel(preview.relation || preview.ownerRelation)}</span>
			</div>
			<div class="invite-preview-row">
				<span class="k">Peran Anda</span>
				<span class="v">{careRoleLabel(preview.role)}</span>
			</div>
			<div class="invite-role-line">
				<span class="ic"><ShieldCheck size={16} aria-hidden="true" /></span>
				<span>{careRoleDesc(preview.role)}</span>
			</div>
			<p class="help">Undangan ini hanya bisa dipakai satu kali. Setelah diterima, pasien muncul di menu Pendamping.</p>
		</div>

		<div class="btn-row">
			<button class="btn btn-primary btn-block btn-lg" type="button" disabled={busy} onclick={accept}>
				<Check size={19} aria-hidden="true" /> Terima undangan
			</button>
			<button class="btn btn-secondary btn-block" type="button" disabled={busy} onclick={reject}>
				<X size={18} aria-hidden="true" /> Tolak undangan
			</button>
			<button class="btn btn-ghost btn-block" type="button" disabled={busy} onclick={() => (preview = null)}>
				Kembali
			</button>
		</div>
	{:else if result === 'accepted'}
		<div class="card invite-result">
			<span class="invite-result-icon ok"><Check size={28} aria-hidden="true" /></span>
			<h2>Terhubung</h2>
			<p><b>{resultPatient}</b> sekarang ada di daftar Saya mendampingi.</p>
			<a class="btn btn-primary btn-block" href={`/care/patient/${resultPatientID}`}>Buka ringkasan</a>
			<a class="btn btn-secondary btn-block" href="/care">Selesai</a>
		</div>
	{:else if result === 'rejected'}
		<div class="card invite-result">
			<span class="invite-result-icon"><X size={28} aria-hidden="true" /></span>
			<h2>Undangan ditolak</h2>
			<p><b>{resultPatient}</b> tidak ditambahkan. Pemilik profil bisa mengirim undangan baru.</p>
			<a class="btn btn-secondary btn-block" href="/care">Kembali ke pendamping</a>
		</div>
	{:else}
		{#if error}
			<div class="notice notice-warn">
				<span class="ic"><RefreshCw size={18} aria-hidden="true" /></span>
				<div><b>Undangan belum bisa dibaca</b><p>{error}</p></div>
			</div>
		{/if}

		<QRScanner onToken={(value) => { token = value; void resolveToken(value); }} />

		<div class="divider" style="margin:0.9rem 0"></div>

		<InviteCodeInput
			bind:code
			resolving={resolving}
			onResolve={(value) => { error = ''; preview = null; void resolveWith(value, ''); }}
		/>
	{/if}
</AppShell>
