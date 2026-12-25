<script lang="ts">
	import { StickyNote, Plus, Pencil, Trash2, X } from '@lucide/svelte';
	import AppShell from '#lib/components/AppShell.svelte';
	import { app } from '#lib/state.svelte.ts';
	import { Service, errMessage, type NoteView, type NoteInput } from '#lib/api.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { todayLocal, shortDate } from '#lib/utils.ts';

	let notes = $state<NoteView[]>([]);
	let loading = $state(true);
	let loadedFor = '';

	let sheetOpen = $state(false);
	let editID = $state('');
	let noteDate = $state(todayLocal());
	let noteKind = $state('symptom');
	let noteText = $state('');
	let sheetError = $state('');
	let busy = $state(false);
	let deleteTarget = $state<NoteView | null>(null);

	const kinds = [
		{ key: 'symptom', label: 'Gejala' },
		{ key: 'side_effect', label: 'Efek samping' },
		{ key: 'question', label: 'Pertanyaan dokter' },
		{ key: 'other', label: 'Lainnya' }
	];

	async function load(pid: string) {
		loading = true;
		try {
			notes = (await Service.ListNotes(pid)) ?? [];
			loadedFor = pid;
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			loading = false;
		}
	}

	$effect(() => {
		const pid = app.activePatientId;
		if (!pid || (loadedFor === pid && notes)) return;
		void load(pid);
	});

	function kindLabel(kind: string): string {
		return kinds.find((k) => k.key === kind)?.label ?? 'Lainnya';
	}

	function openNew() {
		editID = '';
		noteDate = todayLocal();
		noteKind = 'symptom';
		noteText = '';
		sheetError = '';
		sheetOpen = true;
	}

	function openEdit(n: NoteView) {
		editID = n.id;
		noteDate = n.date;
		noteKind = n.kind;
		noteText = n.text;
		sheetError = '';
		sheetOpen = true;
	}

	async function save(event: SubmitEvent) {
		event.preventDefault();
		if (!app.activePatientId) return;
		sheetError = '';
		if (!noteText.trim()) {
			sheetError = 'Isi catatan wajib diisi.';
			return;
		}
		busy = true;
		try {
			const payload: NoteInput = {
				id: editID,
				patientId: app.activePatientId,
				date: noteDate || todayLocal(),
				kind: noteKind,
				text: noteText.trim()
			};
			await Service.SaveNote(payload);
			toasts.ok(editID ? 'Catatan diperbarui.' : 'Catatan ditambahkan.');
			sheetOpen = false;
			await load(app.activePatientId);
		} catch (e) {
			sheetError = errMessage(e);
		} finally {
			busy = false;
		}
	}

	async function doDelete() {
		if (!deleteTarget || !app.activePatientId) return;
		busy = true;
		try {
			await Service.DeleteNote(deleteTarget.id);
			toasts.ok('Catatan dihapus.');
			deleteTarget = null;
			await load(app.activePatientId);
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			busy = false;
		}
	}
</script>

<svelte:head><title>Catatan · MedHabit</title></svelte:head>

<AppShell active="notes">
	<div class="page-head">
		<div class="row-between">
			<div>
				<h1>Catatan</h1>
				<p class="sub">{app.activePatient?.displayName ?? 'Pasien'} · gejala dan pertanyaan untuk dokter</p>
			</div>
		</div>
	</div>

	<button class="btn btn-primary btn-block" type="button" onclick={openNew}>
		<Plus size={19} aria-hidden="true" /> Tulis catatan baru
	</button>

	{#if loading && notes.length === 0}
		<div class="card center"><p class="muted">Memuat catatan…</p></div>
	{:else if notes.length === 0}
		<div class="card empty-state">
			<StickyNote size={38} aria-hidden="true" />
			<h2>Belum ada catatan</h2>
			<p>Tulis gejala, efek samping, atau pertanyaan yang ingin disampaikan saat kontrol.</p>
		</div>
	{:else}
		<div class="stack-sm">
			{#each notes as n (n.id)}
				<article class="card">
					<div class="row-between">
						<div class="row-wrap">
							<span class="chip chip-muted">{kindLabel(n.kind)}</span>
							<span class="tiny muted">{shortDate(n.date)}</span>
						</div>
						<div class="row">
							<button class="icon-btn" type="button" aria-label={`Ubah catatan ${shortDate(n.date)}`} onclick={() => openEdit(n)}>
								<Pencil size={19} aria-hidden="true" />
							</button>
							<button class="icon-btn" type="button" aria-label={`Hapus catatan ${shortDate(n.date)}`} onclick={() => (deleteTarget = n)}>
								<Trash2 size={19} aria-hidden="true" />
							</button>
						</div>
					</div>
					<p class="wrap-any" style="margin-top:0.35rem">{n.text}</p>
				</article>
			{/each}
		</div>
	{/if}
</AppShell>

{#if sheetOpen}
	<div
		class="sheet-backdrop"
		role="dialog"
		aria-modal="true"
		aria-label={editID ? 'Ubah catatan' : 'Tulis catatan'}
		onclick={(e) => {
			if (e.target === e.currentTarget) sheetOpen = false;
		}}
	>
		<div class="sheet">
			<div class="sheet-head">
				<h2>{editID ? 'Ubah catatan' : 'Catatan baru'}</h2>
				<button class="icon-btn" type="button" aria-label="Tutup" onclick={() => (sheetOpen = false)}>
					<X size={22} aria-hidden="true" />
				</button>
			</div>
			<form class="form" onsubmit={save}>
				<div class="field">
					<span class="label">Jenis catatan</span>
					<div class="choice-row">
						{#each kinds as k (k.key)}
							<button class="choice-pill" type="button" aria-pressed={noteKind === k.key} onclick={() => (noteKind = k.key)} disabled={busy}>
								{k.label}
							</button>
						{/each}
					</div>
				</div>
				<div class="field">
					<label class="label" for="note-date">Tanggal</label>
					<input id="note-date" class="input" type="date" bind:value={noteDate} disabled={busy} />
				</div>
				<div class="field">
					<label class="label" for="note-text">Isi catatan</label>
					<textarea id="note-text" class="textarea" rows="5" maxlength="4000" placeholder="Contoh: pusing setelah minum obat pagi, sejak tiga hari lalu." bind:value={noteText} disabled={busy}></textarea>
				</div>
				{#if sheetError}<p class="field-error" role="alert">{sheetError}</p>{/if}
				<div class="btn-row">
					<button class="btn btn-secondary" type="button" onclick={() => (sheetOpen = false)} disabled={busy}>Batal</button>
					<button class="btn btn-primary" type="submit" disabled={busy}>{busy ? 'Menyimpan…' : 'Simpan catatan'}</button>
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
		aria-label="Hapus catatan"
		onclick={(e) => {
			if (e.target === e.currentTarget) deleteTarget = null;
		}}
	>
		<div class="sheet">
			<div class="sheet-head">
				<h2>Hapus catatan?</h2>
				<button class="icon-btn" type="button" aria-label="Tutup" onclick={() => (deleteTarget = null)}>
					<X size={22} aria-hidden="true" />
				</button>
			</div>
			<p class="help">Catatan tanggal {shortDate(deleteTarget.date)} akan dihapus dari perangkat ini.</p>
			<div class="btn-row" style="margin-top:0.9rem">
				<button class="btn btn-secondary" type="button" onclick={() => (deleteTarget = null)}>Batal</button>
				<button class="btn btn-danger" type="button" onclick={doDelete} disabled={busy}>Hapus</button>
			</div>
		</div>
	</div>
{/if}
