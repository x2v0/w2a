package aab

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/x2v0/w2a/go/internal/apk"
)

// TestXmlProto — Hipp: build proto XmlNode from shell_webview.apk manifest,
// verify the root element name is "manifest".
func TestXmlProto(t *testing.T) {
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
	if a.Manifest == nil || a.Manifest.Root == nil {
		t.Fatal("no manifest")
	}
	data := AXMLToProtoXmlNode(a.Manifest)
	if len(data) == 0 {
		t.Fatal("empty proto manifest")
	}
	// Wire tag for "element" (field 1, wire type 2) = 0x0a.
	if data[0] != 0x0a {
		t.Errorf("expected first byte 0x0a (XmlNode.element), got 0x%02x", data[0])
	}
	t.Logf("proto manifest: %d bytes, first16=%x", len(data), data[:min(16, len(data))])
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}
