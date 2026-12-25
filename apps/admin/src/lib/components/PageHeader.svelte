<script lang="ts">
	import type { Snippet } from 'svelte';

	interface Props {
		title: string;
		description?: string;
		children?: Snippet;
	}

	let { title, description = '', children }: Props = $props();
</script>

<div class="page-head">
	<div>
		<h1 class="page-title">{title}</h1>
		{#if description}
			<p class="page-desc">{description}</p>
		{/if}
	</div>
	{#if children}
		<div class="page-actions">{@render children()}</div>
	{/if}
</div>
