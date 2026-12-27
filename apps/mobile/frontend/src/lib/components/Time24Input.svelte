<script lang="ts">
	import { tick } from 'svelte';
	import { Clock, ChevronDown, X, Check } from '@lucide/svelte';
	import { clockLabel, pad2, parseClock24 } from '#lib/utils.ts';
	import { registerBackHandler } from '#lib/back.ts';

	type Props = {
		value?: string;
		inputId?: string;
		ariaLabel: string;
		disabled?: boolean;
		onValueChange: (value: string) => void;
	};

	let { value = '', inputId, ariaLabel, disabled = false, onValueChange }: Props = $props();

	const hours = Array.from({ length: 24 }, (_, index) => index);
	const minutes = Array.from({ length: 60 }, (_, index) => index);
	const ITEM_HEIGHT = 44;

	let open = $state(false);
	let draftHour = $state(8);
	let draftMinute = $state(0);
	let unregisterBack: (() => void) | null = null;
	let hourList = $state<HTMLDivElement | null>(null);
	let minuteList = $state<HTMLDivElement | null>(null);

	const display = $derived.by(() => {
		const parsed = parseClock24(value);
		return parsed ? clockLabel(parsed.hour, parsed.minute) : '--:--';
	});

	const preview = $derived(clockLabel(draftHour, draftMinute));

	async function scrollToSelected() {
		await tick();
		if (hourList) hourList.scrollTop = draftHour * ITEM_HEIGHT;
		if (minuteList) minuteList.scrollTop = draftMinute * ITEM_HEIGHT;
	}

	function handleScroll(kind: 'hour' | 'minute', event: Event) {
		const el = event.currentTarget as HTMLDivElement;
		const index = Math.max(0, Math.round(el.scrollTop / ITEM_HEIGHT));
		if (kind === 'hour') draftHour = Math.min(23, index);
		else draftMinute = Math.min(59, index);
	}

	function selectHour(hour: number) {
		draftHour = hour;
		hourList?.scrollTo({ top: hour * ITEM_HEIGHT, behavior: 'auto' });
	}

	function selectMinute(minute: number) {
		draftMinute = minute;
		minuteList?.scrollTo({ top: minute * ITEM_HEIGHT, behavior: 'auto' });
	}

	function openPicker() {
		if (disabled || open) return;
		const parsed = parseClock24(value) ?? { hour: 8, minute: 0 };
		draftHour = parsed.hour;
		draftMinute = parsed.minute;
		open = true;
		unregisterBack?.();
		unregisterBack = registerBackHandler(() => {
			if (!open) return false;
			closePicker();
			return true;
		});
		void scrollToSelected();
	}

	function closePicker() {
		open = false;
		unregisterBack?.();
		unregisterBack = null;
	}

	function confirm() {
		const next = clockLabel(draftHour, draftMinute);
		if (next !== value) onValueChange(next);
		closePicker();
	}

	function handleKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape' && open) {
			event.preventDefault();
			closePicker();
		}
	}

	$effect(() => {
		return () => {
			unregisterBack?.();
		};
	});
</script>

<svelte:window onkeydown={handleKeydown} />

<button
	id={inputId}
	class="input time-trigger"
	type="button"
	aria-label={`${ariaLabel}: ${display}`}
	aria-haspopup="dialog"
	aria-expanded={open}
	onclick={openPicker}
	{disabled}
>
	<span class="time-value"><Clock size={18} aria-hidden="true" /> {display}</span>
	<ChevronDown size={18} aria-hidden="true" />
</button>

