<script lang="ts">
	import { Keyboard } from '@lucide/svelte';

	let {
		code = $bindable(''),
		resolving = false,
		onResolve
	}: {
		code?: string;
		resolving?: boolean;
		onResolve: (code: string) => void;
	} = $props();

	const codeDisplay = $derived(code.length > 3 ? `${code.slice(0, 3)}-${code.slice(3)}` : code);

	function normalizeCode(raw: string): string {
		return raw
			.toUpperCase()
			.replace(/[^ABCDEFGHJKLMNPQRSTUVWXYZ23456789]/g, '')
			.slice(0, 6);
	}

	function onInput(event: Event) {
		code = normalizeCode((event.currentTarget as HTMLInputElement).value);
	}
</script>

<section class="stack-sm">
	<div class="section-head">
		<h2>Atau masukkan kode</h2>
	</div>
	<div class="code-entry">
		<label class="label" for="invite-code">Kode undangan enam karakter</label>
		<input
			id="invite-code"
			type="text"
			inputmode="text"
			autocomplete="one-time-code"
			autocapitalize="characters"
			spellcheck="false"
			placeholder="XXX-XXX"
			value={codeDisplay}
			maxlength="7"
			oninput={onInput}
			aria-describedby="invite-code-hint"
		/>
		<p class="help" id="invite-code-hint">Huruf dan angka tanpa karakter mirip. Contoh: K7M-2QX.</p>
	</div>
	<button
		class="btn btn-primary btn-block"
		type="button"
		disabled={resolving || code.length !== 6}
		onclick={() => onResolve(code)}
	>
		{#if resolving}
			Memeriksa undangan…
		{:else}
			<Keyboard size={19} aria-hidden="true" /> Periksa kode
		{/if}
	</button>
</section>
