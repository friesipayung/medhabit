<script lang="ts">
	import { onMount, type Snippet } from 'svelte';
	import { X } from '@lucide/svelte';

	interface Props {
		title: string;
		subtitle?: string;
		onclose: () => void;
		children: Snippet;
		footer?: Snippet;
	}

	let { title, subtitle = '', onclose, children, footer }: Props = $props();
	let closeBtn: HTMLButtonElement | undefined = $state();
	let previousFocus: HTMLElement | null = null;
	const titleId = `drawer-title-${Math.random().toString(36).slice(2, 8)}`;

	onMount(() => {
		previousFocus = document.activeElement instanceof HTMLElement ? document.activeElement : null;
		const prevOverflow = document.body.style.overflow;
		document.body.style.overflow = 'hidden';
		closeBtn?.focus();
		return () => {
			document.body.style.overflow = prevOverflow;
			previousFocus?.focus();
		};
	});

	function onKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape') {
			event.preventDefault();
			onclose();
		}
	}
</script>

<svelte:window onkeydown={onKeydown} />

<div class="drawer-overlay" aria-hidden="true" onclick={onclose}></div>
<div class="drawer" role="dialog" aria-modal="true" aria-labelledby={titleId}>
	<div class="drawer-head">
		<div style="min-width: 0;">
			<h2 id={titleId} style="margin: 0; font-size: 17px; font-weight: 700; letter-spacing: -0.02em;">
				{title}
			</h2>
			{#if subtitle}
				<p class="muted" style="margin: 5px 0 0; font-size: 12px; overflow-wrap: anywhere;">{subtitle}</p>
			{/if}
		</div>
		<button class="btn btn-ghost btn-icon" type="button" aria-label="Tutup panel" onclick={onclose} bind:this={closeBtn}>
			<X size={18} aria-hidden="true" />
		</button>
	</div>
	<div class="drawer-body">{@render children()}</div>
	{#if footer}
		<div class="drawer-foot">{@render footer()}</div>
	{/if}
</div>
