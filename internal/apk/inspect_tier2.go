// Package apk — Tier 2 inspection: ELF, CRC, duplicates, zip-bomb,
// build time, icon, DEX method estimate.
package apk

import (
	"archive/zip"
	"bytes"
	"compress/flate"
	"debug/elf"
	"hash/crc32"
	"io"
	"sort"
	"strings"
	"time"
)

// ElfInfo describes one native lib's ELF header.
type ElfInfo struct {
	Path    string `json:"path"`
	Magic   string `json:"magic"`
	Class   string `json:"class"`
	Machine string `json:"machine"`
	Type    string `json:"type"`
	Static  bool   `json:"static"`
	Error   string `json:"error,omitempty"`
}

// DexInfo is the DEX method-count estimate (Android 64K limit).
type DexInfo struct {
	Count           int `json:"count"`
	MethodsEstimate int `json:"methodsEstimate"`
	Limit           int `json:"limit"`
}

// IconInfo is one launcher-icon entry.
type IconInfo struct {
	Path   string `json:"path"`
	Size   int    `json:"size"`
	Folder string `json:"folder"`
}

// EntryCRC reports zip CRC32 integrity.
type EntryCRC struct {
	OK         bool     `json:"ok"`
	Mismatched []string `json:"mismatched,omitempty"`
}

// ZipBomb is a suspicious compression-ratio entry.
type ZipBomb struct {
	Path      string  `json:"path"`
	Stored    uint64  `json:"stored"`
	Compress  uint64  `json:"compressed"`
	Ratio     float64 `json:"ratio"`
}

// InspectElf reads ELF headers of every lib/*.so.
func InspectElf(zr *zip.Reader) []ElfInfo {
	var out []ElfInfo
	for _, f := range zr.File {
		if !strings.HasPrefix(f.Name, "lib/") || !strings.HasSuffix(f.Name, ".so") {
			continue
		}
		info := ElfInfo{Path: f.Name}
		rc, err := f.Open()
		if err != nil {
			info.Error = err.Error()
			out = append(out, info)
			continue
		}
		buf := make([]byte, f.UncompressedSize64)
		if _, err := io.ReadFull(rc, buf); err != nil {
			rc.Close()
			info.Error = err.Error()
			out = append(out, info)
			continue
		}
		rc.Close()
		if len(buf) < 4 || !bytes.Equal(buf[:4], []byte{0x7F, 'E', 'L', 'F'}) {
			info.Magic = "not ELF"
			out = append(out, info)
			continue
		}
		info.Magic = "ELF"
		ef, err := elf.NewFile(bytes.NewReader(buf))
		if err != nil {
			info.Error = err.Error()
			out = append(out, info)
			continue
		}
		info.Class = ef.Class.String()
		info.Machine = ef.Machine.String()
		info.Type = ef.Type.String()
		// static: no PT_DYNAMIC program header.
		hasDyn := false
		for _, p := range ef.Progs {
			if p.Type == elf.PT_DYNAMIC {
				hasDyn = true
				break
			}
		}
		info.Static = !hasDyn
		ef.Close()
		out = append(out, info)
	}
	return out
}

// InspectDex counts classes*.dex and sums method_ids_size.
// DEX header layout: magic(8) ... method_ids_size at 0x58 (uint32 LE).
func InspectDex(zr *zip.Reader) DexInfo {
	info := DexInfo{Limit: 65536}
	total := 0
	for _, f := range zr.File {
		base := f.Name
		if idx := strings.LastIndex(base, "/"); idx >= 0 {
			base = base[idx+1:]
		}
		if !strings.HasPrefix(base, "classes") || !strings.HasSuffix(base, ".dex") {
			continue
		}
		info.Count++
		rc, err := f.Open()
		if err != nil {
			continue
		}
		// Need at least 0x5c bytes.
		hdr := make([]byte, 0x5c)
		if _, err := io.ReadFull(rc, hdr); err != nil {
			rc.Close()
			continue
		}
		rc.Close()
		if !bytes.Equal(hdr[:4], []byte{'d', 'e', 'x', '\n'}) {
			continue
		}
		methods := uint32(hdr[0x58]) | uint32(hdr[0x59])<<8 | uint32(hdr[0x5a])<<16 | uint32(hdr[0x5b])<<24
		total += int(methods)
	}
	info.MethodsEstimate = total
	return info
}

// InspectEntryCRC verifies CRC32 of every entry against the zip header.
func InspectEntryCRC(zr *zip.Reader) EntryCRC {
	out := EntryCRC{OK: true}
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			out.OK = false
			out.Mismatched = append(out.Mismatched, f.Name+" (open: "+err.Error()+")")
			continue
		}
		h := crc32.NewIEEE()
		if _, err := io.Copy(h, rc); err != nil {
			rc.Close()
			out.OK = false
			out.Mismatched = append(out.Mismatched, f.Name+" (read: "+err.Error()+")")
			continue
		}
		rc.Close()
		if h.Sum32() != f.CRC32 {
			out.OK = false
			out.Mismatched = append(out.Mismatched, f.Name)
		}
	}
	return out
}

// InspectDuplicates finds zip entries with the same name (last wins in index,
// but both are physically present — a common wta-build regression).
func InspectDuplicates(zr *zip.Reader) []string {
	seen := map[string]int{}
	for _, f := range zr.File {
		seen[f.Name]++
	}
	var out []string
	for name, n := range seen {
		if n > 1 {
			out = append(out, name)
		}
	}
	sort.Strings(out)
	return out
}

// InspectZipBombs flags entries whose uncompressed/compressed ratio > 100.
func InspectZipBombs(zr *zip.Reader) []ZipBomb {
	var out []ZipBomb
	for _, f := range zr.File {
		if f.CompressedSize64 == 0 || f.Method == zip.Store {
			continue
		}
		ratio := float64(f.UncompressedSize64) / float64(f.CompressedSize64)
		if ratio > 100 {
			out = append(out, ZipBomb{
				Path:     f.Name,
				Stored:   f.UncompressedSize64,
				Compress: f.CompressedSize64,
				Ratio:    ratio,
			})
		}
	}
	return out
}

// InspectBuildTime returns the max zip-entry mtime (build timestamp).
func InspectBuildTime(zr *zip.Reader) string {
	var max time.Time
	for _, f := range zr.File {
		if f.Modified.After(max) {
			max = f.Modified
		}
	}
	if max.IsZero() {
		return ""
	}
	return max.UTC().Format(time.RFC3339)
}

// InspectIcons returns launcher-icon candidates.
func InspectIcons(a *APK) []IconInfo {
	var out []IconInfo
	for _, ic := range a.FindIcons() {
		out = append(out, IconInfo{Path: ic.Name, Size: ic.Size, Folder: ic.Folder})
	}
	return out
}

// suppress unused flate (kept for future deflate-stream sanity checks)
var _ = flate.NewReader
