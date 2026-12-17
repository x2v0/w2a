package apksig

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"math/big"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
	"time"
)

func mkCertKeyCN(t *testing.T, cn string) (*x509.Certificate, *rsa.PrivateKey) {
	t.Helper()
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		t.Fatal(err)
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject:      pkix.Name{CommonName: cn},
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

func TestV31Sign(t *testing.T) {
	if _, err := exec.LookPath("apksigner"); err != nil {
		t.Skip("apksigner not found")
	}
	dir := t.TempDir()
	src := filepath.Join(dir, "in.apk")
	dst := filepath.Join(dir, "out.apk")
	mkMiniAPK(t, src)
	oldCert, oldKey := mkCertKeyCN(t, "wta-old")
	newCert, newKey := mkCertKeyCN(t, "wta-new")
	lineage := &Lineage{}
	if err := lineage.AddRotation(oldCert, oldKey, newCert); err != nil {
		t.Fatalf("AddRotation: %v", err)
	}
	if err := SignFile(src, dst, Options{Cert: newCert, Key: newKey, V31: true, Lineage: lineage}); err != nil {
		t.Fatalf("SignFile V31: %v", err)
	}
	out, err := exec.Command("apksigner", "verify", "--verbose", "--min-sdk-version", "28", "--print-certs", dst).CombinedOutput()
	if err != nil {
		t.Fatalf("apksigner verify failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "Verified using v3 scheme (APK Signature Scheme v3): true") {
		t.Fatalf("v3 scheme not reported as verified:\n%s", out)
	}
	t.Logf("apksigner verify v3.1 (rotation) OK")
}
