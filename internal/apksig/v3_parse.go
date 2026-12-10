package apksig

// ExtractV3ApkDigest returns the "best" content digest stored in the APK
// Signature Scheme v3 block of apk. 1:1 port of AOSP
// V4SchemeSigner.getBestV3Digest / pickBestDigest
// (platform/tools/apksig, V4SchemeSigner.java).
//
// AOSP picks the digest with the highest sorting order:
//   CHUNKED_SHA256          = 0   (sigAlg 0x0103, 0x0104)
//   VERITY_CHUNKED_SHA256   = 1
//   CHUNKED_SHA512          = 2   (sigAlg 0x0101, 0x0102)
// Our v3 signer emits only 0x0103, but the selector is kept for 1:1
// parity (literal values, to avoid clashing with v2_sign.go).

import (
	"encoding/binary"
	"fmt"
)

const v3BlockID = 0xf05368c0

// findApkSigningBlock locates the APK Signing Block and returns the
// byte range of its pairs (between the two size prefixes).
//
// Layout (from the end):
//   [.. pairs ..]
//   uint64LE(size)       // size of pairs + 8 + 16
//   "APK Sig Block 42"   // 16 bytes magic
//   [central directory .. EOCD]
func findApkSigningBlock(apk []byte) (start, end int, err error) {
	magic := []byte{
		0x41, 0x50, 0x4B, 0x20, 0x53, 0x69, 0x67, 0x20,
		0x42, 0x6C, 0x6F, 0x63, 0x6B, 0x20, 0x34, 0x32,
	}
	if len(apk) < 32 {
		return 0, 0, fmt.Errorf("apksig: apk too small")
	}
	magicStart := -1
	for i := len(apk) - 16; i >= 0; i-- {
		if bytesEqual(apk[i:i+16], magic) {
			magicStart = i
			break
		}
	}
	if magicStart < 0 {
		return 0, 0, fmt.Errorf("apksig: APK Signing Block magic not found")
	}
	if magicStart < 8 {
		return 0, 0, fmt.Errorf("apksig: magic too close to start")
	}
	sizeOfBlock := binary.LittleEndian.Uint64(apk[magicStart-8 : magicStart])
	if sizeOfBlock < 24 {
		return 0, 0, fmt.Errorf("apksig: sizeOfBlock too small (%d)", sizeOfBlock)
	}
	pairsLen := int(sizeOfBlock) - 8 - 16
	start = magicStart - 8 - pairsLen - 8
	if start < 0 {
		return 0, 0, fmt.Errorf("apksig: bad signing block start (%d)", start)
	}
	leadSize := binary.LittleEndian.Uint64(apk[start : start+8])
	if leadSize != sizeOfBlock {
		return 0, 0, fmt.Errorf("apksig: leading/trailing size mismatch (%d vs %d)", leadSize, sizeOfBlock)
	}
	return start + 8, magicStart - 8, nil
}

func bytesEqual(a, b []byte) bool {
	if len(a) != len(b) {
		return false
	}
	for i := range a {
		if a[i] != b[i] {
			return false
		}
	}
	return true
}

// extractV3DigestValue returns the raw v3 block Value (LP(LP(signer))).
func extractV3DigestValue(pairs []byte) ([]byte, error) {
	pos := 0
	for pos+8 <= len(pairs) {
		pairSize := binary.LittleEndian.Uint64(pairs[pos : pos+8])
		pos += 8
		if pos+int(pairSize) > len(pairs) {
			return nil, fmt.Errorf("apksig: pair size overflows")
		}
		if pairSize < 4 {
			return nil, fmt.Errorf("apksig: pair too small")
		}
		id := binary.LittleEndian.Uint32(pairs[pos : pos+4])
		value := pairs[pos+4 : pos+int(pairSize)]
		pos += int(pairSize)
		if id == v3BlockID {
			return value, nil
		}
	}
	return nil, fmt.Errorf("apksig: v3 block (0x%08x) not found", v3BlockID)
}

