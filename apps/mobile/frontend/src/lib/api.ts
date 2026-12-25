import * as Service from '../../bindings/github.com/friesipayung/medhabit/apps/mobile/medhabitservice';

export { Service };

export type {
	Bootstrap,
	PatientView,
	SettingsView,
	PatientInput,
	TimeView,
	ScheduleView,
	MedicationView,
	MedicationInput,
	TodayView,
	DoseView,
	PRNView,
	DoseActionInput,
	StockInput,
	StockView,
	StockTxView,
	AdherenceView,
	DayAdherenceView,
	MedAdherenceView,
	HistoryView,
	HistoryLogView,
	NoteView,
	NoteInput
} from '../../bindings/github.com/friesipayung/medhabit/apps/mobile/internal/app/models';

export function errMessage(e: unknown): string {
	if (typeof e === 'string') return e;
	if (e && typeof e === 'object' && 'message' in e && typeof (e as { message?: unknown }).message === 'string') {
		return (e as { message: string }).message;
	}
	return 'Terjadi kesalahan. Coba lagi.';
}