{#if open}
	<div class="sheet-backdrop time-backdrop">
		<button class="time-sheet-scrim" type="button" aria-label="Tutup pemilih jam" onclick={closePicker}></button>
		<div class="sheet time-sheet" role="dialog" aria-modal="true" aria-label={`${ariaLabel}, pilih jam`}>
			<div class="sheet-head">
				<div>
					<h2 class="sheet-title">Pilih jam</h2>
					<p class="sheet-sub">{ariaLabel} · format 24 jam</p>
				</div>
				<button class="icon-btn sheet-close" type="button" aria-label="Tutup" onclick={closePicker}>
					<X size={22} aria-hidden="true" />
				</button>
			</div>

			<div class="time-preview" aria-live="polite">
				<span>Jam dipilih</span>
				<strong>{preview}</strong>
			</div>

			<div class="time-columns">
				<div class="time-column">
					<span class="time-caption">Jam</span>
					<div class="time-list-wrap">
						<div class="time-list-band" aria-hidden="true"></div>
						<div class="time-list" bind:this={hourList} role="group" aria-label="Jam 00 sampai 23" onscroll={(e) => handleScroll('hour', e)}>
							{#each hours as hour (hour)}
								<button
									class="time-item"
									type="button"
									aria-pressed={draftHour === hour}
									onclick={() => selectHour(hour)}
								>
									{pad2(hour)}
								</button>
							{/each}
						</div>
					</div>
				</div>
				<div class="time-column">
					<span class="time-caption">Menit</span>
					<div class="time-list-wrap">
						<div class="time-list-band" aria-hidden="true"></div>
						<div class="time-list" bind:this={minuteList} role="group" aria-label="Menit 00 sampai 59" onscroll={(e) => handleScroll('minute', e)}>
							{#each minutes as minute (minute)}
								<button
									class="time-item"
									type="button"
									aria-pressed={draftMinute === minute}
									onclick={() => selectMinute(minute)}
								>
									{pad2(minute)}
								</button>
							{/each}
						</div>
					</div>
				</div>
			</div>

			<div class="time-actions">
				<button class="btn btn-ghost" type="button" onclick={closePicker}>Batal</button>
				<button class="btn btn-primary" type="button" onclick={confirm}>
					<Check size={18} aria-hidden="true" /> Pilih {preview}
				</button>
			</div>
		</div>
	</div>
{/if}

<style>
	.time-trigger {
		display: flex;
		align-items: center;
		justify-content: space-between;
		gap: 0.5rem;
		width: 100%;
		text-align: left;
		cursor: pointer;
		font: inherit;
		font-variant-numeric: tabular-nums;
		letter-spacing: 0.02em;
		color: var(--foreground);
	}

	.time-trigger:disabled {
		cursor: not-allowed;
		opacity: 0.62;
	}

	.time-trigger :global(svg) {
		flex: none;
		color: var(--muted-foreground);
	}

	.time-value {
		display: inline-flex;
		align-items: center;
		gap: 0.4rem;
		white-space: nowrap;
	}

	.time-backdrop {
		align-items: center;
		padding: 1rem;
	}

	.time-sheet-scrim {
		position: absolute;
		inset: 0;
		border: 0;
		padding: 0;
		background: transparent;
		cursor: default;
	}

	.time-sheet {
		position: relative;
		z-index: 1;
		width: min(100%, 380px);
		max-height: min(88dvh, 640px);
		border-bottom: 1px solid var(--border);
		border-radius: var(--radius-xl);
		padding-bottom: 1rem;
	}

	.time-preview {
		display: flex;
		align-items: baseline;
		justify-content: space-between;
		gap: 0.75rem;
		padding: 0.65rem 0.85rem;
		border: 1px solid var(--border);
		border-radius: var(--radius-lg);
		background: var(--card);
		color: var(--muted-foreground);
		font-size: 0.82rem;
	}

	.time-preview strong {
		font-size: 1.5rem;
		font-weight: 720;
		line-height: 1;
		color: var(--foreground);
		font-variant-numeric: tabular-nums;
	}

	.time-columns {
		display: grid;
		grid-template-columns: repeat(2, minmax(0, 1fr));
		gap: 0.6rem;
		margin: 0.8rem 0;
	}

	.time-column {
		display: flex;
		flex-direction: column;
		gap: 0.4rem;
		min-width: 0;
	}

	.time-caption {
		font-size: 0.78rem;
		font-weight: 650;
		color: var(--muted-foreground);
	}

	.time-list-wrap {
		position: relative;
		height: 220px;
		border: 1px solid var(--border);
		border-radius: var(--radius-lg);
		background: var(--card);
		overflow: hidden;
	}
	.time-list-wrap::before,
	.time-list-wrap::after {
		content: '';
		position: absolute;
		left: 0;
		right: 0;
		height: 52px;
		pointer-events: none;
		z-index: 2;
	}
	.time-list-wrap::before {
		top: 0;
		background: linear-gradient(to bottom, var(--card), transparent);
	}
	.time-list-wrap::after {
		bottom: 0;
		background: linear-gradient(to top, var(--card), transparent);
	}

	.time-list-band {
		position: absolute;
		left: 0.35rem;
		right: 0.35rem;
		top: 50%;
		height: 44px;
		transform: translateY(-50%);
		border: 1px solid color-mix(in oklab, var(--primary) 45%, transparent);
		border-radius: var(--radius-md);
		background: var(--primary-soft);
		pointer-events: none;
		z-index: 0;
	}

	.time-list {
		position: relative;
		z-index: 1;
		display: flex;
		flex-direction: column;
		height: 100%;
		overflow-y: auto;
		overscroll-behavior: contain;
		scroll-snap-type: y mandatory;
		scrollbar-width: none;
		touch-action: pan-y;
		padding: 0 0.25rem;
		background: transparent;
	}
	.time-list::-webkit-scrollbar {
		display: none;
	}
	.time-list::before,
	.time-list::after {
		content: '';
		flex: none;
		height: 88px;
	}

	.time-item {
		flex: none;
		height: 44px;
		min-height: 44px;
		border: 0;
		border-radius: 0;
		background: transparent;
		color: var(--foreground);
		font: inherit;
		font-size: 1rem;
		font-weight: 600;
		font-variant-numeric: tabular-nums;
		cursor: pointer;
		scroll-snap-align: center;
	}

	.time-item:hover {
		color: var(--primary);
	}

	.time-item[aria-pressed='true'] {
		background: transparent;
		color: var(--primary);
		font-weight: 750;
	}

	.time-actions {
		display: grid;
		grid-template-columns: 0.8fr 1.2fr;
		gap: 0.5rem;
		margin-top: 0.75rem;
	}

	.time-actions .btn {
		min-height: 48px;
	}
</style>
