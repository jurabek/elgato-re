package main

import (
	"strings"
	"testing"
)

func TestRejectRootBeforeInitializingGUI(t *testing.T) {
	if err := checkDesktopUser(0); err == nil || !strings.Contains(err.Error(), "do not run hd60x-ui with sudo") {
		t.Fatalf("root should receive a useful desktop-session error, got %v", err)
	}
	if err := checkDesktopUser(1000); err != nil {
		t.Fatalf("normal desktop user rejected: %v", err)
	}
}