// lpParse reads a uint32LE length-prefixed slice at pos, returns (data, newPos).
func lpParse(b []byte, pos int) ([]byte, int, error) {
	if pos+4 > len(b) {
		return nil, pos, fmt.Errorf("apksig: LP length truncated")
	}
	n := int(binary.LittleEndian.Uint32(b[pos : pos+4]))
	pos += 4
	if pos+n > len(b) {
		return nil, pos, fmt.Errorf("apksig: LP body truncated (need %d, have %d)", n, len(b)-pos)
	}
	return b[pos : pos+n], pos + n, nil
}

// ExtractV3ApkDigest returns the strongest content digest from the v3 block.
func ExtractV3ApkDigest(apk []byte) ([]byte, error) {
	pairsStart, pairsEnd, err := findApkSigningBlock(apk)
	if err != nil {
		return nil, err
	}
	value, err := extractV3DigestValue(apk[pairsStart:pairsEnd])
	if err != nil {
		return nil, err
	}
	// value = LP(LP(signer)).
	// signersList = LP(signer).
	signersList, _, err := lpParse(value, 0)
	if err != nil {
		return nil, fmt.Errorf("apksig: v3 signers LP: %w", err)
	}
	if len(signersList) == 0 {
		return nil, fmt.Errorf("apksig: v3 signers list empty")
	}
	// signer = LP(sd) || LE32(min) || LE32(max) || LP(sigs) || LP(pk).
	signer, _, err := lpParse(signersList, 0)
	if err != nil {
		return nil, fmt.Errorf("apksig: v3 signer LP: %w", err)
	}
	// sd = LP(LP(record)) || LP(LP(cert)) || LE32(min) || LE32(max) || LP(attrs).
	// (buildV3SignedData emits LP(LP(record)) — that is the layout our own
	// TestV3Sign accepts and apksigner verifies.)
	sd, _, err := lpParse(signer, 0)
	if err != nil {
		return nil, fmt.Errorf("apksig: v3 sd LP: %w", err)
	}
	// digestsContent = LP(record) (44 bytes for SHA-256: 4 len + 40 record).
	digestsContent, _, err := lpParse(sd, 0)
	if err != nil {
		return nil, fmt.Errorf("apksig: v3 digests LP: %w", err)
	}
	type rec struct {
		sigAlg uint32
		digest []byte
	}
	var recs []rec
	pos := 0
	for pos < len(digestsContent) {
		record, next, err := lpParse(digestsContent, pos)
		if err != nil {
			return nil, fmt.Errorf("apksig: v3 digest record LP: %w", err)
		}
		if len(record) < 4 {
			return nil, fmt.Errorf("apksig: v3 digest record too small")
		}
		sigAlg := binary.LittleEndian.Uint32(record[0:4])
		digest, _, err := lpParse(record, 4)
		if err != nil {
			return nil, fmt.Errorf("apksig: v3 digest LP: %w", err)
		}
		recs = append(recs, rec{sigAlg: sigAlg, digest: digest})
		pos = next
	}
	if len(recs) == 0 {
		return nil, fmt.Errorf("apksig: no digests in v3 block")
	}
	bestOrder := -1
	var best []byte
	for _, r := range recs {
		order := digestAlgorithmSortingOrder(r.sigAlg)
		if order < 0 {
			continue
		}
		if order > bestOrder {
			bestOrder = order
			best = r.digest
		}
	}
	if best == nil {
		return nil, fmt.Errorf("apksig: no supported digest in v3 block")
	}
	return best, nil
}

// digestAlgorithmSortingOrder is 1:1 with AOSP pickBestDigest.
// Literal sigAlg values are used to avoid redeclaring constants that
// live in v2_sign.go (0x0103).
func digestAlgorithmSortingOrder(sigAlg uint32) int {
	switch sigAlg {
	case 0x0103, 0x0104:
		return 0 // CHUNKED_SHA256
	case 0x0101, 0x0102:
		return 2 // CHUNKED_SHA512
	}
	return -1
}
