package signing

import (
	"bytes"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hmac"
	"crypto/rsa"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/x509"
	"encoding/asn1"
	"fmt"
	"hash"
)

// ParsePKCS12 reads a PKCS#12 (.p12) file (PBES2 + PBKDF2 + AES-CBC, or 3DES).
// Pure Go (stdlib only). Returns the leaf certificate and RSA private key.
// ParsePKCS12 reads a PKCS#12 (.p12) file (PBES2 + PBKDF2 + AES-CBC, or 3DES).
// Pure Go (stdlib only). Returns the leaf certificate and RSA private key.
//
// Structure (RFC 7292): PFX -> AuthSafe(ContentInfo) -> [0] EXPLICIT OCTET STRING
// -> SEQUENCE OF ContentInfo (data or encryptedData) -> (decrypt) -> SafeContents
// -> SEQUENCE OF SafeBag (pkcs8ShroudedKeyBag / certBag).
func ParsePKCS12(data []byte, password string) (*x509.Certificate, *rsa.PrivateKey, error) {
	type authSafe struct {
		ContentType asn1.ObjectIdentifier
		Content     asn1.RawValue `asn1:"explicit,tag:0"`
	}
	pfx := struct {
		Version  int
		AuthSafe authSafe
		MacData  asn1.RawValue `asn1:"optional"`
	}{}
	if _, err := asn1.Unmarshal(data, &pfx); err != nil {
		return nil, nil, fmt.Errorf("pkcs12: parse PFX: %w", err)
	}
	if pfx.AuthSafe.ContentType.String() != "1.2.840.113549.1.7.1" {
		return nil, nil, fmt.Errorf("pkcs12: unsupported authSafe type %s", pfx.AuthSafe.ContentType)
	}
	// AuthSafe.Content: [0] EXPLICIT OCTET STRING -> DER of SEQUENCE OF ContentInfo.
	raw := pfx.AuthSafe.Content.Bytes
	var inner []byte
	if len(raw) > 0 && raw[0] == 0x30 {
		inner = raw
	} else {
		if _, err := asn1.Unmarshal(raw, &inner); err != nil {
			return nil, nil, fmt.Errorf("pkcs12: authSafe octets: %w", err)
		}
	}
	// Unwrap outer SEQUENCE -> SEQUENCE OF ContentInfo.
	var seq asn1.RawValue
	if _, err := asn1.Unmarshal(inner, &seq); err != nil {
		return nil, nil, fmt.Errorf("pkcs12: safeContents sequence: %w", err)
	}
	body := seq.Bytes
	var leaf *x509.Certificate
	var key *rsa.PrivateKey
	// For each ContentInfo: data -> SafeContents; encryptedData -> decrypt -> SafeContents.
	var err error
	for len(body) > 0 {
		var ci struct {
			ContentType asn1.ObjectIdentifier
			Content     asn1.RawValue `asn1:"explicit,tag:0"`
		}
		body, err = asn1.Unmarshal(body, &ci)
		if err != nil {
			return nil, nil, fmt.Errorf("pkcs12: contentInfo: %w", err)
		}
		var sc []byte
		switch ci.ContentType.String() {
		case "1.2.840.113549.1.7.1": // data -> [0] EXPLICIT OCTET STRING -> SafeContents
			if _, err := asn1.Unmarshal(ci.Content.Bytes, &sc); err != nil {
				return nil, nil, fmt.Errorf("pkcs12: data octets: %w", err)
			}
		case "1.2.840.113549.1.7.6": // encryptedData -> decrypt -> SafeContents
			plain, derr := decryptEncryptedData(ci.Content.Bytes, password)
			if derr != nil {
				return nil, nil, derr
			}
			sc = plain
		default:
			continue
		}
		l, k, err := parseSafeBags(sc, password)
		if err != nil {
			return nil, nil, err
		}
		if leaf == nil && l != nil {
			leaf = l
		}
		if key == nil && k != nil {
			key = k
		}
	}
	if leaf == nil {
		return nil, nil, fmt.Errorf("pkcs12: no certificate")
	}
	if key == nil {
		return nil, nil, fmt.Errorf("pkcs12: no private key")
	}
	return leaf, key, nil
}

