<script lang="ts">
	import { CircleCheck, CircleExclamationPoint, Info, X } from '@lucide/svelte';
	import { toasts } from '#lib/toast.svelte.ts';
</script>

{#if toasts.items.length > 0}
	<div class="toast-stack" role="status" aria-live="polite">
		{#each toasts.items as toast (toast.id)}
			<div class="toast toast-{toast.kind}">
				{#if toast.kind === 'ok'}
					<CircleCheck aria-hidden="true" />
				{:else if toast.kind === 'err'}
					<CircleExclamationPoint aria-hidden="true" />
				{:else}
					<Info aria-hidden="true" />
				{/if}
				<span style="flex: 1; min-width: 0;">{toast.message}</span>
				<button
					type="button"
					class="btn btn-ghost btn-sm"
					style="min-height: 24px; padding: 2px;"
					aria-label="Tutup notifikasi"
					onclick={() => toasts.dismiss(toast.id)}
				>
					<X size={14} aria-hidden="true" />
				</button>
			</div>
		{/each}
	</div>
{/if}
