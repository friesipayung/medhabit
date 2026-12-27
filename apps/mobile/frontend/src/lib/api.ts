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
	HistoryDoseView,
	HistoryLogView,
	NoteView,
	NoteInput,
	CareInviteCreated,
	CareInvitePreview,
	CareLinkView,
	CarePatientView,
	CareOverviewView,
	CareTodayView,
	CareDoseSlotView,
	CareMedicationView,
	CareStockView,
	CareNoteView,
	CarePatientDetail
} from '../../bindings/github.com/friesipayung/medhabit/apps/mobile/internal/app/models';

export type { State as AuthState } from '../../bindings/github.com/friesipayung/medhabit/apps/mobile/internal/session/models';
export type { Status as SyncStatus } from '../../bindings/github.com/friesipayung/medhabit/apps/mobile/internal/sync/models';
export type { Conflict } from '../../bindings/github.com/friesipayung/medhabit/apps/mobile/internal/store/models';

export function errMessage(e: unknown): string {
	if (typeof e === 'string') return e;
	if (e && typeof e === 'object' && 'message' in e && typeof (e as { message?: unknown }).message === 'string') {
		return (e as { message: string }).message;
	}
	return 'Terjadi kesalahan. Coba lagi.';
}
