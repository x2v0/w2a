// Sign facade over internal/apksig (pure Go, 1:1 AOSP).
// Replaces the removed apksigner-wrapper (commit 7ad821f).
// orchestrator.go:76 calls Sign(apkPath, outPath, opts).
package signing

import (
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"

	"github.com/x2v0/w2a/go/internal/apksig"
	"github.com/x2v0/w2a/go/internal/v4"
)

// Sign produces a signed APK using pure-Go schemes (v1/v2/v3/v4).
// Keystore is a PEM file (CERTIFICATE + RSA PRIVATE KEY, see Generate).
func Sign(apkPath, outPath string, opts Options) error {
	if opts.Keystore == "" {
		return fmt.Errorf("signing: keystore is empty")
	}
	pair, err := tls.LoadX509KeyPair(opts.Keystore, opts.Keystore)
	if err != nil {
		return fmt.Errorf("signing: load %q: %w", opts.Keystore, err)
	}
	leaf, err := x509.ParseCertificate(pair.Certificate[0])
	if err != nil {
		return fmt.Errorf("signing: parse cert: %w", err)
	}
	rsaKey, ok := pair.PrivateKey.(*rsa.PrivateKey)
	if !ok {
		return fmt.Errorf("signing: private key is not RSA")
	}

	v1, v2, v3, v4s := opts.V1, opts.V2, opts.V3, opts.V4
	if !opts.ExplicitScheme && !v1 && !v2 && !v3 && !v4s {
		v2 = true
	}

	if err := apksig.SignFile(apkPath, outPath, apksig.Options{
		Cert: leaf, Key: rsaKey,
		V1: v1, V2: v2, V3: v3,
	}); err != nil {
		return fmt.Errorf("signing: %w", err)
	}
	if v4s {
		data, err := os.ReadFile(outPath)
		if err != nil {
			return fmt.Errorf("signing: v4 read: %w", err)
		}
		digest, err := apksig.ExtractV3ApkDigest(data)
		if err != nil {
			return fmt.Errorf("signing: v4 digest: %w", err)
		}
		if err := v4.SignV4(outPath, outPath+".idsig", leaf, rsaKey, digest); err != nil {
			return fmt.Errorf("signing: v4: %w", err)
		}
	}
	return nil
}