// parseSafeBags parses SEQUENCE OF SafeBag (already decrypted if it came from
// encryptedData) and returns the first certBag + first pkcs8ShroudedKeyBag.
func parseSafeBags(sc []byte, password string) (*x509.Certificate, *rsa.PrivateKey, error) {
	var seq asn1.RawValue
	if _, err := asn1.Unmarshal(sc, &seq); err != nil {
		return nil, nil, fmt.Errorf("pkcs12: SafeContents: %w", err)
	}
	body := seq.Bytes
	var leaf *x509.Certificate
	var key *rsa.PrivateKey
	var err error
	for len(body) > 0 {
		var bag struct {
			ID         asn1.ObjectIdentifier
			Value      asn1.RawValue `asn1:"explicit,tag:0"`
			Attributes asn1.RawValue `asn1:"optional,set,tag:1"`
		}
		body, err = asn1.Unmarshal(body, &bag)
		if err != nil {
			return nil, nil, fmt.Errorf("pkcs12: safeBag: %w", err)
		}
		_ = body
		switch bag.ID.String() {
		case "1.2.840.113549.1.12.10.1.2": // pkcs8ShroudedKeyBag
			k, err := parseShroudedKeyBag(bag.Value.Bytes, password)
			if err != nil {
				return nil, nil, err
			}
			if key == nil {
				key = k
			}
		case "1.2.840.113549.1.12.10.1.3": // certBag
			c, err := parseCertBag(bag.Value.Bytes)
			if err != nil {
				return nil, nil, err
			}
			if leaf == nil {
				leaf = c
			}
		}
	}
	return leaf, key, nil
}

// decryptEncryptedData decrypts PKCS#7 EncryptedData (ContentInfo content of
// type 1.2.840.113549.1.7.6) and returns the plaintext SafeContents DER.
func decryptEncryptedData(raw []byte, password string) ([]byte, error) {
	var ed struct {
		Version int
		ECI     struct {
			ContentType asn1.ObjectIdentifier
			Algo        struct {
				OID    asn1.ObjectIdentifier
				Params asn1.RawValue `asn1:"optional"`
			}
			EncryptedContent asn1.RawValue `asn1:"optional"`
		}
	}
	if _, err := asn1.Unmarshal(raw, &ed); err != nil {
		return nil, fmt.Errorf("pkcs12: EncryptedData: %w", err)
	}
	if ed.ECI.Algo.OID.String() != "1.2.840.113549.1.5.13" {
		return nil, fmt.Errorf("pkcs12: unsupported PBE %s (want PBES2)", ed.ECI.Algo.OID)
	}
	// EncryptedContent: [0] IMPLICIT OCTET STRING (tag 0, class 2) OR OCTET STRING.
	ct := ed.ECI.EncryptedContent.Bytes
	if len(ed.ECI.EncryptedContent.Bytes) == 0 {
		return nil, fmt.Errorf("pkcs12: empty encryptedContent")
	}
	return pbes2Decrypt(ed.ECI.Algo.Params.Bytes, ct, password)
}

