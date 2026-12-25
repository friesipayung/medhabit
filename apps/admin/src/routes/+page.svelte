<script lang="ts">
	import { onMount } from 'svelte';
	import {
		ArrowUpRight,
		CircleExclamationPoint,
		LoaderCircle,
		Pill,
		RefreshCw,
		TriangleExclamationPoint,
		UserCheck,
		Users
	} from '@lucide/svelte';

	import { adminApi, type AdminStats, type AuditEntry, type AuditListResponse } from '#lib/api.ts';
	import { auth } from '#lib/auth.svelte.ts';
	import AccessDenied from '#lib/components/AccessDenied.svelte';
	import PageHeader from '#lib/components/PageHeader.svelte';
	import { errorMessage, formatDateTime, formatNumber, humanAction, shortId } from '#lib/utils.ts';

	let stats = $state<AdminStats | null>(null);
	let statsError = $state('');
	let statsLoading = $state(true);

	let entries = $state<AuditEntry[]>([]);
	let auditError = $state('');
	let auditLoading = $state(true);
	let auditTotal = $state(0);

	let refreshing = $state(false);
	let auditTick = 0;

	const inactiveUsers = $derived(
		stats ? Math.max(0, stats.users_total - stats.users_active) : 0
	);

	const reviews = $derived.by(() => {
		const items: { text: string; href?: string; linkLabel?: string }[] = [];
		if (!stats) return items;
		if (inactiveUsers > 0) {
			const href = auth.can('users') ? '/admin/users?status=inactive' : undefined;
			items.push({
				text: `${formatNumber(inactiveUsers)} akun sedang nonaktif dan tidak dapat masuk.`,
				href,
				linkLabel: href ? 'Tinjau pengguna' : undefined
			});
		}
		if (stats.medications_active === 0) {
			const href = auth.can('catalog') ? '/admin/catalog' : undefined;
			items.push({
				text: 'Belum ada obat aktif di profil pengguna mana pun.',
				href,
				linkLabel: href ? 'Periksa katalog' : undefined
			});
		}
		if (stats.sync_pending > 0) {
			items.push({ text: `${formatNumber(stats.sync_pending)} perubahan menunggu penerapan sinkronisasi.` });
		}
		return items;
	});

	async function loadStats() {
		statsLoading = true;
		statsError = '';
		try {
			stats = await adminApi<AdminStats>('/admin/stats');
		} catch (err) {
			statsError = errorMessage(err);
		} finally {
			statsLoading = false;
		}
	}

	async function loadAudit() {
		auditLoading = true;
		auditError = '';
		const tick = ++auditTick;
		try {
			const res = await adminApi<AuditListResponse>('/admin/audit?page=1');
			if (tick !== auditTick) return;
			entries = res.items.slice(0, 6);
			auditTotal = res.total;
		} catch (err) {
			if (tick !== auditTick) return;
			auditError = errorMessage(err);
		} finally {
			if (tick === auditTick) auditLoading = false;
		}
	}

	async function reload() {
		if (refreshing) return;
		refreshing = true;
		await Promise.all([loadStats(), loadAudit()]);
		refreshing = false;
	}

	onMount(() => {
		if (auth.can('reports')) void reload();
	});
</script>

<svelte:head>
	<title>Ringkasan · MedHabit Admin</title>
</svelte:head>

