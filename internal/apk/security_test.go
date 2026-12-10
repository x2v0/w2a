package apk

import (
	"os"
	"path/filepath"
	"testing"
)

// TestInspectSecurity — Hipp test on the shipped shell_webview.apk.
// Skips if the APK is not present (WTA_TEST_APK or default path).
func TestInspectSecurity(t *testing.T) {
	p := os.Getenv("WTA_TEST_APK")
	if p == "" {
		p = filepath.Join("..", "..", "shells", "go-webview", "shell_webview.apk")
	}
	if _, err := os.Stat(p); err != nil {
		t.Skipf("APK not found: %s", p)
	}
	a, err := LoadAPK(p)
	if err != nil {
		t.Fatalf("LoadAPK: %v", err)
	}
	info := a.InspectSecurity()
	// Known facts about shell_webview.apk (see CHANGELOG 2026-12-10 inspect --security).
	if !info.Debuggable {
		t.Errorf("shell_webview.apk: expected debuggable=true, got false")
	}
	if !info.UsesCleartextTraffic {
		t.Errorf("shell_webview.apk: expected usesCleartextTraffic=true, got false")
	}
	if !info.LowTargetSdk {
		t.Errorf("shell_webview.apk: expected LowTargetSdk=true (targetSdk<33), got false")
	}
	if len(info.Findings) < 3 {
		t.Errorf("expected >=3 findings, got %d: %v", len(info.Findings), info.Findings)
	}
	if len(info.ExportedComponents) < 1 {
		t.Errorf("expected >=1 exported component, got %d", len(info.ExportedComponents))
	}
	t.Logf("findings: %v", info.Findings)
}
