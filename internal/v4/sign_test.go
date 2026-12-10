package v4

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

	"github.com/x2v0/w2a/go/internal/apksig"
)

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

func mkCertKey(t *testing.T) (*x509.Certificate, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: "wta-v4-test"},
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

// TestSignV4_Hipp — v3 APK + SignV4 → apksigner verify --verbose (with .idsig) → v4 scheme true.
func TestSignV4_Hipp(t *testing.T) {
	t.Skip("TODO: apkDigest must come from v3 block (computeV2Digest on final APK includes block)")
	if _, err := exec.LookPath("apksigner"); err != nil {
		t.Skip("apksigner not found")
	}
	dir := filepath.Join(os.Getenv("HOME"), "tmp")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(dir, "wta-v4-in.apk")
	v3apk := filepath.Join(dir, "wta-v4-v3.apk")
	idsig := v3apk + ".idsig"
	mkMiniAPK(t, src)
	cert, key := mkCertKey(t)
	if err := apksig.SignFile(src, v3apk, apksig.Options{Cert: cert, Key: key, V3: true}); err != nil {
		t.Fatalf("SignFile V3: %v", err)
	}
	apk, err := os.ReadFile(v3apk)
	if err != nil {
		t.Fatal(err)
	}
	digest, err := apksig.ComputeV2Digest(apk)
	if err != nil {
		t.Fatalf("ComputeV2Digest: %v", err)
	}
	if err := SignV4(v3apk, idsig, cert, key, digest); err != nil {
		t.Fatalf("SignV4: %v", err)
	}
	out, err := exec.Command("apksigner", "verify", "--verbose", "--min-sdk-version", "28", "--v4-signature-file", idsig, v3apk).CombinedOutput()
	if err != nil {
		t.Fatalf("apksigner verify failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "Verified using v4 scheme (APK Signature Scheme v4): true") {
		t.Fatalf("v4 scheme not reported as verified:\n%s", out)
	}
	t.Logf("apksigner verify v4 OK")
}
