export function formatDateTime(value: string | null | undefined): string {
	if (!value) return '—';
	const d = new Date(value);
	if (Number.isNaN(d.getTime())) return '—';
	return new Intl.DateTimeFormat('id-ID', {
		day: '2-digit',
		month: 'short',
		year: 'numeric',
		hour: '2-digit',
		minute: '2-digit',
		timeZone: 'Asia/Jakarta'
	}).format(d);
}

export function formatDate(value: string | null | undefined): string {
	if (!value) return '—';
	const d = new Date(value);
	if (Number.isNaN(d.getTime())) return '—';
	return new Intl.DateTimeFormat('id-ID', {
		day: '2-digit',
		month: 'short',
		year: 'numeric',
		timeZone: 'Asia/Jakarta'
	}).format(d);
}

export function formatNumber(value: number | null | undefined): string {
	if (typeof value !== 'number' || Number.isNaN(value)) return '—';
	return new Intl.NumberFormat('id-ID').format(value);
}

export function shortId(value: string | null | undefined): string {
	if (!value) return '—';
	return value.length > 8 ? `${value.slice(0, 8)}…` : value;
}

export function initials(name: string): string {
	const parts = name.trim().split(/\s+/).filter(Boolean);
	if (parts.length === 0) return '?';
	const first = parts[0]?.[0] ?? '';
	const last = parts.length > 1 ? (parts[parts.length - 1]?.[0] ?? '') : '';
	return (first + last).toUpperCase();
}

export function humanAction(action: string): string {
	const map: Record<string, string> = {
		'admin.login': 'Masuk admin',
		'user.activate': 'Aktifkan pengguna',
		'user.deactivate': 'Nonaktifkan pengguna',
		'catalog.create': 'Buat preset',
		'catalog.update': 'Ubah preset',
		'catalog.publish': 'Terbitkan preset',
		'catalog.archive': 'Arsipkan preset'
	};
	return map[action] ?? action;
}

export function entityLabel(entity: string): string {
	const map: Record<string, string> = {
		user: 'Pengguna',
		session: 'Sesi',
		catalog_preset: 'Preset katalog'
	};
	return map[entity] ?? entity;
}

export function statusLabel(status: string): string {
	const map: Record<string, string> = {
		active: 'Aktif',
		inactive: 'Nonaktif',
		draft: 'Draft',
		published: 'Terbit',
		archived: 'Arsip'
	};
	return map[status] ?? status;
}

export function providerLabel(provider: string): string {
	const map: Record<string, string> = {
		password: 'Email & kata sandi',
		google: 'Google',
		apple: 'Apple'
	};
	return map[provider] ?? provider;
}

export function prettyJson(value: unknown): string {
	if (value === null || value === undefined) return '—';
	if (typeof value === 'string') return value;
	try {
		return JSON.stringify(value, null, 2);
	} catch {
		return String(value);
	}
}

export function parseOptionalJson<T = unknown>(raw: string, label: string): T | null {
	const text = raw.trim();
	if (!text) return null;
	try {
		return JSON.parse(text) as T;
	} catch {
		throw new Error(`${label} harus JSON yang valid`);
	}
}

export function errorMessage(err: unknown): string {
	if (err instanceof Error) return err.message;
	return 'Terjadi kesalahan. Coba lagi.';
}
