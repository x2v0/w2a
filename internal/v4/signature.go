// Package v4 implements APK Signature Scheme v4 (1:1 AOSP V4Signature.java).
//
// V4 signature is stored in a separate .idsig file next to the APK.
// It contains HashingInfo (verity root hash) + SigningInfos (signer),
// and optionally the verity tree (for session commit).
package v4

import (
	"encoding/binary"
	"fmt"
	"io"
)

const (
	CurrentVersion          = 2
	HashingAlgorithmSHA256  = 1
	Log2BlockSize4096  byte = 12
	MaxSigningInfosSize     = 7168
)

// HashingInfo mirrors V4Signature.HashingInfo.
type HashingInfo struct {
	HashAlgorithm int32
	Log2BlockSize byte
	Salt          []byte
	RawRootHash   []byte
}

func (h HashingInfo) ToBytes() []byte {
	buf := make([]byte, 4+1+bytesSize(h.Salt)+bytesSize(h.RawRootHash))
	binary.LittleEndian.PutUint32(buf[0:4], uint32(h.HashAlgorithm))
	buf[4] = h.Log2BlockSize
	off := 5
	off += writeBytes(buf[off:], h.Salt)
	off += writeBytes(buf[off:], h.RawRootHash)
	return buf[:off]
}

func HashingInfoFromBytes(b []byte) (HashingInfo, error) {
	if len(b) < 5 {
		return HashingInfo{}, fmt.Errorf("v4: HashingInfo too short")
	}
	h := HashingInfo{
		HashAlgorithm: int32(binary.LittleEndian.Uint32(b[0:4])),
		Log2BlockSize: b[4],
	}
	off := 5
	var err error
	h.Salt, off, err = readBytes(b, off)
	if err != nil {
		return HashingInfo{}, err
	}
	h.RawRootHash, _, err = readBytes(b, off)
	if err != nil {
		return HashingInfo{}, err
	}
	return h, nil
}

// SigningInfo mirrors V4Signature.SigningInfo.
type SigningInfo struct {
	ApkDigest            []byte
	Certificate          []byte
	AdditionalData       []byte
	PublicKey            []byte
	SignatureAlgorithmID int32
	Signature            []byte
}

func (s SigningInfo) ToBytes() []byte {
	size := bytesSize(s.ApkDigest) + bytesSize(s.Certificate) + bytesSize(s.AdditionalData) +
		bytesSize(s.PublicKey) + 4 + bytesSize(s.Signature)
	buf := make([]byte, size)
	off := 0
	off += writeBytes(buf[off:], s.ApkDigest)
	off += writeBytes(buf[off:], s.Certificate)
	off += writeBytes(buf[off:], s.AdditionalData)
	off += writeBytes(buf[off:], s.PublicKey)
	binary.LittleEndian.PutUint32(buf[off:off+4], uint32(s.SignatureAlgorithmID))
	off += 4
	off += writeBytes(buf[off:], s.Signature)
	return buf[:off]
}

// SigningInfoFromBytes parses raw SigningInfo; returns (value, newOffset, err).
func SigningInfoFromBytes(b []byte) (SigningInfo, int, error) {
	var s SigningInfo
	off := 0
	var err error
	s.ApkDigest, off, err = readBytes(b, off)
	if err != nil {
		return s, 0, err
	}
	s.Certificate, off, err = readBytes(b, off)
	if err != nil {
		return s, 0, err
	}
	s.AdditionalData, off, err = readBytes(b, off)
	if err != nil {
		return s, 0, err
	}
	s.PublicKey, off, err = readBytes(b, off)
	if err != nil {
		return s, 0, err
	}
	if off+4 > len(b) {
		return s, 0, fmt.Errorf("v4: SigningInfo truncated (sigAlgID)")
	}
	s.SignatureAlgorithmID = int32(binary.LittleEndian.Uint32(b[off : off+4]))
	off += 4
	s.Signature, off, err = readBytes(b, off)
	if err != nil {
		return s, 0, err
	}
	return s, off, nil
}

// SigningInfoBlock mirrors V4Signature.SigningInfoBlock (v3.1 rotation).
type SigningInfoBlock struct {
	BlockID     int32
	SigningInfo []byte
}

func (b SigningInfoBlock) ToBytes() []byte {
	buf := make([]byte, 4+bytesSize(b.SigningInfo))
	binary.LittleEndian.PutUint32(buf[0:4], uint32(b.BlockID))
	writeBytes(buf[4:], b.SigningInfo)
	return buf
}

// SigningInfoBlockFromBytes parses SigningInfoBlock; returns (value, newOffset, err).
func SigningInfoBlockFromBytes(b []byte) (SigningInfoBlock, int, error) {
	var blk SigningInfoBlock
	if len(b) < 4 {
		return blk, 0, fmt.Errorf("v4: SigningInfoBlock too short")
	}
	blk.BlockID = int32(binary.LittleEndian.Uint32(b[0:4]))
	si, newOff, err := readBytes(b, 4)
	if err != nil {
		return blk, 0, err
	}
	blk.SigningInfo = si
	return blk, newOff, nil
}

// SigningInfos mirrors V4Signature.SigningInfos.
type SigningInfos struct {
	SigningInfo       SigningInfo
	SigningInfoBlocks []SigningInfoBlock
}

