<script lang="ts">
	import type { Component, Snippet } from 'svelte';
	import type { IconProps } from '@lucide/svelte';
	import {
		House,
		Pill,
		History,
		StickyNote,
		Settings,
		ChevronDown,
		Check,
		ArrowLeft,
		Users,
		X
	} from '@lucide/svelte';
	import Logo from './Logo.svelte';
	import { app } from '#lib/state.svelte.ts';
	import { handleBack } from '#lib/back.ts';
	import { initials, patientSub } from '#lib/utils.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import { errMessage } from '#lib/api.ts';

	type NavKey = 'today' | 'meds' | 'history' | 'notes' | 'care' | '';

	interface Props {
		title?: string;
		subtitle?: string;
		back?: string;
		active?: NavKey;
		noNav?: boolean;
		fixedActions?: boolean;
		showSettings?: boolean;
		right?: Snippet;
		children: Snippet;
	}

	let {
		title = '',
		subtitle = '',
		back = '',
		active = '',
		noNav = false,
		fixedActions = false,
		showSettings = true,
		right,
		children
	}: Props = $props();

	const navItems: {
		key: NavKey;
		href: string;
		label: string;
		icon: Component<IconProps>;
	}[] = [
		{ key: 'today', href: '/today', label: 'Hari ini', icon: House },
		{ key: 'meds', href: '/meds', label: 'Obat', icon: Pill },
		{ key: 'history', href: '/history', label: 'Riwayat', icon: History },
		{ key: 'notes', href: '/notes', label: 'Catatan', icon: StickyNote },
		{ key: 'care', href: '/care', label: 'Pendamping', icon: Users }
	];

	let sheetOpen = $state(false);
	let switching = $state('');

	function openSheet() {
		sheetOpen = true;
	}

	function closeSheet() {
		sheetOpen = false;
	}

	async function switchPatient(id: string) {
		if (id === app.activePatientId) {
			closeSheet();
			return;
		}
		switching = id;
		try {
			await app.switchPatient(id);
			closeSheet();
			const p = app.patients.find((x) => x.id === id);
			if (p) toasts.ok(`Profil aktif: ${p.displayName}`);
		} catch (e) {
			toasts.err(errMessage(e));
		} finally {
			switching = '';
		}
	}

	function onKeydown(event: KeyboardEvent) {
		if (event.key === 'Escape' && sheetOpen) closeSheet();
	}
</script>

<svelte:window onkeydown={onKeydown} />

<div class="app">
	<header class="appbar">
		{#if back}
			<a
				class="icon-btn back-btn"
				href={back}
				aria-label="Kembali"
				onclick={(event) => {
					if (handleBack()) event.preventDefault();
				}}
			>
				<ArrowLeft size={22} aria-hidden="true" />
			</a>
			<div class="appbar-title-wrap">
				<div class="appbar-title">{title}</div>
				{#if subtitle}
					<div class="appbar-sub">{subtitle}</div>
				{:else if app.activePatient}
					<div class="appbar-sub">{app.activePatient.displayName} · {patientSub(app.activePatient)}</div>
				{/if}
			</div>
		{:else}
			<a class="logo" href="/today" aria-label="MedHabit: Hari ini">
				<span class="logo-img"><Logo width={42} decorative /></span>
			</a>
			<button
				class="patient-btn"
				type="button"
				aria-haspopup="dialog"
				onclick={openSheet}
				disabled={app.patients.length === 0}
			>
				<span class="avatar">{initials(app.activePatient?.displayName ?? 'Saya')}</span>
				<span class="patient-copy">
					<b>{app.activePatient?.displayName ?? 'Saya'}</b>
					<span>{patientSub(app.activePatient)}</span>
				</span>
				<ChevronDown class="chev" size={18} aria-hidden="true" />
			</button>
		{/if}
		{#if right}
			{@render right()}
		{:else if showSettings && !back}
			<a class="icon-btn" href="/settings" aria-label="Pengaturan">
				<Settings size={22} aria-hidden="true" />
			</a>
		{/if}
	</header>

	<main class="page" class:no-nav={noNav} class:has-fixed-actions={fixedActions}>
		{@render children()}
	</main>

	{#if !noNav}
		<nav class="bottom-nav" aria-label="Navigasi utama">
			{#each navItems as item (item.key)}
				<a
					class="nav-item"
					class:active={active === item.key}
					href={item.href}
					aria-current={active === item.key ? 'page' : undefined}
				>
					<span class="ic"><item.icon size={22} aria-hidden="true" /></span>
					<span>{item.label}</span>
				</a>
			{/each}
		</nav>
	{/if}

	{#if sheetOpen}
		<div
			class="sheet-backdrop"
			role="dialog"
			aria-modal="true"
			aria-label="Pilih profil pasien"
			onclick={(e) => {
				if (e.target === e.currentTarget) closeSheet();
			}}
		>
			<div class="sheet">
				<div class="sheet-head">
					<h2>Profil pasien</h2>
					<button class="icon-btn" type="button" aria-label="Tutup" onclick={closeSheet}>
						<X size={22} aria-hidden="true" />
					</button>
				</div>
				<div class="stack-sm">
					{#each app.patients as p (p.id)}
						<button
							class="patient-option"
							class:active={p.id === app.activePatientId}
							type="button"
							onclick={() => switchPatient(p.id)}
							disabled={switching !== ''}
						>
							<span class="avatar avatar-sm">{initials(p.displayName)}</span>
							<span class="patient-copy">
								<b>{p.displayName}</b>
								<span>{patientSub(p)}</span>
							</span>
							{#if p.id === app.activePatientId}
								<Check class="check-ic" size={20} aria-hidden="true" />
							{/if}
						</button>
					{/each}
				</div>
				<div class="divider"></div>
				<a class="btn btn-secondary btn-block" href="/patients" onclick={closeSheet}>
					<Users size={19} aria-hidden="true" /> Kelola profil pasien
				</a>
			</div>
		</div>
	{/if}
</div>

<style>
	.logo-img {
		display: inline-flex;
	}
	.sheet-backdrop {
		overflow-y: auto;
	}
</style>
