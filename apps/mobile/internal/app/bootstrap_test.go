package app

import (
	"testing"
)

func TestBootstrapReportsServerURL(t *testing.T) {
	t.Setenv("MEDHABIT_SERVER_URL", "http://127.0.0.1:18090/")
	a := New(openTestStore(t, "bootstrap-url"))

	boot, err := a.Bootstrap()
	if err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	if boot.ServerURL != "http://127.0.0.1:18090" {
		t.Fatalf("ServerURL = %q, ingin http://127.0.0.1:18090", boot.ServerURL)
	}
}

func TestBootstrapServerURLFallsBackToProduction(t *testing.T) {
	t.Setenv("MEDHABIT_SERVER_URL", "")
	a := New(openTestStore(t, "bootstrap-default"))

	boot, err := a.Bootstrap()
	if err != nil {
		t.Fatalf("Bootstrap: %v", err)
	}
	if boot.ServerURL != "https://medhabit.fhs.my.id" {
		t.Fatalf("ServerURL = %q, ingin https://medhabit.fhs.my.id", boot.ServerURL)
	}
}
