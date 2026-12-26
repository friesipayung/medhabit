<script lang="ts">
	import { goto } from '$app/navigation';
	import { ShieldCheck, WifiOff, Bell, ArrowRight } from '@lucide/svelte';
	import { app } from '#lib/state.svelte.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { errMessage } from '#lib/api.ts';
	import Logo from '#lib/components/Logo.svelte';

	let name = $state('');
	let timezone = $state('Asia/Jakarta');
	let busy = $state(false);
	let error = $state('');

	$effect(() => {
		if (app.onboarded) {
			void goto('/today', { replaceState: true });
		}
	});

	async function submit(event: SubmitEvent) {
		event.preventDefault();
		error = '';
		if (!name.trim()) {
			error = 'Nama panggilan wajib diisi.';
			return;
		}
		busy = true;
		try {
			await app.onboard(name.trim(), timezone);
			toasts.ok('Selamat datang di MedHabit.');
			await goto('/today', { replaceState: true });
		} catch (e) {
			error = errMessage(e);
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>MedHabit: Catatan obat pribadi</title></svelte:head>

<div class="app">
	<div class="welcome-screen">
		<div class="welcome-hero">
			<Logo width={78} />
			<h1>Obat tercatat,<br />hari lebih tenang.</h1>
			<p>Pengingat dan catatan obat untuk diri sendiri maupun keluarga. Tenang, jelas, dan bisa dipakai tanpa akun.</p>
		</div>

		<div class="welcome-points">
			<div class="welcome-point">
				<ShieldCheck size={22} aria-hidden="true" />
				<div>
					<b>Mulai tanpa akun</b>
					<span>Profil dan catatan disimpan di perangkat ini.</span>
				</div>
			</div>
			<div class="welcome-point">
				<WifiOff size={22} aria-hidden="true" />
				<div>
					<b>Jalan tanpa internet</b>
					<span>Dosis tetap bisa dicatat saat sinyal hilang.</span>
				</div>
			</div>
			<div class="welcome-point">
				<Bell size={22} aria-hidden="true" />
				<div>
					<b>Pengingat dibaca manusia</b>
					<span>Bahasa sederhana, tombol besar, dan warna yang jelas.</span>
				</div>
			</div>
		</div>

		<form class="welcome-footer" onsubmit={submit}>
			<label class="field" for="onboard-name">
				<span class="label">Nama panggilan <span class="optional">muncul di aplikasi</span></span>
				<input
					id="onboard-name"
					class="input"
					autocomplete="name"
					maxlength="80"
					placeholder="Contoh: Ibu Sari"
					bind:value={name}
					disabled={busy}
				/>
			</label>
			<label class="field" for="onboard-tz">
				<span class="label">Zona waktu <span class="optional">untuk jadwal harian</span></span>
				<select id="onboard-tz" class="select" bind:value={timezone} disabled={busy}>
					<option value="Asia/Jakarta">WIB · Jakarta, Sumatera, Jawa, Kalimantan Barat</option>
					<option value="Asia/Makassar">WITA · Bali, Sulawesi, Kalimantan Timur</option>
					<option value="Asia/Jayapura">WIT · Maluku, Papua</option>
				</select>
			</label>
			{#if error}
				<p class="field-error" role="alert">{error}</p>
			{/if}
			<button class="btn btn-primary btn-lg btn-block" type="submit" disabled={busy}>
				{busy ? 'Menyiapkan…' : 'Mulai pakai MedHabit'}
				{#if !busy}<ArrowRight size={20} aria-hidden="true" />{/if}
			</button>
			<div class="welcome-auth">
				<p class="help center">Punya akun atau ingin mencadangkan data?</p>
				<div class="btn-row">
					<a class="btn btn-secondary" href="/account">Masuk</a>
					<a class="btn btn-secondary" href="/account?mode=register">Daftar</a>
				</div>
			</div>
			<p class="help center">Akun bisa dipasang kapan saja dari Pengaturan. Data lokal akan ikut dipindahkan.</p>
		</form>
	</div>
</div>
