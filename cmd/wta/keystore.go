package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/x2v0/w2a/go/internal/signing"
	"gopkg.in/yaml.v3"
)

type generateOpts struct {
	Out      string
	KeyAlias string
	CN, O, OU string
	L, ST, C string
	Validity int
	KeySize  int
	Force    bool
	NoConfig bool
}

// generateKeystore creates a PEM keystore (CERTIFICATE + RSA PRIVATE KEY),
// pure Go (no keytool).
func generateKeystore(o generateOpts) error {
	if _, err := os.Stat(o.Out); err == nil && !o.Force {
		return fmt.Errorf("keystore already exists: %s (use --force to overwrite)", o.Out)
	}
	if dir := filepath.Dir(o.Out); dir != "" && dir != "." {
		_ = os.MkdirAll(dir, 0o700)
	}
	if o.KeyAlias == "" {
		o.KeyAlias = "wta"
	}
	if o.Validity == 0 {
		o.Validity = 10000
	}
	if o.KeySize == 0 {
		o.KeySize = 2048
	}
	cn := o.CN
	if cn == "" {
		cn = "wta"
	}
	key, err := rsa.GenerateKey(rand.Reader, o.KeySize)
	if err != nil {
		return fmt.Errorf("rsa: %w", err)
	}
	notBefore := time.Now().Add(-time.Hour)
	notAfter := notBefore.Add(time.Duration(o.Validity) * 24 * time.Hour)
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return err
	}
	tmpl := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			CommonName:         cn,
			Organization:       nonEmpty(o.O),
			OrganizationalUnit: nonEmpty(o.OU),
			Locality:           nonEmpty(o.L),
			Province:           nonEmpty(o.ST),
			Country:            nonEmpty(o.C),
		},
		NotBefore:             notBefore,
		NotAfter:              notAfter,
		KeyUsage:              x509.KeyUsageDigitalSignature,
		BasicConstraintsValid: true,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return fmt.Errorf("create cert: %w", err)
	}
	cert, err := x509.ParseCertificate(der)
	if err != nil {
		return err
	}
	if err := savePEM(cert, key, o.Out); err != nil {
		return err
	}
	_ = os.Chmod(o.Out, 0o600)

	fp := fingerprintCert(cert)

	if !o.NoConfig {
		if err := updateSignYAML(o.Out, o.KeyAlias); err != nil {
			fmt.Fprintf(os.Stderr, "warn: failed to update sign.yaml: %v\n", err)
		}
	}
	fmt.Fprintf(os.Stderr, "\n[OK] keystore: %s (PEM: CERTIFICATE + RSA PRIVATE KEY)\n", o.Out)
	fmt.Fprintf(os.Stderr, "     SHA256: %s\n", fp)
	fmt.Fprintln(os.Stderr, "\n⚠  BACKUP THIS FILE!")
	return nil
}

func nonEmpty(s string) []string {
	if s == "" {
		return nil
	}
	return []string{s}
}

func fingerprintCert(cert *x509.Certificate) string {
	sum := sha256.Sum256(cert.Raw)
	return strings.ToUpper(hex.EncodeToString(sum[:]))
}

func updateSignYAML(keystore, alias string) error {
	path := signing.GlobalConfigPath()
	_ = os.MkdirAll(filepath.Dir(path), 0o700)
	c := signing.Config{}
	if data, err := os.ReadFile(path); err == nil {
		_ = yaml.Unmarshal(data, &c)
	}
	c.Keystore = keystore
	c.KeyAlias = alias
	data, err := yaml.Marshal(&c)
	if err != nil {
		return err
	}
	if err := os.WriteFile(path, data, 0o600); err != nil {
		return err
	}
	fmt.Fprintf(os.Stderr, "→ updated: %s\n", path)
	return nil
}