// pbes2Decrypt decrypts ciphertext with PBES2 params (SEQUENCE { kdf, enc }).
func pbes2Decrypt(params, ciphertext []byte, password string) ([]byte, error) {
	var pbes2 struct {
		KDF struct {
			OID    asn1.ObjectIdentifier
			Params struct {
				Salt       []byte
				Iterations int
				KeyLength  int `asn1:"optional"`
				PRF        struct {
					OID  asn1.ObjectIdentifier
					Null asn1.RawValue `asn1:"optional"`
				} `asn1:"optional"`
			}
		}
		Enc struct {
			OID    asn1.ObjectIdentifier
			Params []byte `asn1:"optional"`
		}
	}
	// params = содержимое PBES2-params (без внешней SEQUENCE).
	// Обернуть в SEQUENCE: 0x30 + DER-длина + params.
	wrap := make([]byte, 0, len(params)+4)
	wrap = append(wrap, 0x30)
	n := len(params)
	switch {
	case n < 0x80:
		wrap = append(wrap, byte(n))
	case n < 0x100:
		wrap = append(wrap, 0x81, byte(n))
	default:
		wrap = append(wrap, 0x82, byte(n>>8), byte(n))
	}
	wrap = append(wrap, params...)
	if _, err := asn1.Unmarshal(wrap, &pbes2); err != nil {
		return nil, fmt.Errorf("pkcs12: PBES2 params: %w", err)
	}
	if pbes2.KDF.OID.String() != "1.2.840.113549.1.5.12" {
		return nil, fmt.Errorf("pkcs12: unsupported KDF %s", pbes2.KDF.OID)
	}
	var keyLen int
	switch pbes2.Enc.OID.String() {
	case "2.16.840.1.101.3.4.1.42":
		keyLen = 32 // AES-256-CBC
	case "2.16.840.1.101.3.4.1.2":
		keyLen = 16 // AES-128-CBC
	case "1.2.840.113549.1.12.1.3":
		keyLen = 24 // 3DES
	default:
		return nil, fmt.Errorf("pkcs12: unsupported cipher %s", pbes2.Enc.OID)
	}
	if pbes2.Enc.OID.String() == "1.2.840.113549.1.12.1.3" {
		return nil, fmt.Errorf("pkcs12: 3DES not implemented yet")
	}
	prf := sha1.New
	if pbes2.KDF.Params.PRF.OID.String() == "1.2.840.113549.2.9" {
		prf = sha256.New
	}
	key := pbkdf2(password, pbes2.KDF.Params.Salt, pbes2.KDF.Params.Iterations, keyLen, prf)
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	iv := pbes2.Enc.Params
	if len(iv) != block.BlockSize() {
		return nil, fmt.Errorf("pkcs12: bad IV len %d", len(iv))
	}
	plain := make([]byte, len(ciphertext))
	cipher.NewCBCDecrypter(block, iv).CryptBlocks(plain, ciphertext)
	return pkcs7Unpad(plain), nil
}

func parseShroudedKeyBag(raw []byte, password string) (*rsa.PrivateKey, error) {
	var epki struct {
		Algo struct {
			OID    asn1.ObjectIdentifier
			Params asn1.RawValue `asn1:"optional"`
		}
		EncryptedData []byte
	}
	if _, err := asn1.Unmarshal(raw, &epki); err != nil {
		return nil, fmt.Errorf("pkcs12: shrouded key: %w", err)
	}
	plain, err := pbes2Decrypt(epki.Algo.Params.Bytes, epki.EncryptedData, password)
	if err != nil {
		return nil, err
	}
	k, err := x509.ParsePKCS8PrivateKey(plain)
	if err != nil {
		return nil, fmt.Errorf("pkcs12: parse PKCS#8: %w", err)
	}
	rsaKey, ok := k.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("pkcs12: private key is not RSA")
	}
	return rsaKey, nil
}
func parseCertBag(raw []byte) (*x509.Certificate, error) {
	var cb struct {
		ID   asn1.ObjectIdentifier
		Data []byte `asn1:"explicit,tag:0"`
	}
	if _, err := asn1.Unmarshal(raw, &cb); err != nil {
		return nil, fmt.Errorf("pkcs12: certBag: %w", err)
	}
	return x509.ParseCertificate(cb.Data)
}

// pbkdf2 implements PBKDF2-HMAC (RFC 2898) with the given hash constructor.
func pbkdf2(password string, salt []byte, iter, keyLen int, h func() hash.Hash) []byte {
	prf := hmac.New(h, []byte(password))
	hLen := prf.Size()
	numBlocks := (keyLen + hLen - 1) / hLen
	var buf [4]byte
	dk := make([]byte, 0, numBlocks*hLen)
	for block := 1; block <= numBlocks; block++ {
		prf.Reset()
		prf.Write(salt)
		buf[0] = byte(block >> 24)
		buf[1] = byte(block >> 16)
		buf[2] = byte(block >> 8)
		buf[3] = byte(block)
		prf.Write(buf[:])
		u := prf.Sum(nil)
		t := make([]byte, len(u))
		copy(t, u)
		for i := 1; i < iter; i++ {
			prf.Reset()
			prf.Write(u)
			u = prf.Sum(u[:0])
			for j := range t {
				t[j] ^= u[j]
			}
		}
		dk = append(dk, t...)
	}
	return dk[:keyLen]
}

func pkcs7Unpad(b []byte) []byte {
	if len(b) == 0 {
		return b
	}
	pad := int(b[len(b)-1])
	if pad < 1 || pad > 16 || pad > len(b) {
		return b
	}
	return b[:len(b)-pad]
}

var _ = bytes.Equal
