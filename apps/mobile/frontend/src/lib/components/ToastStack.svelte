<script lang="ts">
	import { toasts } from '#lib/toast.svelte.ts';
</script>

{#if toasts.items.length > 0}
	<div class="toast-stack" aria-live="polite" aria-atomic="false">
		{#each toasts.items as t (t.id)}
			<div class="toast" class:err={t.type === 'err'} role="status">{t.message}</div>
		{/each}
	</div>
{/if}

<style>
	.toast-stack {
		position: fixed;
		left: 50%;
		bottom: calc(var(--nav-h) + 1rem + env(safe-area-inset-bottom, 0px));
		transform: translateX(-50%);
		z-index: 120;
		display: flex;
		flex-direction: column;
		gap: 0.45rem;
		width: min(420px, calc(100vw - 2rem));
		pointer-events: none;
	}
	.toast-stack .toast {
		position: static;
		transform: none;
		max-width: none;
		width: 100%;
	}
</style>
