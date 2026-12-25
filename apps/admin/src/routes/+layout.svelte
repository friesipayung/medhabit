<script lang="ts">
	import '@fontsource-variable/inter';
	import '@fontsource-variable/jetbrains-mono';
	import '../app.css';

	import { onMount, type Component } from 'svelte';
	import { page } from '$app/state';
	import { goto } from '$app/navigation';
	import {
		BellRing,
		LayoutDashboard,
		LoaderCircle,
		LogOut,
		Menu,
		Pill,
		ScrollText,
		ShieldCheck,
		Users,
		X
	} from '@lucide/svelte';

	import { ApiError, logoutAdmin, refreshAdmin, type AdminUser } from '#lib/api.ts';
	import { auth, roleLabel } from '#lib/auth.svelte.ts';
	import { initials } from '#lib/utils.ts';
	import { toasts } from '#lib/toast.svelte.ts';
	import Logo from '#lib/components/Logo.svelte';
	import ToastStack from '#lib/components/ToastStack.svelte';

	let { children } = $props();

	interface NavEntry {
		label: string;
		href: string;
		icon: Component<{ size?: number | string; 'aria-hidden'?: string }>;
		scopes: string[];
	}

	interface NavGroup {
		label: string;
		items: NavEntry[];
	}

	const NAV_GROUPS: NavGroup[] = [
		{
			label: 'Operasional',
			items: [
				{ label: 'Ringkasan', href: '/admin', icon: LayoutDashboard, scopes: ['reports'] },
				{ label: 'Pengguna', href: '/admin/users', icon: Users, scopes: ['users'] },
				{ label: 'Katalog', href: '/admin/catalog', icon: Pill, scopes: ['catalog'] }
			]
		},
		{
			label: 'Sistem',
			items: [
				{ label: 'Audit', href: '/admin/audit', icon: ScrollText, scopes: ['reports', 'users'] },
				{ label: 'Job', href: '/admin/jobs', icon: BellRing, scopes: ['notifications'] }
			]
		}
	];

	let ready = $state(false);
	let mobileOpen = $state(false);
	let loggingOut = $state(false);

	function isLoginPath(pathname: string): boolean {
		return pathname === '/admin/login' || pathname === '/admin/login/';
	}

	const isLoginPage = $derived(isLoginPath(page.url.pathname));
	const groups = $derived(
		NAV_GROUPS.map((g) => ({ ...g, items: g.items.filter((item) => auth.canAny(...item.scopes)) })).filter(
			(g) => g.items.length > 0
		)
	);

	function isActive(href: string): boolean {
		const path = page.url.pathname;
		if (href === '/admin') return path === '/admin' || path === '/admin/';
		return path === href || path.startsWith(`${href}/`);
	}

	onMount(() => {
		const onSession = (event: Event) => {
			const user = (event as CustomEvent<AdminUser>).detail;
			if (user) auth.setUser(user);
		};
		const onUnauthorized = () => {
			auth.clear();
			if (!isLoginPath(page.url.pathname)) {
				void goto('/admin/login', { replace: true });
			}
		};
		window.addEventListener('admin:session', onSession);
		window.addEventListener('admin:unauthorized', onUnauthorized);

		(async () => {
			const startedOnLogin = isLoginPath(page.url.pathname);
			const user = await refreshAdmin();
			if (user) auth.setUser(user);
			else auth.clear();
			ready = true;
			if (user && startedOnLogin) {
				await goto(auth.homePath(), { replace: true });
			} else if (!user && !startedOnLogin) {
				await goto('/admin/login', { replace: true });
			}
		})();

		return () => {
			window.removeEventListener('admin:session', onSession);
			window.removeEventListener('admin:unauthorized', onUnauthorized);
		};
	});

	async function handleLogout() {
		if (loggingOut) return;
		loggingOut = true;
		try {
			await logoutAdmin();
			auth.clear();
			mobileOpen = false;
			await goto('/admin/login', { replace: true });
		} catch (err) {
			if (err instanceof ApiError && err.status === 401) {
				auth.clear();
				mobileOpen = false;
				await goto('/admin/login', { replace: true });
			} else {
				toasts.push('err', 'Tidak dapat keluar. Periksa koneksi lalu coba lagi.');
			}
		} finally {
			loggingOut = false;
		}
	}
