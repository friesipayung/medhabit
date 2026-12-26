package app

// track memasukkan mutasi sinkron bila perangkat sedang terhubung ke akun.
func (a *App) track(entity, entityID, op string, baseRev int, payload any) {
	if a.syncer == nil {
		return
	}
	_ = a.syncer.Enqueue(entity, entityID, op, baseRev, payload)
	if connected, _ := a.st.ConnectedUserID(); connected != "" {
		a.scheduleSync()
	}
}
