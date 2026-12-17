package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestInitFromAPK(t *testing.T) {
	p := os.Getenv("WTA_TEST_APK")
	if p == "" {
		p = filepath.Join("..", "..", "shells", "go-webview", "shell_webview.apk")
	}
	if _, err := os.Stat(p); err != nil {
		t.Skipf("APK not found: %s", p)
	}
	y, err := initFromAPK(p)
	if err != nil {
		t.Fatalf("initFromAPK: %v", err)
	}
	for _, s := range []string{
		"package: com.webtoapp",
		"versionCode: 71",
		"type: custom",
		"minApi: 24",
		"targetApi: 28",
		"align: 4",
	} {
		if !strings.Contains(y, s) {
			t.Errorf("YAML missing %q\n---\n%s", s, y)
		}
	}
	if !strings.Contains(y, "2.6.9") {
		t.Errorf("YAML missing versionName 2.6.9\n---\n%s", y)
	}
	t.Logf("YAML:\n%s", y)
}