func (s SigningInfos) ToBytes() ([]byte, error) {
	parts := make([][]byte, 0, 1+len(s.SigningInfoBlocks))
	parts = append(parts, s.SigningInfo.ToBytes())
	for _, blk := range s.SigningInfoBlocks {
		parts = append(parts, blk.ToBytes())
	}
	total := 0
	for _, p := range parts {
		total += len(p)
	}
	if total > MaxSigningInfosSize {
		return nil, fmt.Errorf("v4: combined SigningInfos length %d exceeds limit %d", total, MaxSigningInfosSize)
	}
	out := make([]byte, 0, total)
	for _, p := range parts {
		out = append(out, p...)
	}
	return out, nil
}

// SigningInfosFromBytes parses SigningInfos: raw SigningInfo, then 0+ SigningInfoBlocks.
func SigningInfosFromBytes(b []byte) (SigningInfos, error) {
	var s SigningInfos
	si, off, err := SigningInfoFromBytes(b)
	if err != nil {
		return s, err
	}
	s.SigningInfo = si
	for off < len(b) {
		blk, n, err := SigningInfoBlockFromBytes(b[off:])
		if err != nil {
			return s, err
		}
		s.SigningInfoBlocks = append(s.SigningInfoBlocks, blk)
		off += n
	}
	return s, nil
}

// V4Signature mirrors V4Signature.java.
type V4Signature struct {
	Version      int32
	HashingInfo  []byte
	SigningInfos []byte
}

func (v V4Signature) WriteTo(w io.Writer) (int64, error) {
	var n int64
	w1, err := w.Write(int32LE(v.Version))
	n += int64(w1)
	if err != nil {
		return n, err
	}
	w2, err := w.Write(lp(v.HashingInfo))
	n += int64(w2)
	if err != nil {
		return n, err
	}
	w3, err := w.Write(lp(v.SigningInfos))
	n += int64(w3)
	return n, err
}

func ReadFrom(r io.Reader) (V4Signature, error) {
	var v V4Signature
	ver, err := readIntLE(r)
	if err != nil {
		return v, err
	}
	if ver != CurrentVersion {
		return v, fmt.Errorf("v4: unsupported version %d (want %d)", ver, CurrentVersion)
	}
	v.Version = ver
	hi, err := readLPBytes(r)
	if err != nil {
		return v, err
	}
	v.HashingInfo = hi
	si, err := readLPBytes(r)
	if err != nil {
		return v, err
	}
	v.SigningInfos = si
	return v, nil
}

// GetSignedData builds the data signed by v4 (1:1 AOSP V4Signature.getSignedData).
func GetSignedData(fileSize int64, h HashingInfo, s SigningInfo) []byte {
	size := 4 + 8 + 4 + 1 + bytesSize(h.Salt) + bytesSize(h.RawRootHash) +
		bytesSize(s.ApkDigest) + bytesSize(s.Certificate) + bytesSize(s.AdditionalData)
	buf := make([]byte, size)
	off := 0
	binary.LittleEndian.PutUint32(buf[off:off+4], uint32(size))
	off += 4
	binary.LittleEndian.PutUint64(buf[off:off+8], uint64(fileSize))
	off += 8
	binary.LittleEndian.PutUint32(buf[off:off+4], uint32(h.HashAlgorithm))
	off += 4
	buf[off] = h.Log2BlockSize
	off++
	off += writeBytes(buf[off:], h.Salt)
	off += writeBytes(buf[off:], h.RawRootHash)
	off += writeBytes(buf[off:], s.ApkDigest)
	off += writeBytes(buf[off:], s.Certificate)
	off += writeBytes(buf[off:], s.AdditionalData)
	return buf[:off]
}

// ─── helpers ───

func bytesSize(b []byte) int { return 4 + len(b) }

func writeBytes(dst []byte, b []byte) int {
	binary.LittleEndian.PutUint32(dst[0:4], uint32(len(b)))
	copy(dst[4:], b)
	return 4 + len(b)
}

func readBytes(src []byte, off int) ([]byte, int, error) {
	if off+4 > len(src) {
		return nil, off, fmt.Errorf("v4: truncated (length field)")
	}
	n := int(binary.LittleEndian.Uint32(src[off : off+4]))
	off += 4
	if off+n > len(src) {
		return nil, off, fmt.Errorf("v4: truncated (data field)")
	}
	out := make([]byte, n)
	copy(out, src[off:off+n])
	return out, off + n, nil
}

func lp(b []byte) []byte {
	out := make([]byte, 4+len(b))
	binary.LittleEndian.PutUint32(out[0:4], uint32(len(b)))
	copy(out[4:], b)
	return out
}

func int32LE(v int32) []byte {
	b := make([]byte, 4)
	binary.LittleEndian.PutUint32(b, uint32(v))
	return b
}

func readIntLE(r io.Reader) (int32, error) {
	var b [4]byte
	if _, err := io.ReadFull(r, b[:]); err != nil {
		return 0, err
	}
	return int32(binary.LittleEndian.Uint32(b[:])), nil
}

func readLPBytes(r io.Reader) ([]byte, error) {
	n, err := readIntLE(r)
	if err != nil {
		return nil, err
	}
	if n < 0 || int(n) > 1<<20 {
		return nil, fmt.Errorf("v4: invalid length %d", n)
	}
	b := make([]byte, n)
	if _, err := io.ReadFull(r, b); err != nil {
		return nil, err
	}
	return b, nil
}
