package apk

import (
	"archive/zip"
	"bytes"
	"testing"
)

// TestInspectPII_DetectsKey: an AIza key in assets/ must be found; mask must not leak it.
func TestInspectPII_DetectsKey(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("assets/app.js")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := w.Write([]byte("const key = \"AIzaSyA1234567890abcdefghijklmnopqrsTUV\";\n")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	zr, err := LoadZip(buf.Bytes())
	if err != nil {
		t.Fatalf("LoadZip: %v", err)
	}
	a := &APK{Archive: zr}
	info := a.InspectPII()
	found := false
	for _, f := range info.Findings {
		if f.Kind == "google-api-key" {
			found = true
			if len(f.Match) >= 6 && f.Match[2:5] != "***" {
				t.Fatalf("mask leaked: %q", f.Match)
			}
		}
	}
	if !found {
		t.Fatalf("AIza key not detected: %+v", info.Findings)
	}
}
