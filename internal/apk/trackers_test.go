package apk

import (
	"archive/zip"
	"bytes"
	"testing"
)

// TestInspectTrackers_DetectsFirebase: a classes.dex with the FirebaseApp
// class name must yield a "Firebase" finding.
func TestInspectTrackers_DetectsFirebase(t *testing.T) {
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	w, err := zw.Create("classes.dex")
	if err != nil {
		t.Fatal(err)
	}
	// Minimal fake DEX body with a raw class name (search is byte-based).
	if _, err := w.Write([]byte("dex\n035\x00 ... com/google/firebase/FirebaseApp ...")); err != nil {
		t.Fatal(err)
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}

	zr, err := zip.NewReader(bytes.NewReader(buf.Bytes()), int64(buf.Len()))
	if err != nil {
		t.Fatalf("zip.NewReader: %v", err)
	}
	info := InspectTrackers(zr)
	found := false
	for _, f := range info.Findings {
		if f.SDK == "Firebase" {
			found = true
			if f.Category != "analytics" {
				t.Fatalf("category = %q, want analytics", f.Category)
			}
		}
	}
	if !found {
		t.Fatalf("Firebase not detected: %+v", info.Findings)
	}
}
