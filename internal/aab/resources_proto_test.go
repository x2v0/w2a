package aab

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/x2v0/w2a/go/internal/apk"
	"github.com/x2v0/w2a/go/internal/arsc"
)

func TestResourcesProto(t *testing.T) {
	p := os.Getenv("WTA_TEST_APK")
	if p == "" {
		p = filepath.Join("..", "..", "shells", "go-webview", "shell_webview.apk")
	}
	if _, err := os.Stat(p); err != nil {
		t.Skipf("APK not found: %s", p)
	}
	a, err := apk.LoadAPK(p)
	if err != nil {
		t.Fatalf("LoadAPK: %v", err)
	}
	e := a.Archive.Get("resources.arsc")
	if e == nil {
		t.Skip("no resources.arsc")
	}
	tbl, err := arsc.ParseTable(e.Data)
	if err != nil {
		t.Fatalf("ParseTable: %v", err)
	}
	data := ARSCToProtoResourceTable(tbl)
	if len(data) == 0 {
		t.Fatal("empty resources.pb")
	}
	if !bytesContains(data, []byte("com.webtoapp")) {
		t.Errorf("resources.pb missing package name")
	}
	t.Logf("resources.pb: %d bytes, first16=%x", len(data), data[:min(16, len(data))])
	for i, pkg := range tbl.Packages {
		t.Logf("pkg[%d]: id=0x%02x name=%q types=%d", i, pkg.ID, pkg.Name, len(pkg.Types))
		for tid, list := range pkg.Types {
			t.Logf("  type[0x%02x]: %d chunks", tid, len(list))
			for _, tt := range list {
				t.Logf("    entries=%d config=%v", tt.EntryCount, tt.Config)
			}
		}
	}
}


func bytesContains(haystack, needle []byte) bool {
	if len(needle) == 0 {
		return true
	}
	for i := 0; i+len(needle) <= len(haystack); i++ {
		ok := true
		for j := 0; j < len(needle); j++ {
			if haystack[i+j] != needle[j] {
				ok = false
				break
			}
		}
		if ok {
			return true
		}
	}
	return false
}
