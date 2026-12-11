package apksig

import (
	"archive/zip"
	"bytes"
	"crypto/rsa"
	"crypto/x509"
	"fmt"
	"io"
	"os"
)

// Options controls APK signing.
type Options struct {
	Cert *x509.Certificate
	Key  *rsa.PrivateKey
	V1   bool
	V2   bool
	V3   bool
	V31  bool
	Lineage *Lineage
}

// SignFile produces a signed APK.
//
// V1 (JAR signing), V2 (APK Signature Scheme v2), and V3 (APK Signature
// Scheme v3) are fully implemented in pure Go (no apksigner). Verified by
// apksigner verify (Hipp tests in v2_test.go / v3_test.go).
func SignFile(src, dst string, opts Options) error {
	if opts.Cert == nil || opts.Key == nil {
		return fmt.Errorf("apksig: cert and key required")
	}
	if !opts.V1 && !opts.V2 && !opts.V3 && !opts.V31 {
		opts.V1 = true
	}
	zr, err := zip.OpenReader(src)
	if err != nil {
		return fmt.Errorf("apksig: open: %w", err)
	}
	defer zr.Close()

	type rawEntry struct {
		Name string
		Data []byte
	}
	var entries []rawEntry
	mf := &ManifestFile{}

	for _, f := range zr.File {
		if isSigFile(f.Name) {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			return err
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return err
		}
		entries = append(entries, rawEntry{Name: f.Name, Data: data})
		if opts.V1 {
			mf.AddEntry(f.Name, data)
		}
	}

	out := new(bytes.Buffer)
	zw := zip.NewWriter(out)
	for _, e := range entries {
		hdr := &zip.FileHeader{Name: e.Name, Method: zip.Deflate}
		w, err := zw.CreateHeader(hdr)
		if err != nil {
			return err
		}
		if _, err := w.Write(e.Data); err != nil {
			return err
		}
	}

	if opts.V1 {
		mfBytes := mf.Encode()
		hdr := &zip.FileHeader{Name: MFName, Method: zip.Store}
		w, _ := zw.CreateHeader(hdr)
		w.Write(mfBytes)

		sfBytes := BuildSF(mf)
		hdr = &zip.FileHeader{Name: SFName, Method: zip.Store}
		w, _ = zw.CreateHeader(hdr)
		w.Write(sfBytes)

		sig, err := SignPKCS7(sfBytes, opts.Cert, opts.Key)
		if err != nil {
			return err
		}
		hdr = &zip.FileHeader{Name: RSAName, Method: zip.Store}
		w, _ = zw.CreateHeader(hdr)
		w.Write(sig)
	}

	if err := zw.Close(); err != nil {
		return err
	}

	// v1 APK bytes are ready. If V2 was requested, sign with APK
	// Signature Scheme v2 (pure Go, no apksigner) and inject block.
	base := out.Bytes()
	if opts.V2 {
		digest, err := computeV2Digest(base)
		if err != nil {
			return fmt.Errorf("apksig: v2 digest: %w", err)
		}
		signedData, err := buildV2SignedData(digest, opts.Cert, opts.Key)
		if err != nil {
			return fmt.Errorf("apksig: v2 sign: %w", err)
		}
		final, err := injectV2Block(base, signedData)
		if err != nil {
			return fmt.Errorf("apksig: v2 inject: %w", err)
		}
		base = final
	}
	if opts.V3 || opts.V31 {
		// v3 is independent of v2 (different block ID 0xf05368c0).
		// AOSP V3SchemeSigner sets minSdk=28 (P), maxSdk=0x7fffffff.
		digest, err := computeV2Digest(base)
		if err != nil {
			return fmt.Errorf("apksig: v3 digest: %w", err)
		}
		var attrs []byte
		if opts.V31 && opts.Lineage != nil {
			attrs = opts.Lineage.ToAttr()
		}
		signedData, err := buildV3SignedDataForSigning(digest, opts.Cert, opts.Key, minSdkV3, maxSdkV3, attrs)
		if err != nil {
			return fmt.Errorf("apksig: v3 sign: %w", err)
		}
		final, err := injectV3Block(base, signedData)
		if err != nil {
			return fmt.Errorf("apksig: v3 inject: %w", err)
		}
		base = final
	}
	return os.WriteFile(dst, base, 0o644)
}

func isSigFile(name string) bool {
	switch name {
	case "META-INF/MANIFEST.MF", "META-INF/CERT.SF", "META-INF/CERT.RSA":
		return true
	}
	if len(name) > 9 && name[:9] == "META-INF/" {
		rest := name[9:]
		for _, ext := range []string{".SF", ".RSA", ".DSA", ".EC"} {
			if len(rest) > len(ext) && rest[len(rest)-len(ext):] == ext {
				return true
			}
		}
	}
	return false
}
