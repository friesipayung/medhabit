package app

import (
	"errors"
	"strings"
	"time"

	"github.com/friesipayung/medhabit/apps/mobile/internal/store"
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
		updated, err := a.st.UpdateNote(store.Note{ID: in.ID, NoteDate: in.Date, Kind: in.Kind, Text: text})
		if err != nil {
			return NoteView{}, err
		}
		return noteView(updated), nil
	}
	created, err := a.st.InsertNote(store.Note{PatientID: in.PatientID, NoteDate: in.Date, Kind: in.Kind, Text: text})
	if err != nil {
		return NoteView{}, err
	}
	return noteView(created), nil
}

// DeleteNote menghapus lunak catatan.
func (a *App) DeleteNote(id string) error { return a.st.DeleteNote(id) }
