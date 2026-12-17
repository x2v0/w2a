package signing

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/pem"
	"math/big"
	"os"
	"time"
)

// GenerateOpts controls Generate.
type GenerateOpts struct {
	Bits     int    // RSA key size (default 2048)
	Validity int    // days (default 10000)
	CN       string // Common Name (default "wta")
}

// Generate creates a PEM keystore (CERTIFICATE + RSA PRIVATE KEY in one file).
func Generate(path string, opts GenerateOpts) error {
	bits := opts.Bits
	if bits == 0 {
		bits = 2048
	}
	validity := opts.Validity
	if validity == 0 {
		validity = 10000
	}
	cn := opts.CN
	if cn == "" {
		cn = "wta"
	}
	key, err := rsa.GenerateKey(rand.Reader, bits)
	if err != nil {
		return err
	}
	tmpl := &x509.Certificate{
		SerialNumber: big.NewInt(time.Now().UnixNano()),
		Subject:      pkix.Name{CommonName: cn},
		NotBefore:    time.Now().Add(-time.Hour),
		NotAfter:     time.Now().Add(time.Duration(validity) * 24 * time.Hour),
		KeyUsage:     x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		IsCA:         false,
	}
	der, err := x509.CreateCertificate(rand.Reader, tmpl, tmpl, &key.PublicKey, key)
	if err != nil {
		return err
	}
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: der})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})
	return os.WriteFile(path, append(certPEM, keyPEM...), 0o600)
}
