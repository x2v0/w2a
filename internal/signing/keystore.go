package signing

import (
	"bytes"
	"crypto/rsa"
	"crypto/tls"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
	"strings"
)

// LoadKeystore auto-detects PEM, PKCS#12, or JKS and returns the leaf cert + RSA key.
// PEM: tls.LoadX509KeyPair. PKCS#12: ParsePKCS12 (PBES2/PBKDF2/AES-CBC).
// JKS: not yet supported.
func LoadKeystore(path, password string) (*x509.Certificate, *rsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, fmt.Errorf("keystore: %w", err)
	}
	if bytes.HasPrefix(data, []byte("-----BEGIN")) {
		// PEM: try single-file pair, fall back to tls.LoadX509KeyPair.
		pair, err := tls.LoadX509KeyPair(path, path)
		if err != nil {
			return nil, nil, fmt.Errorf("keystore: PEM: %w", err)
		}
		leaf, err := x509.ParseCertificate(pair.Certificate[0])
		if err != nil {
			return nil, nil, fmt.Errorf("keystore: parse cert: %w", err)
		}
		rsaKey, ok := pair.PrivateKey.(*rsa.PrivateKey)
		if !ok {
			return nil, nil, fmt.Errorf("keystore: private key is not RSA")
		}
		return leaf, rsaKey, nil
	}
	if len(data) >= 4 && data[0] == 0xfe && data[1] == 0xed && data[2] == 0xfe && data[3] == 0xed {
		return nil, nil, fmt.Errorf("keystore: JKS not supported yet (use PEM or PKCS#12)")
	}
	// PKCS#12 (DER SEQUENCE, tag 0x30).
	if len(data) >= 1 && data[0] == 0x30 {
		return ParsePKCS12(data, password)
	}
	return nil, nil, fmt.Errorf("keystore: unknown format (want PEM, PKCS#12, JKS)")
}

var _ = pem.Decode
var _ = strings.TrimPrefix
