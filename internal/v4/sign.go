package v4

import (
	"bytes"
	"crypto"
	"crypto/rsa"
	"crypto/sha256"
	"crypto/x509"
	"fmt"
	"os"

	"github.com/x2v0/w2a/go/internal/verity"
)

// SignV4 produces a .idsig file for apkPath, signed with cert/key.
// apkDigest must be the APK content digest (e.g. from apksig.ComputeV2Digest).
//
// The .idsig format is (1:1 AOSP V4SchemeSigner.generateV4Signature):
//
//	V4Signature (version + LP(hashingInfo) + LP(signingInfos))
//	verity tree (raw bytes, after V4Signature)
func SignV4(apkPath, idsigPath string, cert *x509.Certificate, key *rsa.PrivateKey, apkDigest []byte) error {
	if cert == nil || key == nil {
		return fmt.Errorf("v4: cert and key required")
	}
	if len(apkDigest) == 0 {
		return fmt.Errorf("v4: apkDigest required")
	}
	apk, err := os.ReadFile(apkPath)
	if err != nil {
		return fmt.Errorf("v4: read apk: %w", err)
	}

	tree, rootHash, err := verity.ComputeVerityTree(apk)
	if err != nil {
		return fmt.Errorf("v4: verity: %w", err)
	}

	hashingInfo := HashingInfo{
		HashAlgorithm: HashingAlgorithmSHA256,
		Log2BlockSize: Log2BlockSize4096,
		Salt:          nil,
		RawRootHash:   rootHash,
	}

	// SigningInfo without signature first (to compute signed data).
	signingInfoNoSig := SigningInfo{
		ApkDigest:            apkDigest,
		Certificate:          cert.Raw,
		AdditionalData:       nil,
		PublicKey:            cert.RawSubjectPublicKeyInfo,
		SignatureAlgorithmID: 0x0103,
		Signature:            nil,
	}

	signedData := GetSignedData(int64(len(apk)), hashingInfo, signingInfoNoSig)
	h := sha256.Sum256(signedData)
	signature, err := rsa.SignPKCS1v15(nil, key, crypto.SHA256, h[:])
	if err != nil {
		return fmt.Errorf("v4: sign: %w", err)
	}

	signingInfo := signingInfoNoSig
	signingInfo.Signature = signature

	sisBytes, err := SigningInfos{SigningInfo: signingInfo}.ToBytes()
	if err != nil {
		return fmt.Errorf("v4: SigningInfos: %w", err)
	}

	v4sig := V4Signature{
		Version:      CurrentVersion,
		HashingInfo:  hashingInfo.ToBytes(),
		SigningInfos: sisBytes,
	}

	var buf bytes.Buffer
	if _, err := v4sig.WriteTo(&buf); err != nil {
		return fmt.Errorf("v4: write V4Signature: %w", err)
	}
	buf.Write(lp(tree))

	if err := os.WriteFile(idsigPath, buf.Bytes(), 0o644); err != nil {
		return fmt.Errorf("v4: write idsig: %w", err)
	}
	return nil
}
