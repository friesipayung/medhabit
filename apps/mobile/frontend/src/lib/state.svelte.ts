import {
	Service,
	errMessage,
	type AuthState,
	type Bootstrap,
	type Conflict,
	type PatientView,
	type SettingsView,
	type SyncStatus
} from './api';

class AppState {
	boot = $state<Bootstrap | null>(null);
	loading = $state(true);
	fatal = $state('');
	activePatientId = $state('');

	auth = $state<AuthState | null>(null);
	authReady = $state(false);
	sync = $state<SyncStatus | null>(null);
	conflicts = $state<Conflict[]>([]);
	hasLocalData = $state(false);

	get authenticated(): boolean {
		return Boolean(this.auth?.authenticated);
	}

	get settings(): SettingsView | null {
		return this.boot?.settings ?? null;
	}

	get patients(): PatientView[] {
		return this.boot?.patients ?? [];
	}

	get activePatient(): PatientView | null {
		return this.patients.find((p) => p.id === this.activePatientId) ?? this.patients[0] ?? null;
	}

	get onboarded(): boolean {
		return Boolean(this.boot?.onboarded);
	}

	async init(): Promise<void> {
		this.loading = true;
		this.fatal = '';
		try {
			const b = await Service.Bootstrap();
			this.boot = b;
			const wanted = b.settings?.activePatientId ?? '';
			this.activePatientId = b.patients?.some((p) => p.id === wanted)
				? wanted
				: (b.patients?.[0]?.id ?? '');
		} catch (e) {
			this.fatal = errMessage(e);
		} finally {
			this.loading = false;
		}
	}

	async onboard(name: string, timezone: string): Promise<void> {
		const b = await Service.Onboard(name, timezone);
		this.boot = b;
		this.activePatientId = b.settings?.activePatientId ?? b.patients?.[0]?.id ?? '';
	}

	async switchPatient(id: string): Promise<void> {
		await Service.SetActivePatient(id);
		this.activePatientId = id;
	}

	async refresh(): Promise<void> {
		try {
			const b = await Service.Bootstrap();
			this.boot = b;
			if (!this.patients.some((p) => p.id === this.activePatientId)) {
				this.activePatientId = b.settings?.activePatientId ?? b.patients?.[0]?.id ?? '';
			}
		} catch {
			// pembaruan latar belakang gagal: biarkan data yang ada
		}
	}

	async restoreAuth(): Promise<void> {
		try {
			this.auth = await Service.RestoreSession();
		} catch {
			try {
				this.auth = await Service.AuthState();
			} catch {
				this.auth = null;
			}
		} finally {
			this.authReady = true;
		}
		if (this.authenticated) await this.refreshSync();
	}

	async refreshSync(): Promise<void> {
		if (!this.authenticated) {
			this.sync = null;
			this.conflicts = [];
			return;
		}
		try {
			this.sync = await Service.SyncStatus();
			this.conflicts = (await Service.Conflicts()) ?? [];
		} catch {
			// status sync bersifat tambahan
		}
	}

	async refreshLocalData(): Promise<void> {
		try {
			this.hasLocalData = await Service.HasLocalData();
		} catch {
			this.hasLocalData = false;
		}
	}

	async login(email: string, password: string): Promise<void> {
		this.auth = await Service.Login(email, password);
		this.authReady = true;
		await this.init();
		this.hasLocalData = false;
		await this.refreshSync();
	}

	async register(displayName: string, email: string, password: string): Promise<void> {
		this.auth = await Service.Register(displayName, email, password);
		this.authReady = true;
		await this.init();
		this.hasLocalData = false;
		await this.refreshSync();
	}

	async logout(): Promise<void> {
		await Service.Logout();
		this.auth = await Service.AuthState();
		this.sync = null;
		this.conflicts = [];
		this.hasLocalData = false;
		await this.init();
	}

	async syncNow(): Promise<SyncStatus | null> {
		this.sync = await Service.SyncNow();
		await this.refresh();
		this.conflicts = (await Service.Conflicts()) ?? [];
		return this.sync;
	}

	async dismissConflict(id: string): Promise<void> {
		await Service.DismissConflict(id);
		await this.refreshSync();
	}
}

export const app = new AppState();
