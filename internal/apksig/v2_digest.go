package apksig

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

const v2ChunkSize = 1024 * 1024

// computeChunkedDigests hashes region [start,end) in 1 MB chunks.
// Chunk hash: SHA256(0xA5 || uint32LE(len) || chunk).
func computeChunkedDigests(apk []byte, start, end int) []byte {
	region := apk[start:end]
	var leaves [][]byte
	pos := 0
	for pos < len(region) {
		cl := v2ChunkSize
		if len(region)-pos < cl {
			cl = len(region) - pos
		}
		ch := sha256.New()
		ch.Write([]byte{0xa5})
		var lb [4]byte
		binary.LittleEndian.PutUint32(lb[:], uint32(cl))
		ch.Write(lb[:])
		ch.Write(region[pos : pos+cl])
		leaves = append(leaves, ch.Sum(nil))
		pos += cl
	}
	// Root: SHA256(0x5a || uint32LE(chunk_count) || leaf1 || leaf2 || ...)
	h := sha256.New()
	h.Write([]byte{0x5a})
	var cnt [4]byte
	binary.LittleEndian.PutUint32(cnt[:], uint32(len(leaves)))
	h.Write(cnt[:])
	for _, l := range leaves {
		h.Write(l)
	}
	return h.Sum(nil)
}

// computeV2Digest computes the APK Signature Scheme v2 content digest.
// Per spec, the APK is divided into three regions:
//   - contents      : [0, cdOff)
//   - central dir   : [cdOff, eocdOff)
//   - EOCD          : [eocdOff, len)
// Each region is chunked separately (chunk header does NOT continue
// across regions), and the three region digests are concatenated and
// hashed again with SHA-256.
func computeV2Digest(apk []byte) ([]byte, error) {
	// AOSP V2SchemeSigner.computeOneMbChunkContentDigests (1:1):
	//   chunks = all 1MB chunks across 3 regions (contents, CD, EOCD)
	//   leaf_i = SHA256(0xa5 || LE32(len_i) || chunk_i)
	//   root   = SHA256(0x5a || LE32(total_chunks) || leaf_1 || ... || leaf_N)
	// EOCD.cdOffset must be beforeApkSigningBlock.size() (start of CD).
	eocdOff, eocd, err := findEOCD(apk)
	if err != nil {
		return nil, err
	}
	cdOff := int(binary.LittleEndian.Uint32(eocd[16:]))
	if cdOff < 0 || cdOff > eocdOff {
		return nil, fmt.Errorf("v2: bad CD offset %d", cdOff)
	}
	// EOCD with cdOffset = cdOff (start of signing block in final APK).
	eocdFuture := make([]byte, len(eocd))
	copy(eocdFuture, eocd)
	binary.LittleEndian.PutUint32(eocdFuture[16:], uint32(cdOff))

	regions := [][]byte{apk[:cdOff], apk[cdOff:eocdOff], eocdFuture}
	const chunkSize = 1024 * 1024

	// total_chunks = sum of chunks across all regions
	totalChunks := 0
	for _, r := range regions {
		n := len(r) / chunkSize
		if len(r)%chunkSize != 0 {
			n++
		}
		totalChunks += n
	}

	// concat = 0x5a || LE32(total) || leaf_i for all chunks in all regions
	concat := make([]byte, 5+totalChunks*32)
	concat[0] = 0x5a
	binary.LittleEndian.PutUint32(concat[1:5], uint32(totalChunks))

	idx := 0
	for _, r := range regions {
		pos := 0
		for pos < len(r) {
			cl := chunkSize
			if len(r)-pos < cl {
				cl = len(r) - pos
			}
			leaf := sha256.New()
			leaf.Write([]byte{0xa5})
			var lb [4]byte
			binary.LittleEndian.PutUint32(lb[:], uint32(cl))
			leaf.Write(lb[:])
			leaf.Write(r[pos : pos+cl])
			copy(concat[5+idx*32:], leaf.Sum(nil))
			idx++
			pos += cl
		}
	}
	root := sha256.Sum256(concat)
	return root[:], nil
}

// ComputeV2Digest is the exported wrapper (used by wta-signapk -v4).
func ComputeV2Digest(apk []byte) ([]byte, error) {
	return computeV2Digest(apk)
}
