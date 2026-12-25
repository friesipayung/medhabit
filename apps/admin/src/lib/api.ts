export interface AdminUser {
	id: string;
	display_name: string;
	email: string;
	role: string;
	admin_scope: string[] | null;
	is_active: boolean;
	last_login_at: string | null;
	created_at: string;
}

export interface AdminStats {
	users_total: number;
	users_active: number;
	medications_active: number;
	sync_pending: number;
}

export interface UserListResponse {
	users: AdminUser[];
	total: number;
	page: number;
	page_size: number;
}

export interface Identity {
	provider: string;
	email: string;
	email_verified: boolean;
	created_at: string;
}

export interface UserDetail extends AdminUser {
	identities: Identity[];
}

export interface Preset {
	id: string;
	status: 'draft' | 'published' | 'archived';
	name: string;
	generic_name: string;
	rxterm: string;
	atc: string;
	dose_value: string | null;
	dose_unit: string;
	route: string;
	dosage_form: string;
	strength_note: string;
	default_schedule: unknown;
	extra_meta: unknown;
	created_by: string | null;
	updated_by: string | null;
	created_at: string;
	updated_at: string;
	published_at: string | null;
	archived_at: string | null;
}

export interface PresetListResponse {
	presets: Preset[];
	total: number;
	page: number;
	page_size: number;
}

export interface AuditEntry {
	id: string;
	actor_id: string;
	actor_role: string;
	action: string;
	entity_type: string;
	entity_id: string | null;
	patient_id: string | null;
	reason: string | null;
	before_state: unknown;
	after_state: unknown;
	created_at: string;
}

export interface AuditListResponse {
	items: AuditEntry[];
	total: number;
	page: number;
	page_size: number;
}

export interface JobsResponse {
	jobs: unknown[];
}

export class ApiError extends Error {
	status: number;
	code: string;
	details: unknown;

	constructor(status: number, code: string, message: string, details?: unknown) {
		super(message);
		this.name = 'ApiError';
		this.status = status;
		this.code = code;
		this.details = details;
	}
}

interface RequestOptions {
	method?: string;
	body?: unknown;
	noRetry?: boolean;
	signal?: AbortSignal;
}

const API_BASE = '/api/v1';

async function parseError(res: Response): Promise<ApiError> {
	let code = 'ERROR';
	let message = `Permintaan gagal (${res.status})`;
	let details: unknown;
	try {
		const payload = await res.json();
		const err = payload?.error;
		if (err && typeof err === 'object') {
			if (typeof err.code === 'string') code = err.code;
			if (typeof err.message === 'string') message = err.message;
			if ('details' in err) details = err.details;
		}
	} catch {
		// respons bukan JSON
	}
	return new ApiError(res.status, code, message, details);
}

async function doFetch(path: string, opts: RequestOptions = {}): Promise<Response> {
	const headers: Record<string, string> = { accept: 'application/json' };
	let body: BodyInit | undefined;
	if (opts.body !== undefined) {
		headers['content-type'] = 'application/json';
		body = JSON.stringify(opts.body);
	}
	return fetch(API_BASE + path, {
		method: opts.method ?? 'GET',
		headers,
		body,
		credentials: 'include',
		signal: opts.signal
	});
}

let refreshInFlight: Promise<AdminUser | null> | null = null;

/** Memutar sesi admin memakai cookie refresh. Null bila sesi tidak berlaku. */
export function refreshAdmin(): Promise<AdminUser | null> {
	if (refreshInFlight) return refreshInFlight;
	refreshInFlight = (async () => {
		try {
			const res = await doFetch('/admin/refresh', { method: 'POST' });
			if (!res.ok) return null;
			const payload = await res.json();
			return (payload?.data?.user as AdminUser) ?? null;
		} catch {
			return null;
		} finally {
			refreshInFlight = null;
		}
	})();
	return refreshInFlight;
}

function notifySession(user: AdminUser) {
	window.dispatchEvent(new CustomEvent<AdminUser>('admin:session', { detail: user }));
}

function notifyUnauthorized() {
	window.dispatchEvent(new CustomEvent('admin:unauthorized'));
}

/** Request ke API admin, dengan retry satu kali setelah refresh token. */
export async function adminApi<T>(path: string, opts: RequestOptions = {}): Promise<T> {
	let res = await doFetch(path, opts);
	if (res.status === 401 && !opts.noRetry) {
		const refreshed = await refreshAdmin();
		if (refreshed) {
			notifySession(refreshed);
			res = await doFetch(path, opts);
		} else {
			notifyUnauthorized();
		}
	}
	if (res.status === 204) return undefined as T;
	if (!res.ok) throw await parseError(res);
	const payload = await res.json();
	return payload?.data as T;
}

export function loginAdmin(email: string, password: string): Promise<{ user: AdminUser; access_expires_in: number }> {
	return adminApi('/admin/login', {
		method: 'POST',
		body: { email, password },
		noRetry: true
	});
}

export async function logoutAdmin(): Promise<void> {
	await adminApi('/admin/logout', { method: 'POST', noRetry: true });
}
