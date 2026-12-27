<script lang="ts">
	import { UserPlus, Pencil, Trash2, X, Check, Users, CloudOff } from '@lucide/svelte';
	import { goto } from '$app/navigation';
	import AppShell from '#lib/components/AppShell.svelte';
	import { app } from '#lib/state.svelte.ts';
	import { Service, errMessage, type PatientView, type PatientInput } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { initials, relationLabel, patientSub, shortDate } from '#lib/utils.ts';

	let sheetOpen = $state(false);
	let editID = $state('');
	let editIsSelf = $state(false);
	let displayName = $state('');
	let relation = $state('child');
	let birthDate = $state('');
	let sex = $state('');
	let formError = $state('');
	let busy = $state(false);
	let deleteTarget = $state<PatientView | null>(null);

	const relations = ['child', 'parent', 'spouse', 'sibling', 'friend', 'cadre', 'other'];

	function openNew() {
		editID = '';
		editIsSelf = false;
		displayName = '';
		relation = 'child';
		birthDate = '';
		sex = '';
		formError = '';
		sheetOpen = true;
	}

	function openEdit(p: PatientView) {
		editID = p.id;
		editIsSelf = p.isSelf;
		displayName = p.displayName;
		relation = p.relation;
		birthDate = p.birthDate;
		sex = p.sex;
		formError = '';
		sheetOpen = true;
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		formError = '';
		if (!displayName.trim()) {
			formError = 'Nama pasien wajib diisi.';
			return;
		}
		busy = true;
		try {
			const input: PatientInput = {
				id: editID,
				displayName: displayName.trim(),
				birthDate,
				sex,
				relation: editIsSelf ? 'self' : relation,
				timezone: app.settings?.timezone ?? 'Asia/Jakarta'
			};
			await Service.SavePatient(input);
			toasts.ok(editID ? 'Profil diperbarui.' : 'Profil ditambahkan.');
			sheetOpen = false;
			await app.refresh();
		} catch (e) {
			formError = errMessage(e);
		} finally {
			busy = false;
		}
	}

	async function choose(p: PatientView) {
		try {
			await app.switchPatient(p.id);
			toasts.ok(`Profil aktif: ${p.displayName}`);
		} catch (e) {
			toasts.err(errMessage(e));
		}
	}

	async function doDelete() {
		if (!deleteTarget) return;
		busy = true;
		try {
			await Service.DeletePatient(deleteTarget.id);
			toasts.ok('Profil dihapus.');
			deleteTarget = null;
			await app.refresh();
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>Profil pasien · MedHabit</title></svelte:head>

<AppShell title="Profil pasien" back="/settings" noNav>
	<div class="page-head">
		<h1>Profil pasien</h1>
		<p class="sub">Satu profil untuk diri sendiri, ditambah profil keluarga yang Anda rawat.</p>
	</div>

	{#if !app.authenticated}
		<div class="notice notice-info">
			<CloudOff size={18} aria-hidden="true" class="ic" />
			<div>
				<p><b>Mode lokal.</b> Profil di perangkat ini belum tersinkron. Undang akun pendamping butuh akun MedHabit yang tersinkron.</p>
			</div>
		</div>
	{/if}

	<div class="med-list">
		{#each app.patients as p (p.id)}
			<div class="card" class:card-primary={p.id === app.activePatientId}>
				<div class="row-start" style="align-items:center">
					<span class="avatar">{initials(p.displayName)}</span>
					<div class="grow">
						<div class="dose-name">{p.displayName} {#if p.isSelf}<span class="chip chip-primary">Saya</span>{/if}</div>
						<div class="dose-meta">
							{patientSub(p)}{#if p.birthDate} · {shortDate(p.birthDate)}{/if}
						</div>
					</div>
					<div class="row">
						{#if p.id !== app.activePatientId}
							<button class="btn btn-secondary btn-sm" type="button" onclick={() => choose(p)}>Pilih</button>
						{:else}
							<span class="chip chip-ok"><Check size={14} aria-hidden="true" /> Aktif</span>
						{/if}
					</div>
				</div>
				<div class="divider"></div>
				<div class="row">
					<button class="btn btn-ghost btn-sm" type="button" onclick={() => openEdit(p)}>
						<Pencil size={17} aria-hidden="true" /> Ubah
					</button>
					{#if !p.isSelf}
						<button class="btn btn-ghost btn-sm danger-link" type="button" onclick={() => (deleteTarget = p)}>
							<Trash2 size={17} aria-hidden="true" /> Hapus
						</button>
					{/if}
				</div>
			</div>
		{/each}
	</div>

	<button class="btn btn-primary btn-block" type="button" onclick={() => goto('/care')}>
		<Users size={19} aria-hidden="true" /> Undang akun pendamping
	</button>
	<button class="btn btn-secondary btn-block" type="button" onclick={openNew}>
		<UserPlus size={19} aria-hidden="true" /> Tambah profil tanpa akun
	</button>
</AppShell>

{#if sheetOpen}
	<div
		class="sheet-backdrop"
		role="dialog"
		aria-modal="true"
		aria-label={editID ? 'Ubah profil' : 'Tambah profil'}
		onclick={(e) => {
			if (e.target === e.currentTarget) sheetOpen = false;
		}}
	>
		<div class="sheet">
			<div class="sheet-head">
				<h2>{editID ? 'Ubah profil' : 'Profil pasien baru'}</h2>
				<button class="icon-btn" type="button" aria-label="Tutup" onclick={() => (sheetOpen = false)}>
					<X size={22} aria-hidden="true" />
				</button>
			</div>
			<form class="form" onsubmit={save}>
				<div class="field">
					<label class="label" for="patient-name">Nama</label>
					<input id="patient-name" class="input" maxlength="80" placeholder="Contoh: Budi" bind:value={displayName} disabled={busy} required />
				</div>
				{#if !editIsSelf}
					<div class="field">
						<label class="label" for="patient-relation">Hubungan</label>
						<select id="patient-relation" class="select" bind:value={relation} disabled={busy}>
							{#each relations as r (r)}
								<option value={r}>{relationLabel(r)}</option>
							{/each}
						</select>
					</div>
				{:else}
					<div class="notice notice-info">
						<Users size={19} aria-hidden="true" />
						<div class="grow"><p>Profil diri sendiri dipakai sebagai profil utama dan tidak bisa dihapus.</p></div>
					</div>
				{/if}
				<div class="form-grid-2">
					<div class="field">
						<label class="label" for="patient-birth">Tanggal lahir <span class="optional">opsional</span></label>
						<input id="patient-birth" class="input" type="date" bind:value={birthDate} disabled={busy} />
					</div>
					<div class="field">
						<label class="label" for="patient-sex">Jenis kelamin <span class="optional">opsional</span></label>
						<select id="patient-sex" class="select" bind:value={sex} disabled={busy}>
							<option value="">Tidak disebutkan</option>
							<option value="female">Perempuan</option>
							<option value="male">Laki-laki</option>
							<option value="unknown">Lainnya</option>
						</select>
					</div>
				</div>
				{#if formError}<p class="field-error" role="alert">{formError}</p>{/if}
				<div class="btn-row">
					<button class="btn btn-secondary" type="button" onclick={() => (sheetOpen = false)} disabled={busy}>Batal</button>
					<button class="btn btn-primary" type="submit" disabled={busy}>{busy ? 'Menyimpan…' : 'Simpan profil'}</button>
				</div>
			</form>
		</div>
	</div>
{/if}

{#if deleteTarget}
	<div
		class="sheet-backdrop"
		role="dialog"
		aria-modal="true"
		aria-label="Hapus profil"
		onclick={(e) => {
			if (e.target === e.currentTarget) deleteTarget = null;
		}}
	>
		<div class="sheet">
			<div class="sheet-head">
				<h2>Hapus profil {deleteTarget.displayName}?</h2>
				<button class="icon-btn" type="button" aria-label="Tutup" onclick={() => (deleteTarget = null)}>
					<X size={22} aria-hidden="true" />
				</button>
			</div>
			<p class="help">Obat, catatan, dan riwayat milik profil ini ikut dihapus dari perangkat.</p>
			<div class="btn-row" style="margin-top:0.9rem">
				<button class="btn btn-secondary" type="button" onclick={() => (deleteTarget = null)}>Batal</button>
				<button class="btn btn-danger" type="button" onclick={doDelete} disabled={busy}>Hapus</button>
			</div>
		</div>
	</div>
{/if}
