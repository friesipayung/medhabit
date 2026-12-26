package app

import (
	"context"
	"time"
)

// scheduleSync menjadwalkan sinkronisasi singkat setelah perubahan lokal.
func (a *App) scheduleSync() {
	a.autoMu.Lock()
	defer a.autoMu.Unlock()
	if !a.autoSync {
		return
	}
	if a.autoTimer != nil {
		a.autoTimer.Stop()
	}
	a.autoTimer = time.AfterFunc(1500*time.Millisecond, a.runBackgroundSync)
}

// runBackgroundSync menjalankan push dan pull tanpa memblokir UI.
func (a *App) runBackgroundSync() {
	if a.st == nil || a.syncer == nil {
		return
	}
	if connected, _ := a.st.ConnectedUserID(); connected == "" {
		return
	}
	ctx, cancel := context.WithTimeout(context.Background(), 45*time.Second)
	defer cancel()
	_, _ = a.syncer.SyncNow(ctx)
}

// startTicker memulai pengecekan berkala selama proses hidup.
func (a *App) startTicker() {
	a.autoMu.Lock()
	enabled := a.autoSync
	a.autoMu.Unlock()
	if !enabled {
		return
	}
	a.tickerOnce.Do(func() {
		go func() {
			ticker := time.NewTicker(60 * time.Second)
			defer ticker.Stop()
			for range ticker.C {
				a.runBackgroundSync()
			}
		}()
	})
}
