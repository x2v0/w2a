package aab

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func TestBundleConfig(t *testing.T) {
	b := BuildBundleConfig()
	if len(b) == 0 {
		t.Fatalf("BuildBundleConfig returned empty")
	}
	v, err := ParseBundleConfigVersion(b)
	if err != nil {
		t.Fatalf("ParseBundleConfigVersion: %v", err)
	}
	if v != BundleConfigVersion {
		t.Fatalf("version = %q, want %q", v, BundleConfigVersion)
	}
}

func TestBuildAAB_Structure(t *testing.T) {
	p := os.Getenv("WTA_TEST_APK")
	if p == "" {
		p = filepath.Join("..", "..", "shells", "go-webview", "shell_webview.apk")
	}
	if _, err := os.Stat(p); err != nil {
		t.Skipf("APK not found: %s", p)
	}
	dir := t.TempDir()
	aabPath := filepath.Join(dir, "out.aab")
	if err := BuildAAB(p, aabPath); err != nil {
		t.Fatalf("BuildAAB: %v", err)
	}
	data, err := os.ReadFile(aabPath)
	if err != nil {
		t.Fatal(err)
	}
	zr, err := zip.NewReader(bytes.NewReader(data), int64(len(data)))
	if err != nil {
		t.Fatalf("zip: %v", err)
	}
	want := []string{
		"BundleConfig.pb",
		"base/manifest/AndroidManifest.xml",
		"base/dex/classes.dex",
		"base/resources.arsc",
	}
	have := map[string]bool{}
	for _, f := range zr.File {
		have[f.Name] = true
	}
	for _, w := range want {
		if !have[w] {
			t.Errorf("AAB missing %q (have %v)", w, keys(have))
		}
	}
}

func keys(m map[string]bool) []string {
	var out []string
	for k := range m {
		out = append(out, k)
	}
	return out
}