</script>

<svelte:window onkeydown={(event) => { if (event.key === 'Escape') mobileOpen = false; }} />

<ToastStack />

{#if isLoginPage}
	<div class="login-page">{@render children()}</div>
{:else if !ready}
	<div class="boot-screen">
		<div class="boot-brand">
			<span class="logo-frame"><Logo width={44} decorative /></span>
			MedHabit Admin
		</div>
		<span>Memeriksa sesi admin…</span>
	</div>
{:else if !auth.user}
	<div class="boot-screen">
		<div class="boot-brand">
			<span class="logo-frame"><Logo width={44} decorative /></span>
			MedHabit Admin
		</div>
		<span>Mengalihkan ke halaman masuk…</span>
	</div>
{:else}
	<div class="shell">
		{#if mobileOpen}
			<div class="sidebar-scrim" aria-hidden="true" onclick={() => (mobileOpen = false)}></div>
		{/if}
		<aside class="sidebar {mobileOpen ? 'open' : ''}" id="admin-sidebar">
			<a class="brand-row" href="/admin" onclick={() => (mobileOpen = false)}>
				<span class="logo-frame"><Logo width={40} decorative /></span>
				<span>
					<span class="brand-name" style="display: block;">MedHabit</span>
					<span class="brand-sub" style="display: block;">Konsol Admin</span>
				</span>
			</a>

			<nav class="side-nav" aria-label="Navigasi admin">
				<div class="side-nav-groups">
					{#each groups as group (group.label)}
						<div class="nav-group">
							<span class="section-label nav-label">{group.label}</span>
							{#each group.items as item (item.href)}
								<a
									class="nav-item"
									href={item.href}
									aria-current={isActive(item.href) ? 'page' : undefined}
									onclick={() => (mobileOpen = false)}
								>
									<item.icon size={17} aria-hidden="true" />
									<span>{item.label}</span>
								</a>
							{/each}
						</div>
					{/each}
				</div>
			</nav>

			<div class="side-foot">
				<div class="user-row">
					<span class="avatar" aria-hidden="true">{initials(auth.user.display_name)}</span>
					<span class="user-meta">
						<span class="user-name" style="display: block;">{auth.user.display_name}</span>
						<span class="user-mail" style="display: block;">{auth.user.email}</span>
					</span>
				</div>
				<div class="faint" style="padding: 0 4px; font-size: 11.5px;">
					{auth.hasFullScope ? 'Scope penuh' : `${auth.scopes.length} scope admin`}
				</div>
				<button class="btn btn-ghost btn-sm" type="button" disabled={loggingOut} onclick={handleLogout}>
					{#if loggingOut}
						<LoaderCircle class="spin" size={16} aria-hidden="true" />
					{:else}
						<LogOut size={16} aria-hidden="true" />
					{/if}
					{loggingOut ? 'Keluar…' : 'Keluar'}
				</button>
			</div>
		</aside>

		<div class="main-col">
			<header class="topbar">
				<div class="topbar-left">
					<button
						class="btn btn-ghost btn-icon menu-trigger"
						type="button"
						aria-label="Buka navigasi admin"
						aria-controls="admin-sidebar"
						aria-expanded={mobileOpen}
						onclick={() => (mobileOpen = !mobileOpen)}
					>
						{#if mobileOpen}
							<X size={20} aria-hidden="true" />
						{:else}
							<Menu size={20} aria-hidden="true" />
						{/if}
					</button>
					<span class="topbar-brand">
						<span class="logo-frame"><Logo width={34} decorative /></span>
						MedHabit Admin
					</span>
				</div>
				<div class="topbar-user">
					<span class="badge badge-neutral">{roleLabel(auth.user.role)}</span>
					<span class="avatar" aria-hidden="true">{initials(auth.user.display_name)}</span>
					<span class="user-meta">
						<span class="user-name" style="display: block;">{auth.user.display_name}</span>
						<span class="user-mail" style="display: block;">{auth.user.email}</span>
					</span>
				</div>
			</header>
			<main class="content">
				<div class="content-inner">{@render children()}</div>
			</main>
		</div>
	</div>
{/if}
