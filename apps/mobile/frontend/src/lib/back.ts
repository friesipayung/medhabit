type BackHandler = () => boolean;

const handlers: BackHandler[] = [];

/** Daftarkan handler back. Handler terakhir yang didaftarkan dipanggil lebih dulu. */
export function registerBackHandler(handler: BackHandler): () => void {
	handlers.push(handler);
	return () => {
		const index = handlers.lastIndexOf(handler);
		if (index >= 0) handlers.splice(index, 1);
	};
}

/**
 * Jalankan handler back dari yang paling atas.
 * Mengembalikan true bila ada handler yang menangani; false bila tidak ada.
 */
export function handleBack(): boolean {
	for (let i = handlers.length - 1; i >= 0; i -= 1) {
		try {
			if (handlers[i]!()) return true;
		} catch {
			// Handler yang gagal tidak boleh memblokir handler lain.
		}
	}
	return false;
}
