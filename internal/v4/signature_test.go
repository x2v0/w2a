package v4

import (
	"bytes"
	"encoding/binary"
	"reflect"
	"testing"
)

func TestHashingInfo_Roundtrip(t *testing.T) {
	h := HashingInfo{
		HashAlgorithm: 1,
		Log2BlockSize: 12,
		Salt:          []byte{},
		RawRootHash:   bytes.Repeat([]byte{0xab}, 32),
	}
	b := h.ToBytes()
	got, err := HashingInfoFromBytes(b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(h, got) {
		t.Fatalf("roundtrip mismatch: got %+v, want %+v", got, h)
	}
}

func TestSigningInfo_Roundtrip(t *testing.T) {
	s := SigningInfo{
		ApkDigest:            bytes.Repeat([]byte{0x01}, 32),
		Certificate:          bytes.Repeat([]byte{0x02}, 100),
		AdditionalData:       []byte{},
		PublicKey:            bytes.Repeat([]byte{0x03}, 294),
		SignatureAlgorithmID: 0x0103,
		Signature:            bytes.Repeat([]byte{0x04}, 256),
	}
	b := s.ToBytes()
	got, _, err := SigningInfoFromBytes(b)
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(s, got) {
		t.Fatalf("roundtrip mismatch")
	}
}

func TestSigningInfos_Roundtrip(t *testing.T) {
	si := SigningInfo{
		ApkDigest:            bytes.Repeat([]byte{0x01}, 32),
		Certificate:          bytes.Repeat([]byte{0x02}, 100),
		AdditionalData:       []byte{},
		PublicKey:            bytes.Repeat([]byte{0x03}, 294),
		SignatureAlgorithmID: 0x0103,
		Signature:            bytes.Repeat([]byte{0x04}, 256),
	}
	s := SigningInfos{
		SigningInfo: si,
		SigningInfoBlocks: []SigningInfoBlock{
			{BlockID: 0x1b93ad61, SigningInfo: si.ToBytes()},
		},
	}
	b, err := s.ToBytes()
	if err != nil {
		t.Fatal(err)
	}
	got, err := SigningInfosFromBytes(b)
	if err != nil {
		t.Fatal(err)
	}
	if len(got.SigningInfoBlocks) != 1 {
		t.Fatalf("blocks: got %d, want 1", len(got.SigningInfoBlocks))
	}
	if got.SigningInfoBlocks[0].BlockID != 0x1b93ad61 {
		t.Fatalf("block ID mismatch: got %x", got.SigningInfoBlocks[0].BlockID)
	}
}

func TestV4Signature_Roundtrip(t *testing.T) {
	hi := HashingInfo{HashAlgorithm: 1, Log2BlockSize: 12, Salt: []byte{}, RawRootHash: bytes.Repeat([]byte{0xab}, 32)}
	si := SigningInfo{ApkDigest: bytes.Repeat([]byte{0x01}, 32), Certificate: []byte{1,2,3}, AdditionalData: []byte{}, PublicKey: []byte{4,5,6}, SignatureAlgorithmID: 0x0103, Signature: []byte{7,8,9}}
	sis := SigningInfos{SigningInfo: si}
	sisBytes, err := sis.ToBytes()
	if err != nil {
		t.Fatal(err)
	}
	v := V4Signature{Version: CurrentVersion, HashingInfo: hi.ToBytes(), SigningInfos: sisBytes}
	var buf bytes.Buffer
	if _, err := v.WriteTo(&buf); err != nil {
		t.Fatal(err)
	}
	got, err := ReadFrom(&buf)
	if err != nil {
		t.Fatal(err)
	}
	if got.Version != CurrentVersion {
		t.Fatalf("version: got %d", got.Version)
	}
	if !bytes.Equal(got.HashingInfo, hi.ToBytes()) {
		t.Fatalf("hashingInfo mismatch")
	}
	if !bytes.Equal(got.SigningInfos, sisBytes) {
		t.Fatalf("signingInfos mismatch")
	}
}

func TestGetSignedData(t *testing.T) {
	hi := HashingInfo{HashAlgorithm: 1, Log2BlockSize: 12, Salt: []byte{}, RawRootHash: bytes.Repeat([]byte{0xab}, 32)}
	si := SigningInfo{ApkDigest: bytes.Repeat([]byte{0x01}, 32), Certificate: []byte{1,2,3}, AdditionalData: []byte{}}
	b := GetSignedData(12345, hi, si)
	// size (LE32) must be len(b).
	if int(binary.LittleEndian.Uint32(b[0:4])) != len(b) {
		t.Fatalf("size mismatch: got %d, want %d", binary.LittleEndian.Uint32(b[0:4]), len(b))
	}
	// fileSize (LE64).
	if binary.LittleEndian.Uint64(b[4:12]) != 12345 {
		t.Fatalf("fileSize mismatch")
	}
	// hashAlgorithm (LE32).
	if binary.LittleEndian.Uint32(b[12:16]) != 1 {
		t.Fatalf("hashAlgorithm mismatch")
	}
	// log2BlockSize.
	if b[16] != 12 {
		t.Fatalf("log2BlockSize mismatch")
	}
}
