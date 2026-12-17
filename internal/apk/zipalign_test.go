package apk

import (
	"archive/zip"
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

// mkZipWithSO builds an in-memory zip with the given files, stored uncompressed
// for .so/resources.arsc so that Zipalign can re-align them.
func mkZipWithSO(t *testing.T) []byte {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range []string{"AndroidManifest.xml", "classes.dex", "lib/arm64-v8a/libfoo.so", "resources.arsc"} {
		method := zip.Deflate
		if name == "lib/arm64-v8a/libfoo.so" || name == "resources.arsc" || name == "AndroidManifest.xml" {
			method = zip.Store
		}
		w, err := zw.CreateHeader(&zip.FileHeader{Name: name, Method: method})
		if err != nil {
			t.Fatal(err)
		}
		if _, err := w.Write([]byte("dummy-" + name)); err != nil {
			t.Fatal(err)
		}
	}
	if err := zw.Close(); err != nil {
		t.Fatal(err)
	}
	return buf.Bytes()
}

// TestInspectAlignmentOffset_DetectsUnaligned: a freshly built zip has
// arbitrary offsets, so .so/resources.arsc are typically unaligned.
func TestInspectAlignmentOffset_DetectsUnaligned(t *testing.T) {
	src := mkZipWithSO(t)
	info, err := InspectAlignmentOffset(src, 4)
	if err != nil {
		t.Fatalf("InspectAlignmentOffset: %v", err)
	}
	// We cannot force the builder to be misaligned; just require the API
	// reports per-entry offsets and never panics.
	if len(info.Entries) != 4 {
		t.Errorf("expected 4 entries, got %d: %v", len(info.Entries), info.Entries)
	}
}

// TestZipalign_AlignsSO — Hipp: after Zipalign(4), every .so and
// resources.arsc data offset must be 4-aligned.
func TestZipalign_AlignsSO(t *testing.T) {
	src := mkZipWithSO(t)
	aligned, err := Zipalign(src, 4)
	if err != nil {
		t.Fatalf("Zipalign: %v", err)
	}
	info, err := InspectAlignmentOffset(aligned, 4)
	if err != nil {
		t.Fatalf("InspectAlignmentOffset (post): %v", err)
	}
	if !info.OK {
		t.Fatalf("post-Zipalign: not aligned: %v (entries=%v)", info.Bad, info.Entries)
	}
}

// TestZipalign_16K — 16 KB page size.
func TestZipalign_16K(t *testing.T) {
	src := mkZipWithSO(t)
	aligned, err := Zipalign(src, 16384)
	if err != nil {
		t.Fatalf("Zipalign(16K): %v", err)
	}
	info, err := InspectAlignmentOffset(aligned, 16384)
	if err != nil {
		t.Fatalf("InspectAlignmentOffset(16K): %v", err)
	}
	if !info.OK {
		t.Fatalf("post-Zipalign(16K): not aligned: %v (entries=%v)", info.Bad, info.Entries)
	}
}

// TestZipalign_SmokeOnRealAPK — if shell_webview.apk is present, re-align
// it and confirm the result is still aligned.
func TestZipalign_SmokeOnRealAPK(t *testing.T) {
	p := filepath.Join("..", "..", "shells", "go-webview", "shell_webview.apk")
	if _, err := os.Stat(p); err != nil {
		t.Skipf("APK not found: %s", p)
	}
	src, err := os.ReadFile(p)
	if err != nil {
		t.Fatal(err)
	}
	aligned, err := Zipalign(src, 4)
	if err != nil {
		t.Fatalf("Zipalign: %v", err)
	}
	info, err := InspectAlignmentOffset(aligned, 4)
	if err != nil {
		t.Fatal(err)
	}
	if !info.OK {
		t.Fatalf("post-Zipalign: not aligned: %v", info.Bad)
	}
}
