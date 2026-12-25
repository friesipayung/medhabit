<script lang="ts">
	import { untrack } from 'svelte';
	import { clockLabel, parseClock24 } from '#lib/utils.ts';

	type Props = {
		value?: string;
		inputId?: string;
		ariaLabel: string;
		disabled?: boolean;
		onValueChange: (value: string) => void;
	};

	let { value = '', inputId, ariaLabel, disabled = false, onValueChange }: Props = $props();

	let draft = $state(untrack(() => value));
	let focused = $state(false);

	$effect(() => {
		if (!focused) draft = value;
	});

	function commit() {
		const parsed = parseClock24(draft);
		if (!parsed) {
			draft = value;
			return;
		}
		const normalized = clockLabel(parsed.hour, parsed.minute);
		draft = normalized;
		if (normalized !== value) onValueChange(normalized);
	}

	function handleInput(event: Event) {
		const target = event.currentTarget as HTMLInputElement;
		draft = target.value;
		// Perbarui ringkasan langsung saat orang mengetik HH:MM yang valid.
		if (/^([01]\d|2[0-3]):[0-5]\d$/.test(draft) && draft !== value) {
			onValueChange(draft);
		}
	}

	function handleKeydown(event: KeyboardEvent) {
		if (event.key === 'Enter') {
			event.preventDefault();
			commit();
			(event.currentTarget as HTMLInputElement).blur();
		}
	}
</script>

<input
	id={inputId}
	class="input time24-input"
	type="text"
	inputmode="numeric"
	autocomplete="off"
	spellcheck="false"
	maxlength="5"
	placeholder="HH:MM"
	aria-label={ariaLabel}
	value={draft}
	disabled={disabled}
	onfocus={() => (focused = true)}
	onblur={() => {
		focused = false;
		commit();
	}}
	oninput={handleInput}
	onkeydown={handleKeydown}
/>

<style>
	.time24-input {
		font-variant-numeric: tabular-nums;
		letter-spacing: 0.02em;
	}
</style>
