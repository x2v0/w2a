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

// TestV3Sign — Hipp test: v3 signing produces an APK accepted by
// apksigner verify --v3 --verbose (Verified using v3 scheme: true).
// Skips if apksigner is unavailable.
func TestV3Sign(t *testing.T) {
	if _, err := exec.LookPath("apksigner"); err != nil {
		t.Skip("apksigner not found; skipping V3 Hipp test")
	}
	dir := filepath.Join(os.Getenv("HOME"), "tmp")
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	src := filepath.Join(dir, "wta-v3-in.apk")
	dst := filepath.Join(dir, "wta-v3-debug.apk")
	mkMiniAPK(t, src)
	cert, key := mkCertKey(t)
	if err := SignFile(src, dst, Options{Cert: cert, Key: key, V3: true}); err != nil {
		t.Fatalf("SignFile V3: %v", err)
	}
	out, err := exec.Command("apksigner", "verify", "--verbose", "--min-sdk-version", "28", dst).CombinedOutput()
	if err != nil {
		t.Fatalf("apksigner verify failed: %v\n%s", err, out)
	}
	if !strings.Contains(string(out), "Verified using v3 scheme (APK Signature Scheme v3): true") {
		t.Fatalf("v3 scheme not reported as verified:\n%s", out)
	}
	t.Logf("apksigner verify OK:\n%s", out)
}

// TestV3Sign_NoRotation — v3 without PROOF_OF_ROTATION must still verify.
func TestV3Sign_NoRotation(t *testing.T) {
	if _, err := exec.LookPath("apksigner"); err != nil {
		t.Skip("apksigner not found")
	}
	dir := filepath.Join(os.Getenv("HOME"), "tmp")
	src := filepath.Join(dir, "wta-v3norot-in.apk")
	dst := filepath.Join(dir, "wta-v3norot-debug.apk")
	mkMiniAPK(t, src)
	cert, key := mkCertKey(t)
	if err := SignFile(src, dst, Options{Cert: cert, Key: key, V3: true}); err != nil {
		t.Fatalf("SignFile V3: %v", err)
	}
	out, err := exec.Command("apksigner", "verify", "--verbose", "--min-sdk-version", "28", dst).CombinedOutput()
	if err != nil {
		t.Fatalf("apksigner verify failed: %v\n%s", err, out)
	}
	t.Logf("v3 (no rotation) verify OK")
}

// mkMiniAPK, mkCertKey — shared with v2_test.go
var _ = zip.NewWriter
var _ = bytes.NewBuffer
var _ = rand.Reader
var _ = rsa.GenerateKey
var _ = x509.CreateCertificate
var _ = pkix.Name{}
var _ = big.NewInt
var _ = time.Now
