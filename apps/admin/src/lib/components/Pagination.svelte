<script lang="ts">
	import { ChevronLeft, ChevronRight } from '@lucide/svelte';
	import { formatNumber } from '#lib/utils.ts';

	interface Props {
		page: number;
		total: number;
		pageSize: number;
		onpage: (page: number) => void;
	}

	let { page, total, pageSize, onpage }: Props = $props();

	const pageCount = $derived(Math.max(1, Math.ceil(total / Math.max(1, pageSize))));
	const from = $derived(total === 0 ? 0 : (page - 1) * pageSize + 1);
	const to = $derived(Math.min(total, page * pageSize));
</script>

<div class="pagination">
	<span class="faint" style="font-size: 12px;">
		{formatNumber(from)}–{formatNumber(to)} dari {formatNumber(total)}
	</span>
	<div style="display: flex; align-items: center; gap: 6px;">
		<span class="faint mono" style="font-size: 12px; margin-right: 4px;">{page} / {pageCount}</span>
		<button
			class="btn btn-outline btn-sm btn-icon"
			type="button"
			aria-label="Halaman sebelumnya"
			disabled={page <= 1}
			onclick={() => onpage(page - 1)}
		>
			<ChevronLeft size={16} aria-hidden="true" />
		</button>
		<button
			class="btn btn-outline btn-sm btn-icon"
			type="button"
			aria-label="Halaman berikutnya"
			disabled={page >= pageCount}
			onclick={() => onpage(page + 1)}
		>
			<ChevronRight size={16} aria-hidden="true" />
		</button>
	</div>
</div>
