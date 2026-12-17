package apksig

import (
	"archive/zip"
	"bytes"
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

// mkMiniAPK writes a tiny APK (zip) with a few files into path.
func mkMiniAPK(t *testing.T, path string) {
	t.Helper()
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, name := range []string{"AndroidManifest.xml", "classes.dex", "resources.arsc"} {
		w, err := zw.Create(name)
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
	if err := os.WriteFile(path, buf.Bytes(), 0o644); err != nil {
		t.Fatal(err)
	}
}

// mkCertKey generates a self-signed RSA 2048 cert+key for tests.
func mkCertKey(t *testing.T) (*x509.Certificate, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "wta-test"},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		t.Fatal(err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		t.Fatal(err)
	}
	return cert, key
}

// TestV2Sign verifies that V2 signing produces an APK accepted by
// apksigner verify. Skips if apksigner is unavailable (CI without SDK).
func TestV2Sign(t *testing.T) {
	if _, err := exec.LookPath("apksigner"); err != nil {
		t.Skip("apksigner not found; skipping V2 Hipp test")
	}
	dir := filepath.Join(os.Getenv("HOME"), "tmp")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(dir, "wta-v2-in.apk")
	dst := filepath.Join(dir, "wta-v2-debug.apk")
	mkMiniAPK(t, src)
	cert, key := mkCertKey(t)
	// diagnose: SPKI in cert must match marshaled public key
	spki, err := x509.MarshalPKIXPublicKey(&key.PublicKey)
	if err != nil {
		t.Fatalf("marshal SPKI: %v", err)
	}
	if !bytes.Equal(spki, cert.RawSubjectPublicKeyInfo) {
		t.Fatalf("SPKI mismatch:\n  cert:     %x\n  marshaled:%x", cert.RawSubjectPublicKeyInfo, spki)
	}
	if err := SignFile(src, dst, Options{Cert: cert, Key: key, V2: true}); err != nil {
		t.Fatalf("SignFile V2: %v", err)
	}
	out, err := exec.Command("apksigner", "verify", "--verbose", "--min-sdk-version", "28", dst).CombinedOutput()
	if err != nil {
		t.Fatalf("apksigner verify failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "Verified using v2 scheme (APK Signature Scheme v2): true") {
		t.Fatalf("v2 scheme not reported as verified:\n%s", out)
	}
	t.Logf("apksigner verify OK:\n%s", out)

	st, _ := os.Stat(dst)
	if st == nil || st.Size() == 0 {
		t.Fatal("output APK empty")
	}
}
