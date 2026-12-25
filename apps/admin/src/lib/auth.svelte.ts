import type { AdminUser } from '#lib/api.ts';

export interface NavItem {
	label: string;
	href: string;
	icon: string;
	scope: string;
	scopes?: string[];
}

class AuthStore {
	user = $state<AdminUser | null>(null);
	booted = $state(false);

	setUser(user: AdminUser) {
		this.user = user;
		this.booted = true;
	}

	clear() {
		this.user = null;
		this.booted = true;
	}

	get scopes(): string[] {
		const s = this.user?.admin_scope;
		return Array.isArray(s) ? s : [];
	}

	get hasFullScope(): boolean {
		return this.scopes.length === 0;
	}

	can(scope: string): boolean {
		if (!this.user) return false;
		return this.hasFullScope || this.scopes.includes(scope);
	}

	canAny(...scopes: string[]): boolean {
		if (!this.user) return false;
		if (this.hasFullScope) return true;
		return scopes.some((s) => this.scopes.includes(s));
	}

	/** Path pertama yang boleh dibuka admin berdasarkan scope. */
	homePath(): string {
		if (this.can('reports')) return '/admin';
		if (this.can('users')) return '/admin/users';
		if (this.can('catalog')) return '/admin/catalog';
		if (this.can('notifications')) return '/admin/jobs';
		return '/admin';
	}
}

export const auth = new AuthStore();

export function scopeLabel(scope: string): string {
	switch (scope) {
		case 'reports':
			return 'Laporan';
		case 'users':
			return 'Pengguna';
		case 'catalog':
			return 'Katalog';
		case 'notifications':
			return 'Notifikasi';
		default:
			return scope;
	}
}

export function roleLabel(role: string): string {
	return role === 'admin' ? 'Admin' : 'Pengguna';
}
