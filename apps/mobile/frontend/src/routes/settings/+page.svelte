<script lang="ts">
	import { Sun, Moon, Type, Clock, Bell, Users, ChevronRight, Info, Database, Save, Cloud, CloudOff } from '@lucide/svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import { app } from '#lib/state.svelte.ts';
	import { theme } from '#lib/theme.svelte.ts';
	import { Service, errMessage, type SettingsView } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import Logo from '#lib/components/Logo.svelte';
	import Time24Input from '#lib/components/Time24Input.svelte';

	let timezone = $state(app.settings?.timezone ?? 'Asia/Jakarta');
	let quietStart = $state(app.settings?.quietStart ?? '21:30');
	let quietEnd = $state(app.settings?.quietEnd ?? '06:00');
	let advanceMinutes = $state(app.settings?.advanceMinutes ?? 0);
	let refillReminder = $state(app.settings?.refillReminder ?? true);
	let saving = $state(false);
	let error = $state('');

	async function save() {
		saving = true;
		error = '';
		try {
			const input: SettingsView = {
				timezone,
				quietStart,
				quietEnd,
				advanceMinutes,
				refillReminder,
				onboarded: true,
				activePatientId: app.activePatientId
			};
			const saved = await Service.SaveSettings(input);
			if (app.boot) app.boot.settings = saved;
			toasts.ok('Pengaturan disimpan.');
		} catch (e) {
			error = errMessage(e);
			toasts.err(error);
		} finally {
			saving = false;
		}
	}
</script>

<svelte:head><title>Pengaturan · MedHabit</title></svelte:head>

