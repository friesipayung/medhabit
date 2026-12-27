<script lang="ts">
	import { User, HeartHandshake, UserRound } from '@lucide/svelte';

	let { source = '', size = 15 }: { source?: string; size?: number } = $props();

	const label = $derived(
		source === 'self' ? 'Dicatat sendiri' : source === 'caregiver' ? 'Dicatat pendamping' : 'Dicatat orang lain'
	);
</script>

{#if source}
	<span class="recorded-by" role="img" aria-label={label} title={label}>
		{#if source === 'self'}
			<User {size} aria-hidden="true" />
		{:else if source === 'caregiver'}
			<HeartHandshake {size} aria-hidden="true" />
		{:else}
			<UserRound {size} aria-hidden="true" />
		{/if}
	</span>
{/if}

<style>
	.recorded-by {
		display: inline-flex;
		align-items: center;
		vertical-align: -2px;
		color: var(--muted-foreground);
	}
</style>
