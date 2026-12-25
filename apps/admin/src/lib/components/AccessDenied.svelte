<script lang="ts">
	import { ShieldExclamationPoint } from '@lucide/svelte';
	import { auth, scopeLabel } from '#lib/auth.svelte.ts';

	interface Props {
		scope: string;
		label?: string;
	}

	let { scope, label = '' }: Props = $props();
	const scopeText = $derived(label || scopeLabel(scope));
</script>

<div class="card">
	<div class="empty" style="padding: 56px 20px;">
		<ShieldExclamationPoint size={30} aria-hidden="true" />
		<div>
			<p style="color: var(--color-ink); font-weight: 600; font-size: 15px;">Akses ditolak</p>
			<p style="margin-top: 6px;">
				Akun <span class="mono">{auth.user?.email ?? 'admin'}</span> tidak memiliki scope
				<span class="badge badge-neutral" style="margin-inline: 2px;">{scopeText}</span>.
				Minta admin dengan scope penuh untuk menambahkan akses tersebut.
			</p>
		</div>
		<a class="btn btn-outline" href={auth.homePath()}>Kembali ke halaman yang diizinkan</a>
	</div>
</div>
