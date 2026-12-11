package apk

import (
	"os"
	"testing"
)

// TestInspectPermissions_Hipp checks classification on a real APK (skip if absent).
func TestInspectPermissions_Hipp(t *testing.T) {
	apkPath := os.Getenv("WTA_TEST_APK")
	if apkPath == "" {
		apkPath = "../../shells/go-webview/shell_webview.apk"
	}
	if _, err := os.Stat(apkPath); err != nil {
		t.Skip("no test APK")
	}
	a, err := LoadAPK(apkPath)
	if err != nil {
		t.Fatalf("LoadAPK: %v", err)
	}
	info := a.InspectPermissions()
	if info.Total != len(info.Dangerous)+len(info.Normal)+len(info.Signature)+len(info.Unknown) {
		t.Fatalf("Total %d != sum of categories", info.Total)
	}
}