{#if !auth.can('reports')}
	<AccessDenied scope="reports" />
{:else}
	<PageHeader
		title="Ringkasan"
		description="Kondisi agregat layanan MedHabit dan jejak perubahan terakhir. Tidak ada data obat individual yang ditampilkan di sini."
	>
		<button class="btn btn-outline" type="button" disabled={refreshing || statsLoading || auditLoading} onclick={reload}>
			{#if refreshing}
				<LoaderCircle class="spin" size={16} aria-hidden="true" />
			{:else}
				<RefreshCw size={16} aria-hidden="true" />
			{/if}
			Muat ulang
		</button>
	</PageHeader>

	{#if statsError}
		<div class="error-box" role="alert" style="margin-bottom: 16px;">
			<CircleExclamationPoint aria-hidden="true" />
			<span style="flex: 1;">Statistik gagal dimuat: {statsError}</span>
			<button class="btn btn-outline btn-sm" type="button" onclick={loadStats}>Coba lagi</button>
		</div>
	{/if}

	<div class="stat-grid" aria-busy={statsLoading}>
		{#if statsLoading && !stats}
			{#each Array(4) as _, i (i)}
				<div class="stat-card">
					<div class="skeleton" style="width: 44%; height: 11px;"></div>
					<div class="skeleton" style="width: 34%; height: 28px; margin-top: 14px;"></div>
					<div class="skeleton" style="width: 62%; height: 10px; margin-top: 12px;"></div>
				</div>
			{/each}
		{:else if stats}
			<div class="stat-card">
				<div class="stat-label"><Users size={15} aria-hidden="true" /> Total pengguna</div>
				<div class="stat-value">{formatNumber(stats.users_total)}</div>
				<div class="stat-note">Akun terdaftar, termasuk admin</div>
			</div>
			<div class="stat-card">
				<div class="stat-label"><UserCheck size={15} aria-hidden="true" /> Pengguna aktif</div>
				<div class="stat-value">{formatNumber(stats.users_active)}</div>
				<div class="stat-note">
					{inactiveUsers > 0 ? `${formatNumber(inactiveUsers)} nonaktif` : 'Semua akun aktif'}
				</div>
			</div>
			<div class="stat-card">
				<div class="stat-label"><Pill size={15} aria-hidden="true" /> Obat aktif</div>
				<div class="stat-value">{formatNumber(stats.medications_active)}</div>
				<div class="stat-note">Agregat seluruh profil pasien</div>
			</div>
			<div class="stat-card">
				<div class="stat-label"><RefreshCw size={15} aria-hidden="true" /> Sinkron tertunda</div>
				<div class="stat-value">{formatNumber(stats.sync_pending)}</div>
				<div class="stat-note">
					{stats.sync_pending > 0 ? 'Antrean penerapan sync di server' : 'Sinkron diterapkan langsung'}
				</div>
			</div>
		{/if}
	</div>

	<div class="dash-grid" style="margin-top: 16px;">
		<section class="card" aria-labelledby="latest-audit-title">
			<div class="card-head">
				<div>
					<h2 id="latest-audit-title" style="margin: 0; font-size: 15px; font-weight: 700;">Aktivitas terbaru</h2>
					<p class="faint" style="margin: 3px 0 0; font-size: 12px;">Enam catatan audit terakhir dari seluruh aktor.</p>
				</div>
				<a class="btn btn-ghost btn-sm" href="/admin/audit">
					Lihat semua
					<ArrowUpRight size={15} aria-hidden="true" />
				</a>
			</div>

			{#if auditError}
				<div style="padding: 16px;">
					<div class="error-box" role="alert">
						<CircleExclamationPoint aria-hidden="true" />
						<span style="flex: 1;">Audit gagal dimuat: {auditError}</span>
						<button class="btn btn-outline btn-sm" type="button" onclick={loadAudit}>Coba lagi</button>
					</div>
				</div>
			{:else if auditLoading && entries.length === 0}
				<div class="feed" aria-busy="true">
					{#each Array(5) as _, i (i)}
						<div class="feed-row">
							<div class="feed-main">
								<div class="skeleton" style="width: 48%;"></div>
								<div class="skeleton" style="width: 32%; margin-top: 8px; height: 10px;"></div>
							</div>
							<div class="skeleton" style="width: 78px; height: 10px;"></div>
						</div>
					{/each}
				</div>
			{:else if entries.length === 0}
				<div class="empty">
					<CircleExclamationPoint size={26} aria-hidden="true" />
					<p>Belum ada aktivitas tercatat. Audit akan terisi setelah admin atau pengguna melakukan aksi yang dicatat server.</p>
				</div>
			{:else}
				<div class="feed">
					{#each entries as entry (entry.id)}
						<a class="feed-row" href={`/admin/audit?actor=${encodeURIComponent(entry.actor_id)}`}>
							<span class="avatar" aria-hidden="true">{shortId(entry.actor_id).slice(0, 2).toUpperCase()}</span>
							<span class="feed-main">
								<span class="feed-title" style="display: block;">{humanAction(entry.action)}</span>
								<span class="feed-sub" style="display: block;">
									<span class="mono">{shortId(entry.actor_id)}</span>
									{#if entry.actor_role} · {entry.actor_role}{/if}
									{#if entry.entity_type} · {entry.entity_type}{/if}
									{#if entry.reason} · {entry.reason}{/if}
								</span>
							</span>
							<span class="feed-time">{formatDateTime(entry.created_at)}</span>
						</a>
					{/each}
				</div>
			{/if}
		</section>

		<aside class="card" aria-labelledby="review-title">
			<div class="card-head">
				<div>
					<h2 id="review-title" style="margin: 0; font-size: 15px; font-weight: 700;">Perlu ditinjau</h2>
					<p class="faint" style="margin: 3px 0 0; font-size: 12px;">Diturunkan dari angka agregat di atas.</p>
				</div>
			</div>
			{#if statsLoading && !stats}
				<div class="review-list" aria-busy="true">
					{#each Array(2) as _, i (i)}
						<div class="review-row"><div class="skeleton" style="width: 100%; height: 28px;"></div></div>
					{/each}
				</div>
			{:else if !stats}
				<div class="empty">
					<TriangleExclamationPoint size={24} aria-hidden="true" />
					<p>Statistik belum tersedia, jadi tidak ada yang bisa ditinjau.</p>
				</div>
			{:else if reviews.length === 0}
				<div class="empty" style="padding: 30px 18px;">
					<p>Tidak ada anomali pada angka agregat saat ini.</p>
				</div>
			{:else}
				<div class="review-list">
					{#each reviews as item (item.text)}
						<div class="review-row">
							<TriangleExclamationPoint aria-hidden="true" />
							<div>
								{item.text}
								{#if item.href && item.linkLabel}
									<a href={item.href} style="display: inline-block; margin-top: 4px;">{item.linkLabel}</a>
								{/if}
							</div>
						</div>
					{/each}
				</div>
			{/if}
			{#if auditTotal > 0 && entries.length > 0}
				<div class="pagination" style="border-top: 1px solid var(--color-line);">
					<span class="faint" style="font-size: 12px;">
						{formatNumber(auditTotal)} catatan audit total
					</span>
				</div>
			{/if}
		</aside>
	</div>
{/if}
