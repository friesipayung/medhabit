export type ToastKind = 'ok' | 'err' | 'info';

export interface ToastItem {
	id: number;
	kind: ToastKind;
	message: string;
}

class ToastStore {
	items = $state<ToastItem[]>([]);
	private seq = 0;

	push(kind: ToastKind, message: string) {
		const id = ++this.seq;
		this.items = [...this.items, { id, kind, message }];
		setTimeout(() => this.dismiss(id), 4500);
	}

	dismiss(id: number) {
		this.items = this.items.filter((t) => t.id !== id);
	}
}

export const toasts = new ToastStore();
