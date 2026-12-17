// Package verity implements fs-verity Merkle tree (4K blocks, SHA-256)
// per AOSP apksig VerityTreeBuilder (used by v4 signature and
// `wta inspect --verity`).
package verity

import (
	"crypto/sha256"
	"encoding/binary"
	"fmt"
)

const (
	// ChunkSize is fs-verity block size (4 KiB).
	ChunkSize = 4096
	// HashSize is SHA-256 digest size (32 bytes).
	HashSize = 32
)

// ComputeVerityTree returns (tree, rootHash) for apk.
//
// The tree is built bottom-up: leaf level = SHA256(salt || chunk) for each
// 4K block (last block padded with zeros to 4K). If chunkCount*HashSize
// exceeds 4K, an internal level = SHA256(salt || chunk) over the
// concatenated hashes of the previous level; repeat until it fits.
// The rootHash is SHA256(salt || first 4K block of the tree).
func ComputeVerityTree(apk []byte) (tree []byte, rootHash []byte, err error) {
	if len(apk) == 0 {
		return nil, nil, fmt.Errorf("verity: empty input")
	}
	offsets := calculateLevelOffset(int64(len(apk)))
	tree = make([]byte, offsets[len(offsets)-1])

	for i := len(offsets) - 2; i >= 0; i-- {
		var src []byte
		if i == len(offsets)-2 {
			src = apk
		} else {
			src = tree[offsets[i+1]:offsets[i+2]]
		}
		digested := digestChunks(src)
		// Pad last chunk to 4K if needed.
		need := offsets[i+1] - offsets[i]
		if len(digested) > need {
			return nil, nil, fmt.Errorf("verity: level %d overflow (%d > %d)", i, len(digested), need)
		}
		copy(tree[offsets[i]:], digested)
	}

	rootHash = saltedDigest(tree[0:ChunkSize])
	return tree, rootHash, nil
}

// ComputeVerityTreeRoot returns only the root hash (for `wta inspect --verity`).
func ComputeVerityTreeRoot(apk []byte) ([]byte, error) {
	_, root, err := ComputeVerityTree(apk)
	return root, err
}

// digestChunks returns SHA256(salt || chunk_i) for each 4K chunk (padded).
func digestChunks(src []byte) []byte {
	n := (len(src) + ChunkSize - 1) / ChunkSize
	out := make([]byte, 0, n*HashSize)
	for i := 0; i < n; i++ {
		start := i * ChunkSize
		end := start + ChunkSize
		if end > len(src) {
			end = len(src)
		}
		chunk := make([]byte, ChunkSize)
		copy(chunk, src[start:end])
		out = append(out, saltedDigest(chunk)...)
	}
	return out
}

func saltedDigest(data []byte) []byte {
	// No salt (apksig uses nil salt for APK verity).
	h := sha256.Sum256(data)
	return h[:]
}

// calculateLevelOffset returns cumulative offsets (level_offset[0]=0,
// level_offset[len-1] = total tree size).
func calculateLevelOffset(dataSize int64) []int {
	levelSize := []int64{}
	for {
		chunkCount := divideRoundup(dataSize, ChunkSize)
		size := int64(ChunkSize) * divideRoundup(chunkCount*HashSize, ChunkSize)
		levelSize = append(levelSize, size)
		if chunkCount*HashSize <= ChunkSize {
			break
		}
		dataSize = chunkCount * HashSize
	}
	// Reverse + cumulative.
	offsets := make([]int, len(levelSize)+1)
	offsets[0] = 0
	for i := 0; i < len(levelSize); i++ {
		offsets[i+1] = offsets[i] + int(levelSize[len(levelSize)-i-1])
	}
	return offsets
}

func divideRoundup(a, b int64) int64 {
	return (a + b - 1) / b
}

// for tests
var _ = binary.LittleEndian
