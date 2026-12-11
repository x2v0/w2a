package main

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"encoding/pem"
	"fmt"
	"os"
)

// loadPEM reads a PEM file containing a CERTIFICATE and an RSA PRIVATE KEY
// (PKCS#1 or PKCS#8).
func loadPEM(path string) (*x509.Certificate, *rsa.PrivateKey, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, nil, err
	}
	var cert *x509.Certificate
	var key *rsa.PrivateKey
	rest := data
	for {
		var block *pem.Block
		block, rest = pem.Decode(rest)
		if block == nil {
			break
		}
		switch block.Type {
		case "CERTIFICATE":
			if c, err := x509.ParseCertificate(block.Bytes); err == nil {
				cert = c
			}
		case "RSA PRIVATE KEY":
			if k, err := x509.ParsePKCS1PrivateKey(block.Bytes); err == nil {
				key = k
			}
		case "PRIVATE KEY":
			if k, err := x509.ParsePKCS8PrivateKey(block.Bytes); err == nil {
				if rk, ok := k.(*rsa.PrivateKey); ok {
					key = rk
				}
			}
		}
	}
	if cert == nil {
		return nil, nil, fmt.Errorf("no certificate found in %s", path)
	}
	if key == nil {
		return nil, nil, fmt.Errorf("no RSA private key found in %s", path)
	}
	return cert, key, nil
}

// savePEM writes a PEM file with CERTIFICATE + RSA PRIVATE KEY.
func savePEM(cert *x509.Certificate, key *rsa.PrivateKey, path string) error {
	certBlock := &pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw}
	keyBlock := &pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)}
	var out []byte
	out = append(out, pem.EncodeToMemory(certBlock)...)
	out = append(out, pem.EncodeToMemory(keyBlock)...)
	return os.WriteFile(path, out, 0o600)
}

// newRSAKey returns a fresh RSA key.
func newRSAKey(bits int) (*rsa.PrivateKey, error) {
	if bits == 0 {
		bits = 2048
	}
	return rsa.GenerateKey(rand.Reader, bits)
}
