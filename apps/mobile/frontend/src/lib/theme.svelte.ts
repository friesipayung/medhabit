export type ThemeMode = 'light' | 'dark';
export type TextSize = 'normal' | 'large';

class ThemeStore {
	mode = $state<ThemeMode>('light');
	textSize = $state<TextSize>('normal');

	init(): void {
		try {
			const t = localStorage.getItem('medhabit.theme');
			if (t === 'dark' || t === 'light') this.mode = t;
			const s = localStorage.getItem('medhabit.textSize');
			if (s === 'large' || s === 'normal') this.textSize = s;
		} catch {
			// localStorage tidak tersedia: pakai default
		}
		this.apply();
	}

	setMode(mode: ThemeMode): void {
		this.mode = mode;
		try {
			localStorage.setItem('medhabit.theme', mode);
		} catch {
			// abaikan
		}
		this.apply();
	}

	toggleMode(): void {
		this.setMode(this.mode === 'dark' ? 'light' : 'dark');
	}

	setTextSize(size: TextSize): void {
		this.textSize = size;
		try {
			localStorage.setItem('medhabit.textSize', size);
		} catch {
			// abaikan
		}
		this.apply();
	}

	apply(): void {
		if (typeof document === 'undefined') return;
		const root = document.documentElement;
		root.dataset.theme = this.mode;
		root.style.colorScheme = this.mode;
		root.dataset.textSize = this.textSize;
		const meta = document.querySelector('meta[name="theme-color"]');
		if (meta) meta.setAttribute('content', this.mode === 'dark' ? '#15181d' : '#f6f5f1');
		// Android: ikon status bar kontras dengan latar aplikasi.
		const native = (window as unknown as { wails?: { setStatusBar?: (style: string) => void } }).wails;
		native?.setStatusBar?.(this.mode === 'dark' ? 'light' : 'dark');
	}
}

export const theme = new ThemeStore();