<AppShell title="Pengaturan" back="/today" noNav>
	<div class="page-head">
		<h1>Pengaturan</h1>
		<p class="sub">Berlaku untuk perangkat ini.</p>
	</div>

	<section class="stack-sm">
		<div class="section-head"><h2>Akun</h2></div>
		<a class="setting-row" href="/account">
			<span class="setting-main">
				{#if app.authenticated}
					<Cloud size={21} aria-hidden="true" />
				{:else}
					<CloudOff size={21} aria-hidden="true" />
				{/if}
				<span class="setting-copy">
					<b>{app.authenticated ? 'Tersambung ke akun' : 'Mode lokal'}</b>
					<span>{app.authenticated ? (app.auth?.email ?? 'Sinkron aktif') : 'Pasang akun untuk cadangan dan sinkron'}</span>
				</span>
			</span>
			<ChevronRight size={19} aria-hidden="true" />
		</a>
	</section>

	<section class="stack-sm">
		<div class="section-head"><h2>Tampilan</h2></div>
		<div class="card">
			<div class="field">
				<span class="label">Tema</span>
				<div class="segmented" role="tablist" aria-label="Tema">
					<button class:active={theme.mode === 'light'} class="seg-btn" type="button" role="tab" aria-selected={theme.mode === 'light'} onclick={() => theme.setMode('light')}>
						<Sun size={17} aria-hidden="true" style="display:inline;vertical-align:-3px;margin-right:0.25rem" /> Terang
					</button>
					<button class:active={theme.mode === 'dark'} class="seg-btn" type="button" role="tab" aria-selected={theme.mode === 'dark'} onclick={() => theme.setMode('dark')}>
						<Moon size={17} aria-hidden="true" style="display:inline;vertical-align:-3px;margin-right:0.25rem" /> Gelap
					</button>
				</div>
			</div>
			<div class="divider"></div>
			<div class="field">
				<span class="label">Ukuran teks</span>
				<div class="segmented" role="tablist" aria-label="Ukuran teks">
					<button class:active={theme.textSize === 'normal'} class="seg-btn" type="button" role="tab" aria-selected={theme.textSize === 'normal'} onclick={() => theme.setTextSize('normal')}>
						<Type size={17} aria-hidden="true" style="display:inline;vertical-align:-3px;margin-right:0.25rem" /> Normal
					</button>
					<button class:active={theme.textSize === 'large'} class="seg-btn" type="button" role="tab" aria-selected={theme.textSize === 'large'} onclick={() => theme.setTextSize('large')}>
						<Type size={19} aria-hidden="true" style="display:inline;vertical-align:-3px;margin-right:0.25rem" /> Besar
					</button>
				</div>
				<p class="help">Ukuran besar memperbesar teks dan tombol di seluruh aplikasi.</p>
			</div>
		</div>
	</section>

	<section class="stack-sm">
		<div class="section-head"><h2>Profil & pengingat</h2></div>
		<div class="card">
			<a class="setting-row" href="/patients">
				<span class="setting-main">
					<Users size={21} aria-hidden="true" />
					<span class="setting-copy">
						<b>Profil pasien</b>
						<span>{app.patients.length} profil · sedang aktif: {app.activePatient?.displayName ?? '-'}</span>
					</span>
				</span>
				<ChevronRight size={19} aria-hidden="true" />
			</a>
			<a class="setting-row" href="/care">
				<span class="setting-main">
					<Users size={21} aria-hidden="true" />
					<span class="setting-copy">
						<b>Pendamping</b>
						<span>Undang akun dan dampingi pasien yang terhubung.</span>
					</span>
				</span>
				<ChevronRight size={19} aria-hidden="true" />
			</a>
			<div class="setting-row" style="flex-direction:column;align-items:stretch;gap:0.35rem">
				<span class="setting-main">
					<Clock size={21} aria-hidden="true" />
					<span class="setting-copy"><b>Zona waktu</b><span>Dipakai untuk jadwal harian pasien aktif.</span></span>
				</span>
				<select class="select" aria-label="Zona waktu" bind:value={timezone} disabled={saving}>
					<option value="Asia/Jakarta">WIB · Asia/Jakarta</option>
					<option value="Asia/Makassar">WITA · Asia/Makassar</option>
					<option value="Asia/Jayapura">WIT · Asia/Jayapura</option>
				</select>
			</div>
			<div class="setting-row" style="flex-direction:column;align-items:stretch;gap:0.35rem">
				<span class="setting-main">
					<Bell size={21} aria-hidden="true" />
					<span class="setting-copy"><b>Jam tenang</b><span>Pengingat tidak berbunyi pada rentang ini.</span></span>
				</span>
				<div class="form-row">
					<div class="field">
						<label class="label" for="quiet-start">Mulai</label>
						<Time24Input
							inputId="quiet-start"
							value={quietStart}
							ariaLabel="Jam tenang mulai"
							disabled={saving}
							onValueChange={(value) => (quietStart = value)}
						/>
					</div>
					<div class="field">
						<label class="label" for="quiet-end">Selesai</label>
						<Time24Input
							inputId="quiet-end"
							value={quietEnd}
							ariaLabel="Jam tenang selesai"
							disabled={saving}
							onValueChange={(value) => (quietEnd = value)}
						/>
					</div>
				</div>
			</div>
			<div class="setting-row" style="flex-direction:column;align-items:stretch;gap:0.35rem">
				<span class="setting-main">
					<Clock size={21} aria-hidden="true" />
					<span class="setting-copy"><b>Pengingat lebih awal</b><span>Berapa menit sebelum jadwal, 0 = tepat waktu.</span></span>
				</span>
				<input class="input" type="number" min="0" max="120" aria-label="Pengingat lebih awal (menit)" bind:value={advanceMinutes} disabled={saving} />
			</div>
			<div class="toggle-row">
				<span class="setting-main">
					<Bell size={21} aria-hidden="true" />
					<span class="setting-copy"><b>Pengingat stok menipis</b><span>Berlaku untuk obat yang punya ambang stok.</span></span>
				</span>
				<button
					class="switch"
					type="button"
					role="switch"
					aria-checked={refillReminder}
					aria-label="Pengingat stok menipis"
					onclick={() => (refillReminder = !refillReminder)}
				></button>
			</div>
			{#if error}<p class="field-error" role="alert" style="margin-top:0.6rem">{error}</p>{/if}
			<button class="btn btn-primary btn-block" type="button" onclick={save} disabled={saving} style="margin-top:0.7rem">
				<Save size={19} aria-hidden="true" /> {saving ? 'Menyimpan…' : 'Simpan pengaturan'}
			</button>
		</div>
	</section>

	<section class="stack-sm">
		<div class="section-head"><h2>Tentang</h2></div>
		<div class="card">
			<div class="row-start" style="align-items:center">
				<Logo width={58} />
				<div class="grow">
					<div class="dose-name">MedHabit</div>
					<div class="tiny muted">Versi {app.boot?.version ?? '-'}</div>
				</div>
			</div>
			<div class="divider"></div>
			<div class="row-start">
				<Database size={20} aria-hidden="true" />
				<div class="grow">
					<b style="font-size:0.93rem">{app.authenticated ? 'Mode akun' : 'Mode lokal'}</b>
					<p class="tiny muted">
						{#if app.authenticated}
							Data tersimpan di perangkat dan disinkronkan ke akun {app.auth?.email ?? ''}.
						{:else}
							Semua profil, obat, catatan, dan riwayat tersimpan di perangkat ini. Tidak ada data yang dikirim ke server.
						{/if}
					</p>
				</div>
			</div>
			<div class="notice notice-info" style="margin-top:0.7rem">
				<Info size={19} aria-hidden="true" />
				<div class="grow"><p>Akun bisa dipasang kapan saja dari Pengaturan lalu Akun. Data lokal akan diunggah ke akun tersebut.</p></div>
			</div>
		</div>
	</section>
</AppShell>
