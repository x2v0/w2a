package apk

// Pure-Go zipalign: rebuilds the zip with STORED .so / resources.arsc
// entries padded so that their data offsets are multiples of pageSize.
// 1:1 with AOSP build-tools/zipalign (ZipAlign.cpp) for the alignment rule;
// APK Signing Block is dropped (caller must re-sign).
//
// Not to be confused with Align() in align.go, which shells out to the
// external zipalign binary when it is available. Zipalign() is the
// 100%-Termux fallback (rule #17: no /tmp, no external binaries).

import (
	"archive/zip"
	"bytes"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
	"os"
	"sort"
)

// AlignedInfo is the result of InspectAlignmentOffset.
type AlignedInfo struct {
	PageSize int               `json:"pageSize"`
	OK       bool              `json:"ok"`
	Entries  map[string]int64  `json:"entries"` // name -> data offset
	Bad      []string          `json:"bad,omitempty"`
}

// dataOffset returns the offset of the first data byte of a local file
// header at position off in b, given the extra field length.
func dataOffset(b []byte, off int) int {
	// local header: sig(4) ver(2) flags(2) method(2) time(2) date(2)
	//               crc(4) csize(4) usize(4) nameLen(2) extraLen(2) = 30
	if off+30 > len(b) {
		return -1
	}
	nameLen := int(binary.LittleEndian.Uint16(b[off+26:]))
	extraLen := int(binary.LittleEndian.Uint16(b[off+28:]))
	return off + 30 + nameLen + extraLen
}

// InspectAlignmentOffset reads the central directory (AOSP zipalign -c
// does the same: local header csize may be 0 when a data descriptor is
// used, so we must consult the CD for the real compressed size) and
// checks that data offsets for .so (pageSize) and resources.arsc (4)
// are aligned.
func InspectAlignmentOffset(src []byte, pageSize int) (AlignedInfo, error) {
	info := AlignedInfo{PageSize: pageSize, OK: true, Entries: map[string]int64{}}
	// Find EOCD.
	eocdOff := -1
	for i := len(src) - 22; i >= 0; i-- {
		if binary.LittleEndian.Uint32(src[i:]) == 0x06054b50 {
			eocdOff = i
			break
		}
	}
	if eocdOff < 0 {
		return info, fmt.Errorf("zipalign: EOCD not found")
	}
	cdCount := int(binary.LittleEndian.Uint16(src[eocdOff+10:]))
	cdOff := int(binary.LittleEndian.Uint32(src[eocdOff+16:]))
	pos := cdOff
	for k := 0; k < cdCount; k++ {
		if pos+46 > len(src) || binary.LittleEndian.Uint32(src[pos:]) != 0x02014b50 {
			return info, fmt.Errorf("zipalign: bad CD entry %d at %d", k, pos)
		}
		nameLen := int(binary.LittleEndian.Uint16(src[pos+28:]))
		extraLen := int(binary.LittleEndian.Uint16(src[pos+30:]))
		commentLen := int(binary.LittleEndian.Uint16(src[pos+32:]))
		csize := int(binary.LittleEndian.Uint32(src[pos+20:]))
		hdrOff := int(binary.LittleEndian.Uint32(src[pos+42:]))
		name := string(src[pos+46 : pos+46+nameLen])
		doff := dataOffset(src, hdrOff)
		if doff < 0 {
			return info, fmt.Errorf("zipalign: bad local header for %s at %d", name, hdrOff)
		}
		info.Entries[name] = int64(doff)
		var want int
		switch {
		case len(name) >= 7 && name[:4] == "lib/" && len(name) >= 3 && name[len(name)-3:] == ".so":
			want = pageSize
		case name == "resources.arsc":
			want = 4
		}
		if want > 0 && doff%want != 0 {
			info.OK = false
			info.Bad = append(info.Bad, name)
		}
		_ = csize // csize from CD is only needed for traversal if we walked local headers
		pos += 46 + nameLen + extraLen + commentLen
	}
	return info, nil
}

