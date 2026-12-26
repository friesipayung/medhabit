package app

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"time"

	"github.com/friesipayung/medhabit/apps/mobile/internal/session"
	"github.com/friesipayung/medhabit/apps/mobile/internal/store"
	"github.com/friesipayung/medhabit/apps/mobile/internal/sync"
)

// AuthState mengembalikan status sesi tersimpan tanpa menghubungi server.
func (a *App) AuthState() session.State {
	return a.sess.State()
}

// RestoreSession memuat sesi dari secure storage dan mencoba refresh token.
func (a *App) RestoreSession() (session.State, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 8*time.Second)
	defer cancel()
	state, err := a.sess.Load(ctx)
	if err == nil && state.Authenticated {
		a.startTicker()
		a.scheduleSync()
	}
	return state, err
}

// Register membuat akun, memetakan data lokal, lalu mulai sinkronisasi.
func (a *App) Register(displayName, email, password string) (session.State, error) {
	displayName = strings.TrimSpace(displayName)
	email = strings.TrimSpace(strings.ToLower(email))
	if displayName == "" {
		return session.State{}, errors.New("nama wajib diisi")
	}
	if email == "" || !strings.Contains(email, "@") {
		return session.State{}, errors.New("email tidak valid")
	}
	if len(password) < 8 {
		return session.State{}, errors.New("kata sandi minimal 8 karakter")
	}
	if err := a.st.EnsureLocalData(); err != nil {
		return session.State{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	state, err := a.sess.Register(ctx, displayName, email, password)
	if err != nil {
		return session.State{}, err
	}
	a.startTicker()
	if err := a.syncer.Connect(ctx, true); err != nil {
		return state, err
	}
	_, _ = a.syncer.SyncNow(ctx)
	return state, nil
}

// Login masuk ke akun lalu memetakan data lokal ke akun tersebut.
func (a *App) Login(email, password string) (session.State, error) {
	email = strings.TrimSpace(strings.ToLower(email))
	if email == "" {
		return session.State{}, errors.New("email wajib diisi")
	}
	if password == "" {
		return session.State{}, errors.New("kata sandi wajib diisi")
	}
	if err := a.st.EnsureLocalData(); err != nil {
		return session.State{}, err
	}
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()
	state, err := a.sess.Login(ctx, email, password)
	if err != nil {
		return session.State{}, err
	}
	a.startTicker()
	if err := a.syncer.Connect(ctx, false); err != nil {
		return state, err
	}
	_, _ = a.syncer.SyncNow(ctx)
	return state, nil
}

// Logout menolak bila outbox masih berisi perubahan, lalu membersihkan data akun.
func (a *App) Logout() error {
	pending, err := a.st.CountOutbox()
	if err != nil {
		return err
	}
	if pending > 0 {
		return fmt.Errorf("masih ada %d perubahan yang belum tersinkron. Sinkronkan dulu sebelum keluar", pending)
	}
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	_ = a.sess.Logout(ctx)
	if err := a.st.ResetLocalAccount(); err != nil {
		return err
	}
	return a.st.EnsureLocalData()
}

// SyncStatus mengembalikan status sinkronisasi tanpa melakukan jaringan.
func (a *App) SyncStatus() (sync.Status, error) {
	return a.syncer.Status()
}

// SyncNow menjalankan push dan pull.
func (a *App) SyncNow() (sync.Status, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	return a.syncer.SyncNow(ctx)
}

// HasLocalData menandakan ada data lokal yang perlu dikonfirmasi saat klaim akun.
func (a *App) HasLocalData() bool {
	ok, err := a.st.HasLocalData()
	if err != nil {
		return false
	}
	return ok
}

// Conflicts membaca daftar konflik sync yang belum ditutup.
func (a *App) Conflicts() ([]store.Conflict, error) {
	return a.st.ListConflicts()
}

// DismissConflict menutup satu konflik.
func (a *App) DismissConflict(id string) error {
	return a.st.ResolveConflict(id)
}
