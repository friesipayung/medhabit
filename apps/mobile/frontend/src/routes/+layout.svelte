<script lang="ts">
	import '@fontsource-variable/inter';
	import '@fontsource-variable/jetbrains-mono';
	import '../app.css';

	import { onMount } from 'svelte';
	import { goto } from '$app/navigation';
	import { Events } from '@wailsio/runtime';
	import { app } from '#lib/state.svelte.ts';
	import { theme } from '#lib/theme.svelte.ts';
	import { handleBack } from '#lib/back.ts';
	import Logo from '#lib/components/Logo.svelte';
	import ToastStack from '#lib/components/ToastStack.svelte';

	let { children } = $props();

	theme.init();
	onMount(() => {
		(window as any).__medhabitBackHandler = handleBack;
		void app.init();
		void app.restoreAuth();
		const offDeepLink = Events.On('app:deeplink', (event: any) => {
			let raw = '';
			if (typeof event?.data === 'string') raw = event.data;
			else if (typeof event?.data?.url === 'string') raw = event.data.url;
			if (!raw) return;
			try {
				const url = new URL(raw);
				if (url.protocol !== 'medhabit:' || url.host !== 'invite') return;
				const token = url.searchParams.get('token');
				if (token) void goto(`/care/accept?token=${encodeURIComponent(token)}`);
			} catch {
				// deep link tidak valid, abaikan
			}
		});
		return () => {
			offDeepLink();
			if ((window as any).__medhabitBackHandler === handleBack) {
				delete (window as any).__medhabitBackHandler;
			}
		};
	});

	async function retry() {
		await app.init();
	}
</script>

{#if app.loading}
	<div class="app">
		<div class="welcome-screen center" style="justify-content:center;align-items:center">
			<Logo width={72} />
			<p class="muted">Menyiapkan data di perangkat ini…</p>
		</div>
	</div>
{:else if app.fatal}
	<div class="app">
		<div class="fatal">
			<Logo width={64} />
			<h1>Aplikasi belum bisa membuka data</h1>
			<p>{app.fatal}</p>
			<button class="btn btn-primary btn-lg btn-block" type="button" onclick={retry}>Coba lagi</button>
		</div>
	</div>
{:else}
	{@render children()}
{/if}

<ToastStack />
