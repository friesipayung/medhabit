export interface ToastItem {
	id: number;
	message: string;
	type: 'ok' | 'err';
}

class ToastStore {
	items = $state<ToastItem[]>([]);
	private seq = 0;

	show(message: string, type: 'ok' | 'err' = 'ok', ms = 3200): void {
		const id = ++this.seq;
		this.items = [...this.items, { id, message, type }];
		setTimeout(() => {
			this.items = this.items.filter((t) => t.id !== id);
		}, ms);
	}

	ok(message: string): void {
		this.show(message, 'ok');
	}

	err(message: string): void {
		this.show(message, 'err', 5000);
	}
}

export const toasts = new ToastStore();
