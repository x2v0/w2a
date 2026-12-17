package apksig

import (
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"encoding/binary"
	"fmt"
)

// buildV3SignedData builds the v3 "signed data":
//
//	LP(digests) || LP(certs) || LE32(minSdk) || LE32(maxSdk) || LP(attrs)
//
// (v3 has minSdk/maxSdk between certs and attrs; v2 has a 4th LP(empty).)
func buildV3SignedData(apkDigest []byte, certDER []byte, minSdk, maxSdk int, attrs []byte) []byte {
	// digest record: uint32LE(sigAlg) || LP(digest).
	digestRecord := make([]byte, 4+4+len(apkDigest))
	digestRecord[0] = 0x03
	digestRecord[1] = 0x01
	digestRecord[2] = 0x00
	digestRecord[3] = 0x00
	binary.LittleEndian.PutUint32(digestRecord[4:8], uint32(len(apkDigest)))
	copy(digestRecord[8:], apkDigest)

	// digests: LP(LP(digestRecord)).
	digestsContent := lengthPrefixed(lengthPrefixed(digestRecord))

	// certificates: LP(LP(certDER)).
	certsContent := lengthPrefixed(lengthPrefixed(certDER))

	// additional attributes: LP(attrs) (or LP(empty) if no rotation).
	attrsContent := lengthPrefixed(attrs)

	// signed data layout (v3):
	//   LP(digests) || LP(certs) || LE32(minSdk) || LE32(maxSdk) || LP(attrs)
	var sd []byte
	sd = append(sd, digestsContent...)
	sd = append(sd, certsContent...)
	var minBuf, maxBuf [4]byte
	binary.LittleEndian.PutUint32(minBuf[:], uint32(minSdk))
	binary.LittleEndian.PutUint32(maxBuf[:], uint32(maxSdk))
	sd = append(sd, minBuf[:]...)
	sd = append(sd, maxBuf[:]...)
	sd = append(sd, attrsContent...)
	return sd
}

// buildV3Signer assembles a v3 signer:
//
//	LP(signed_data) || LE32(minSdk) || LE32(maxSdk) || LP(signatures) || LP(public_key)
func buildV3Signer(apkDigest []byte, cert *x509.Certificate, key *rsa.PrivateKey, minSdk, maxSdk int, attrs []byte) ([]byte, error) {
	sd := buildV3SignedData(apkDigest, cert.Raw, minSdk, maxSdk, attrs)

	// sign over raw sd (no 0x5a prefix — same as v2)
	h := sha256.New()
	h.Write(sd)
	signature, err := rsa.SignPKCS1v15(nil, key, crypto.SHA256, h.Sum(nil))
	if err != nil {
		return nil, fmt.Errorf("v3: sign: %w", err)
	}

	// signature record: uint32LE(sigAlg) || LP(signature).
	sigRecord := make([]byte, 4+4+len(signature))
	sigRecord[0] = 0x03
	sigRecord[1] = 0x01
	sigRecord[2] = 0x00
	sigRecord[3] = 0x00
	binary.LittleEndian.PutUint32(sigRecord[4:8], uint32(len(signature)))
	copy(sigRecord[8:], signature)

	signaturesContent := lengthPrefixed(sigRecord)
	publicKey := cert.RawSubjectPublicKeyInfo

	var signer []byte
	signer = append(signer, lengthPrefixed(sd)...)
	var minBuf, maxBuf [4]byte
	binary.LittleEndian.PutUint32(minBuf[:], uint32(minSdk))
	binary.LittleEndian.PutUint32(maxBuf[:], uint32(maxSdk))
	signer = append(signer, minBuf[:]...)
	signer = append(signer, maxBuf[:]...)
	signer = append(signer, lengthPrefixed(signaturesContent)...)
	signer = append(signer, lengthPrefixed(publicKey)...)
	return signer, nil
}

// buildV3SignedDataForSigning returns the v3 pair value: LP(LP(signer)).
func buildV3SignedDataForSigning(apkDigest []byte, cert *x509.Certificate, key *rsa.PrivateKey, minSdk, maxSdk int, attrs []byte) ([]byte, error) {
	signer, err := buildV3Signer(apkDigest, cert, key, minSdk, maxSdk, attrs)
	if err != nil {
		return nil, err
	}
	return lengthPrefixed(lengthPrefixed(signer)), nil
}
