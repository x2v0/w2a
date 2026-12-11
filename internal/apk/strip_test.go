package apk

import (
	"debug/elf"
	"os"
	"os/exec"
	"strings"
	"testing"
)

// TestStripELF_Debug_Hipp: a real .so from shell_webview.apk loses .debug_*/.symtab.
// Skipped if objcopy/strip or the APK are absent.
func TestStripELF_Debug_Hipp(t *testing.T) {
	if _, err := exec.LookPath("objcopy"); err != nil {
		if _, err := exec.LookPath("strip"); err != nil {
			t.Skip("no objcopy/strip (pkg install binutils)")
		}
	}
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
	var soData []byte
	var soName string
	for _, e := range a.Archive.Entries {
		if strings.HasPrefix(e.Name, "lib/") && strings.HasSuffix(e.Name, ".so") {
			soData = e.Data
			soName = e.Name
			break
		}
	}
	if soData == nil {
		t.Skip("no .so in APK")
	}
	stripped, err := StripELF(soData, StripDebug)
	if err != nil {
		t.Fatalf("StripELF(%s): %v", soName, err)
	}
	if len(stripped) >= len(soData) {
		t.Fatalf("strip did not shrink (%d -> %d)", len(soData), len(stripped))
	}
	f, err := elf.NewFile(strings.NewReader(string(stripped)))
	if err != nil {
		t.Fatalf("elf.NewFile: %v", err)
	}
	for _, s := range f.Sections {
		if strings.HasPrefix(s.Name, ".debug_") {
			t.Fatalf("section %q survived strip", s.Name)
		}
	}
}
