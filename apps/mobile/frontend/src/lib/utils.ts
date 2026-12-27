export function initials(name: string): string {
	const parts = name.trim().split(/\s+/).filter(Boolean);
	if (parts.length === 0) return '?';
	if (parts.length === 1) return parts[0]!.slice(0, 2).toUpperCase();
	return (parts[0]![0]! + parts[parts.length - 1]![0]!).toUpperCase();
}

export function relationLabel(relation: string): string {
	switch (relation) {
		case 'self':
			return 'Profil saya';
		case 'child':
			return 'Anak';
		case 'parent':
			return 'Orang tua';
		case 'spouse':
			return 'Pasangan';
		case 'sibling':
			return 'Saudara';
		case 'friend':
			return 'Teman';
		case 'cadre':
			return 'Kader';
		default:
			return 'Lainnya';
	}
}

export function careRoleLabel(role: string): string {
	switch (role) {
		case 'viewer':
			return 'Hanya melihat';
		case 'helper':
			return 'Bantu catat minum';
		case 'manager':
			return 'Kelola jadwal obat';
		default:
			return 'Pendamping';
	}
}

export function careRoleDesc(role: string): string {
	switch (role) {
		case 'viewer':
			return 'Bisa melihat jadwal, riwayat, dan catatan pasien.';
		case 'helper':
			return 'Bisa mencatat dosis yang diminum.';
		case 'manager':
			return 'Bisa mengubah jadwal dan data obat.';
		default:
			return '';
	}
}

export function careLinkStatusLabel(status: string): string {
	switch (status) {
		case 'pending':
			return 'Menunggu diterima';
		case 'accepted':
			return 'Aktif';
		case 'rejected':
			return 'Ditolak';
		case 'revoked':
			return 'Dicabut';
		default:
			return status;
	}
}

export function patientSub(p: { isSelf: boolean; relation: string } | null | undefined): string {
	if (!p) return '';
	if (p.isSelf || p.relation === 'self') return 'Profil saya';
	return `Dirawat: ${relationLabel(p.relation)}`;
}

/** Tampilkan angka tanpa nol desimal yang tidak perlu, mis. "1.000" jadi "1" dan "0.500" jadi "0.5". */
export function formatQty(value: string | number | null | undefined): string {
	if (value === null || value === undefined) return '';
	const raw = String(value).trim();
	if (!raw) return '';
	const normalized = raw.replace(',', '.');
	if (!/^-?\d+(\.\d+)?$/.test(normalized)) return raw;
	return normalized.replace(/(\.\d*?)0+$/, '$1').replace(/\.$/, '');
}

export function signedQty(value: string | number | null | undefined): string {
	const qty = formatQty(value);
	if (!qty) return '';
	return Number(qty) > 0 ? `+${qty}` : qty;
}

export function pad2(n: number): string {
	return String(n).padStart(2, '0');
}

export function todayLocal(): string {
	const d = new Date();
	return `${d.getFullYear()}-${pad2(d.getMonth() + 1)}-${pad2(d.getDate())}`;
}

export function shortDate(iso: string): string {
	if (!iso) return '';
	const [y, m, d] = iso.split('-').map(Number);
	if (!y || !m || !d) return iso;
	const bulan = ['Jan', 'Feb', 'Mar', 'Apr', 'Mei', 'Jun', 'Jul', 'Agu', 'Sep', 'Okt', 'Nov', 'Des'];
	return `${d} ${bulan[m - 1]} ${y}`;
}

export function timeFromISO(iso: string): string {
	if (!iso) return '';
	const d = new Date(iso);
	if (Number.isNaN(d.getTime())) return '';
	return `${pad2(d.getHours())}:${pad2(d.getMinutes())}`;
}

export function clockLabel(hour: number, minute: number): string {
	return `${pad2(hour)}:${pad2(minute)}`;
}

/** Baca input jam 24 jam yang longgar: "8", "800", "0800", "8:00", "08:00". */
export function parseClock24(raw: string): { hour: number; minute: number } | null {
	const value = raw.trim().replace(/[.,]/g, ':');
	if (!value) return null;
	let hour: number;
	let minute: number;
	if (/^\d{1,2}$/.test(value)) {
		hour = Number(value);
		minute = 0;
	} else if (/^\d{3,4}$/.test(value)) {
		hour = Number(value.slice(0, -2));
		minute = Number(value.slice(-2));
	} else {
		const match = value.match(/^(\d{1,2}):(\d{1,2})$/);
		if (!match) return null;
		hour = Number(match[1]);
		minute = Number(match[2]);
	}
	if (!Number.isInteger(hour) || !Number.isInteger(minute)) return null;
	if (hour < 0 || hour > 23 || minute < 0 || minute > 59) return null;
	return { hour, minute };
}

export function labelForHour(hour: number): string {
	if (hour >= 4 && hour < 11) return 'morning';
	if (hour >= 11 && hour < 15) return 'afternoon';
	if (hour >= 15 && hour < 19) return 'evening';
	return 'other';
}

export function labelText(label: string): string {
	switch (label) {
		case 'morning':
			return 'Pagi';
		case 'afternoon':
			return 'Siang';
		case 'evening':
			return 'Sore';
		case 'dawn':
			return 'Subuh';
		default:
			return 'Malam';
	}
}

export function scheduleSummary(pattern: string, times: { hour: number; minute: number }[]): string {
	const ts = times.map((t) => `${pad2(t.hour)}:${pad2(t.minute)}`).join(' · ');
	switch (pattern) {
		case 'daily':
			return `Harian · ${ts || '-'}`;
		case 'interval':
			return `Tiap interval · ${ts || '-'}`;
		case 'weekly':
			return `Mingguan · ${ts || '-'}`;
		case 'monthly_cycle':
			return `Siklus bulanan · ${ts || '-'}`;
		case 'prn':
			return 'Sesuai kebutuhan';
		default:
			return ts || pattern;
	}
}