// Zipalign returns a copy of src with .so / resources.arsc data offsets
// aligned. pageSize 4 (classic) or 16384 (Android 15+, 16 KB pages).
// All other entries keep their compression method.
func Zipalign(src []byte, pageSize int) ([]byte, error) {
	if pageSize != 4 && pageSize != 16384 {
		return nil, fmt.Errorf("zipalign: pageSize must be 4 or 16384")
	}
	zr, err := zip.NewReader(bytes.NewReader(src), int64(len(src)))
	if err != nil {
		return nil, fmt.Errorf("zipalign: read zip: %w", err)
	}

	// Stable order: as in the archive.
	files := zr.File

	var buf bytes.Buffer
	type cdRec struct {
		name    string
		method  uint16
		crc     uint32
		csize   uint64
		usize   uint64
		hdrOff  int64
		modTime uint16
		modDate uint16
	}
	var cds []cdRec

	for _, f := range files {
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("zipalign: open %s: %w", f.Name, err)
		}
		data, err := io.ReadAll(rc)
		rc.Close()
		if err != nil {
			return nil, fmt.Errorf("zipalign: read %s: %w", f.Name, err)
		}

		method := f.Method
		var comp []byte
		if method == zip.Deflate {
			var cbuf bytes.Buffer
			zw := newFlateWriter(&cbuf)
			if _, err := zw.Write(data); err != nil {
				return nil, err
			}
			if err := zw.Close(); err != nil {
				return nil, err
			}
			comp = cbuf.Bytes()
		} else {
			comp = data
		}
		crc := crc32.ChecksumIEEE(data)

		want := 0
		if method == zip.Store {
			switch {
			case len(f.Name) >= 7 && f.Name[:4] == "lib/" && len(f.Name) >= 3 && f.Name[len(f.Name)-3:] == ".so":
				want = pageSize
			case f.Name == "resources.arsc":
				want = 4
			}
		}
		if want > 0 && method != zip.Store {
			// .so / resources.arsc must be STORED for mmap; force Store.
			method = zip.Store
			comp = data
			want = pageSize // re-check with stored size
			if f.Name == "resources.arsc" {
				want = 4
			}
		}

		// Build Extra so that data offset % want == 0.
		// local header is 30 + len(name) bytes; Extra is appended before data.
		hdrOff := int64(buf.Len())
		base := int(hdrOff) + 30 + len(f.Name)
		extra := []byte{}
		if want > 0 {
			pad := (want - (base % want)) % want
			if pad > 0 {
				extra = make([]byte, pad)
			}
		}
		if len(extra) > 0xFFFF {
			return nil, fmt.Errorf("zipalign: extra too large for %s (%d)", f.Name, len(extra))
		}

		// Local file header.
		var hdr [30]byte
		binary.LittleEndian.PutUint32(hdr[0:], 0x04034b50)
		binary.LittleEndian.PutUint16(hdr[4:], 20) // version needed
		binary.LittleEndian.PutUint16(hdr[6:], 0)  // flags
		binary.LittleEndian.PutUint16(hdr[8:], method)
		binary.LittleEndian.PutUint16(hdr[10:], f.ModifiedTime)
		binary.LittleEndian.PutUint16(hdr[12:], f.ModifiedDate)
		binary.LittleEndian.PutUint32(hdr[14:], crc)
		binary.LittleEndian.PutUint32(hdr[18:], uint32(len(comp)))
		binary.LittleEndian.PutUint32(hdr[22:], uint32(len(data)))
		binary.LittleEndian.PutUint16(hdr[26:], uint16(len(f.Name)))
		binary.LittleEndian.PutUint16(hdr[28:], uint16(len(extra)))
		buf.Write(hdr[:])
		buf.WriteString(f.Name)
		buf.Write(extra)
		buf.Write(comp)

		cds = append(cds, cdRec{
			name: f.Name, method: method, crc: crc,
			csize: uint64(len(comp)), usize: uint64(len(data)),
			hdrOff: hdrOff, modTime: f.ModifiedTime, modDate: f.ModifiedDate,
		})
	}

	// Central directory.
	cdStart := int64(buf.Len())
	for _, r := range cds {
		var h [46]byte
		binary.LittleEndian.PutUint32(h[0:], 0x02014b50)
		binary.LittleEndian.PutUint16(h[4:], 20)
		binary.LittleEndian.PutUint16(h[6:], 20)
		binary.LittleEndian.PutUint16(h[8:], 0)
		binary.LittleEndian.PutUint16(h[10:], r.method)
		binary.LittleEndian.PutUint16(h[12:], r.modTime)
		binary.LittleEndian.PutUint16(h[14:], r.modDate)
		binary.LittleEndian.PutUint32(h[16:], r.crc)
		binary.LittleEndian.PutUint32(h[20:], uint32(r.csize))
		binary.LittleEndian.PutUint32(h[24:], uint32(r.usize))
		binary.LittleEndian.PutUint16(h[28:], uint16(len(r.name)))
		// h[30:32] extra len = 0
		// h[32:34] comment len = 0
		// h[34:36] disk start = 0
		// h[36:38] internal attrs = 0
		// h[38:42] external attrs = 0
		binary.LittleEndian.PutUint32(h[42:], uint32(r.hdrOff))
		buf.Write(h[:])
		buf.WriteString(r.name)
	}
	cdEnd := int64(buf.Len())

	// EOCD.
	var eocd [22]byte
	binary.LittleEndian.PutUint32(eocd[0:], 0x06054b50)
	binary.LittleEndian.PutUint16(eocd[8:], uint16(len(cds)))
	binary.LittleEndian.PutUint16(eocd[10:], uint16(len(cds)))
	binary.LittleEndian.PutUint32(eocd[12:], uint32(cdEnd-cdStart))
	binary.LittleEndian.PutUint32(eocd[16:], uint32(cdStart))
	buf.Write(eocd[:])

	return buf.Bytes(), nil
}

// newFlateWriter is defined in zip_flate.go to avoid import cycles.
var _ = sort.Ints
var _ = os.Stdout
