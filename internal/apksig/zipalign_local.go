package apksig

// Local copy of apk.Zipalign to avoid import cycle (apk -> apksig -> apk).
// Pure-Go zipalign: STORED .so/resources.arsc aligned to pageSize.
// APK Signing Block is dropped (caller must re-sign — we call before v2 inject).

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"encoding/binary"
	"fmt"
	"hash/crc32"
	"io"
)

// ZipalignLocal returns a copy of src with .so/resources.arsc data offsets
// aligned. pageSize 4 (classic) or 16384 (Android 15+, 16 KB pages).
func ZipalignLocal(src []byte, pageSize int) ([]byte, error) {
	if pageSize != 4 && pageSize != 16384 {
		return nil, fmt.Errorf("zipalign: pageSize must be 4 or 16384")
	}
	zr, err := zip.NewReader(bytes.NewReader(src), int64(len(src)))
	if err != nil {
		return nil, fmt.Errorf("zipalign: read zip: %w", err)
	}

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

	for _, f := range zr.File {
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
			zw, _ := flate.NewWriter(&cbuf, flate.DefaultCompression)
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
		switch {
		case f.Name == "resources.arsc":
			want = 4
		case len(f.Name) >= 4 && f.Name[:4] == "lib/" && len(f.Name) >= 3 && f.Name[len(f.Name)-3:] == ".so":
			want = pageSize
		}
		if want > 0 && method != zip.Store {
			method = zip.Store
			comp = data
		}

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

		var hdr [30]byte
		binary.LittleEndian.PutUint32(hdr[0:], 0x04034b50)
		binary.LittleEndian.PutUint16(hdr[4:], 20)
		binary.LittleEndian.PutUint16(hdr[6:], 0)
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
		binary.LittleEndian.PutUint32(h[42:], uint32(r.hdrOff))
		buf.Write(h[:])
		buf.WriteString(r.name)
	}
	cdEnd := int64(buf.Len())

	var eocd [22]byte
	binary.LittleEndian.PutUint32(eocd[0:], 0x06054b50)
	binary.LittleEndian.PutUint16(eocd[8:], uint16(len(cds)))
	binary.LittleEndian.PutUint16(eocd[10:], uint16(len(cds)))
	binary.LittleEndian.PutUint32(eocd[12:], uint32(cdEnd-cdStart))
	binary.LittleEndian.PutUint32(eocd[16:], uint32(cdStart))
	buf.Write(eocd[:])

	return buf.Bytes(), nil
}
