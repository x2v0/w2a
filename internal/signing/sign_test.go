package signing

import (
	"bytes"
	"os"
	"os/exec"
	"path/filepath"
	"testing"
)

// TestSignV2_Hipp: Generate -> Sign(v2) -> apksigner verify PASS.
func TestSignV2_Hipp(t *testing.T) {
	apk := "../../shells/go-webview/shell_webview.apk"
	if _, err := os.Stat(apk); err != nil {
		t.Skip("no shell_webview.apk")
	}
	dir := t.TempDir()
	key := filepath.Join(dir, "key.pem")
	if err := Generate(key, GenerateOpts{}); err != nil {
		t.Fatalf("generate: %v", err)
	}
	out := filepath.Join(dir, "signed.apk")
	if err := Sign(apk, out, Options{Keystore: key, V2: true, ExplicitScheme: true}); err != nil {
		t.Fatalf("sign: %v", err)
	}
	cmd := exec.Command("apksigner", "verify", "--verbose", "--min-sdk-version", "28", out)
	b, err := cmd.CombinedOutput()
	if err != nil {
		t.Fatalf("apksigner verify: %v\n%s", err, b)
	}
	if !bytes.Contains(b, []byte("Verified using v2 scheme (APK Signature Scheme v2): true")) {
		t.Fatalf("v2 not verified:\n%s", b)
	}
}
