package app

import (
	"errors"
	"strings"
	"time"

	"github.com/friesipayung/medhabit/apps/mobile/internal/store"
	"github.com/friesipayung/medhabit/apps/mobile/internal/sync"
	"github.com/friesipayung/medhabit/pkg/domain"
)

func noteView(n store.Note) NoteView {
	return NoteView{ID: n.ID, PatientID: n.PatientID, Date: n.NoteDate, Kind: n.Kind,
		Text: n.Text, CreatedAt: n.CreatedAt}
}

// ListNotes mengembalikan catatan aktif seorang pasien.
func (a *App) ListNotes(patientID string) ([]NoteView, error) {
	if _, err := a.st.GetPatient(patientID); err != nil {
		return nil, err
	}
	list, err := a.st.ListNotes(patientID)
	if err != nil {
		return nil, err
	}
	out := make([]NoteView, 0, len(list))
	for _, n := range list {
		out = append(out, noteView(n))
	}
	return out, nil
}

// SaveNote menambah atau mengubah catatan.
func (a *App) SaveNote(in NoteInput) (NoteView, error) {
	if _, err := a.st.GetPatient(in.PatientID); err != nil {
		return NoteView{}, errors.New("pasien tidak ditemukan")
	}
	text := strings.TrimSpace(in.Text)
	if text == "" {
		return NoteView{}, errors.New("isi catatan wajib diisi")
	}
	if len([]rune(text)) > 4000 {
		return NoteView{}, errors.New("catatan maksimal 4000 karakter")
	}
	if in.Date == "" {
		in.Date = time.Now().In(loadLoc("Asia/Jakarta")).Format(domain.DateLayout)
	}
	if _, err := time.ParseInLocation(domain.DateLayout, in.Date, time.UTC); err != nil {
		return NoteView{}, errors.New("tanggal catatan harus YYYY-MM-DD")
	}
	allowed := map[string]bool{"symptom": true, "side_effect": true, "question": true, "other": true}
	if in.Kind == "" {
		in.Kind = "other"
	}
	if !allowed[in.Kind] {
		return NoteView{}, errors.New("jenis catatan tidak dikenal")
	}
	if in.ID != "" {
		old, err := a.st.GetNote(in.ID)
		if err != nil {
			return NoteView{}, err
		}
		updated, err := a.st.UpdateNote(store.Note{ID: in.ID, NoteDate: in.Date, Kind: in.Kind, Text: text})
		if err != nil {
			return NoteView{}, err
		}
		a.track("patient_note", updated.ID, "upsert", old.Rev, sync.NotePayload(updated))
		return noteView(updated), nil
	}
	created, err := a.st.InsertNote(store.Note{PatientID: in.PatientID, NoteDate: in.Date, Kind: in.Kind, Text: text})
	if err != nil {
		return NoteView{}, err
	}
	if saved, err := a.st.GetNote(created.ID); err == nil {
		created = saved
	}
	a.track("patient_note", created.ID, "upsert", 0, sync.NotePayload(created))
	return noteView(created), nil
}

// DeleteNote menghapus lunak catatan.
func (a *App) DeleteNote(id string) error {
	old, err := a.st.GetNote(id)
	if err != nil {
		return err
	}
	if err := a.st.DeleteNote(id); err != nil {
		return err
	}
	a.track("patient_note", id, "delete", old.Rev, map[string]any{})
	return nil
}
