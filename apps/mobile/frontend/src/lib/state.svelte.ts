import { Service, errMessage, type Bootstrap, type PatientView, type SettingsView } from './api';

class AppState {
	boot = $state<Bootstrap | null>(null);
	loading = $state(true);
	fatal = $state('');
	activePatientId = $state('');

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
}

export const app = new AppState();
