// Package apk — inspection helpers for `wta inspect` (Tier 1).
//
// Covers: manifest fields (label/min/target/compileSdk + extractNativeLibs
// + usesCleartextTraffic + debuggable + foregroundServiceType), ABI declared
// vs present, v1-v4 signing detection + cert details, zipalign4/16k + ELF p_align.
//
// Design: pure functions on top of existing APK/AXMLNode/ListNativeLibs.
// No new dependencies (only archive/zip, debug/elf, crypto/x509).
package apk

import (
	"archive/zip"
	"bytes"
	"crypto/sha256"
	"crypto/x509"
	"debug/elf"
	"encoding/asn1"
	"encoding/hex"
	"fmt"
	"os"
	"strings"
)

// ManifestInfo holds the parsed subset of <manifest>/<uses-sdk>/<application>
// that callers (CI, agent-proof) need to verify.
type ManifestInfo struct {
	Label                  string   `json:"label,omitempty"`
	MinSdk                 int      `json:"minSdk,omitempty"`
	TargetSdk              int      `json:"targetSdk,omitempty"`
	CompileSdk             int      `json:"compileSdk,omitempty"`
	ExtractNativeLibs      bool     `json:"extractNativeLibs"`
	UsesCleartextTraffic   bool     `json:"usesCleartextTraffic"`
	Debuggable             bool     `json:"debuggable"`
	ForegroundServiceTypes []string `json:"foregroundServiceTypes,omitempty"`
}

// AbisInfo lists declared (manifest) vs present (lib/) ABIs.
// In type: custom APKs declared is empty — runtime uses lib/ directly.
type AbisInfo struct {
	Declared []string `json:"declared"`
	Present  []string `json:"present"`
}

// SigningInfo reports v1-v4 detection and the signing certificate.
type SigningInfo struct {
	V1         bool   `json:"v1"`
	V2         bool   `json:"v2"`
	V3         bool   `json:"v3"`
	V3_1       bool   `json:"v3_1,omitempty"`
	V4         bool   `json:"v4,omitempty"`
	CertSha256 string `json:"certSha256,omitempty"`
	CertDn     string `json:"certDn,omitempty"`
	CertExpiry string `json:"certExpiry,omitempty"`
	Error      string `json:"error,omitempty"`
}

// AlignmentInfo reports zipalign4/16k and per-.so ELF p_align.
type AlignmentInfo struct {
	Zipalign4   bool              `json:"zipalign4"`
	Zipalign16k bool              `json:"zipalign16k"`
	ElfPAlign   map[string]uint64 `json:"elfPAlign,omitempty"`
}

// ---- manifest ----

// InspectManifest extracts the manifest summary.
func (a *APK) InspectManifest() ManifestInfo {
	info := ManifestInfo{}
	if a.Manifest == nil || a.Manifest.Root == nil {
		return info
	}
	root := a.Manifest.Root

	if sdk := root.FindChild("uses-sdk"); sdk != nil {
		info.MinSdk = intAttr(sdk, "minSdkVersion")
		info.TargetSdk = intAttr(sdk, "targetSdkVersion")
	}
	info.CompileSdk = intAttr(root, "compileSdkVersion")
	if info.CompileSdk == 0 {
		info.CompileSdk = intAttr(root, "platformBuildVersionCode")
	}

	if app := root.FindChild("application"); app != nil {
		if l := app.Attr("label"); l != nil {
			if l.ValueStr != "" {
				info.Label = l.ValueStr
			} else if l.ValueType == TypeReference {
				info.Label = fmt.Sprintf("@0x%08x", l.ValueData)
			}
		}
		info.ExtractNativeLibs = boolAttr(app, "extractNativeLibs")
		info.UsesCleartextTraffic = boolAttr(app, "usesCleartextTraffic")
		info.Debuggable = boolAttr(app, "debuggable")
		for _, svc := range app.FindChildren("service") {
			t := svc.Attr("foregroundServiceType")
			if t == nil {
				continue
			}
			if t.ValueStr != "" {
				info.ForegroundServiceTypes = append(info.ForegroundServiceTypes, t.ValueStr)
			}
		}
	}
	return info
}

func intAttr(n *AXMLNode, name string) int {
	if n == nil {
		return 0
	}
	a := n.Attr(name)
	if a == nil {
		return 0
	}
	switch a.ValueType {
	case TypeIntDec, TypeIntHex, TypeIntBoolean:
		return int(int32(a.ValueData))
	}
	return 0
}

func boolAttr(n *AXMLNode, name string) bool {
	if n == nil {
		return false
	}
	a := n.Attr(name)
	if a == nil {
		return false
	}
	if a.ValueType == TypeIntBoolean {
		return a.ValueData != 0
	}
	if a.ValueType == TypeString {
		return strings.EqualFold(a.ValueStr, "true")
	}
	return false
}

// ---- abis ----

// InspectAbis lists ABIs present in lib/ and declared in the manifest.
func (a *APK) InspectAbis() AbisInfo {
	info := AbisInfo{Declared: []string{}, Present: []string{}}
	libs := a.ListNativeLibs()
	for abi := range libs {
		info.Present = append(info.Present, abi)
	}
	// Declared is populated from <uses-native-library> (rare in type: custom).
	if a.Manifest != nil && a.Manifest.Root != nil {
		for _, un := range a.Manifest.Root.FindChildren("uses-native-library") {
			if n := un.AttrValue("name"); n != "" {
				info.Declared = append(info.Declared, n)
			}
		}
	}
	return info
}

// ---- signing ----

// InspectSigning detects v1-v4 signatures. apkPath is needed for v4 (.idsig)
// detection and for v2/v3/v3.1 block reading (not kept in APK.Archive).
func (a *APK) InspectSigning(apkPath string) SigningInfo {
	info := SigningInfo{}

	// v1 (JAR): META-INF/MANIFEST.MF + at least one .SF
	if a.Archive.Has("META-INF/MANIFEST.MF") {
		for _, e := range a.Archive.Entries {
			if strings.HasPrefix(e.Name, "META-INF/") && strings.HasSuffix(e.Name, ".SF") {
				info.V1 = true
				break
			}
		}
	}

	// v2/v3/v3.1: APK Signing Block
	data, err := os.ReadFile(apkPath)
	if err == nil {
		v2, v3, v31 := findAPKSigningBlock(data)
		info.V2, info.V3, info.V3_1 = v2, v3, v31
	}

	// v4: <apk>.idsig
	if _, err := os.Stat(apkPath + ".idsig"); err == nil {
		info.V4 = true
	}

	// cert: from v1 PKCS#7 (META-INF/*.RSA)
	for _, e := range a.Archive.Entries {
		if !strings.HasPrefix(e.Name, "META-INF/") {
			continue
		}
		if !strings.HasSuffix(e.Name, ".RSA") && !strings.HasSuffix(e.Name, ".EC") && !strings.HasSuffix(e.Name, ".DSA") {
			continue
		}
		if cert := parseCertFromPKCS7(e.Data); cert != nil {
			sum := sha256.Sum256(cert.Raw)
			info.CertSha256 = hex.EncodeToString(sum[:])
			info.CertDn = cert.Subject.String()
			info.CertExpiry = cert.NotAfter.UTC().Format("2006-01-02T15:04:05Z")
			break
		}
	}
	return info
}

func parseCertFromPKCS7(data []byte) *x509.Certificate {
	try := func(raw []byte) *x509.Certificate {
		if cert, err := x509.ParseCertificate(raw); err == nil {
			return cert
		}
		return nil
	}
	// Fast path: the whole payload might already be a single DER cert.
	if cert := try(data); cert != nil {
		return cert
	}

	// PKCS#7 ContentInfo -> SignedData -> Certificates [0] EXPLICIT.
	type contentInfo struct {
		ContentType asn1.ObjectIdentifier
		Content     asn1.RawValue `asn1:"explicit,optional,tag:0"`
	}
	type signedData struct {
		Version          int
		DigestAlgorithms asn1.RawValue `asn1:"set"`
		ContentInfo      asn1.RawValue
		Certificates     asn1.RawValue `asn1:"optional,tag:0"`
		SignerInfos      asn1.RawValue `asn1:"set"`
	}
	var ci contentInfo
	if _, err := asn1.Unmarshal(data, &ci); err != nil {
		return nil
	}
	var sd signedData
	if _, err := asn1.Unmarshal(ci.Content.Bytes, &sd); err != nil {
		return nil
	}
	// sd.Certificates.Bytes contains concatenated DER certs.
	raw := sd.Certificates.Bytes
	for len(raw) > 0 {
		var rv asn1.RawValue
		rest, err := asn1.Unmarshal(raw, &rv)
		if err != nil {
			break
		}
		if cert := try(rv.FullBytes); cert != nil {
			return cert
		}
		raw = rest
	}
	return nil
}

func findAPKSigningBlock(data []byte) (v2, v3, v31 bool) {
	magic := []byte("APK Sig Block 42")
	idx := bytes.LastIndex(data, magic)
	if idx < 24 {
		return
	}
	endSizeOff := idx - 8
	endSize := le64(data[endSizeOff:])
	if endSize < 24 {
		return
	}
	// endSize = pairs + 8 + 16 (spec); start = endSizeOff - (endSize - 16).
	startSizeOff := endSizeOff - int(endSize) + 16
	if startSizeOff < 0 || startSizeOff+8 > endSizeOff {
		return
	}
	body := data[startSizeOff+8 : endSizeOff]
	pos := 0
	for pos+12 <= len(body) {
		pairLen := le64(body[pos:])
		if pairLen < 4 || pairLen > uint64(len(body)-pos-8) {
			return
		}
		pairID := le32(body[pos+8:])
		switch pairID {
		case 0x7109871a:
			v2 = true
		case 0xf05368c0:
			v3 = true
		case 0x1b93ad61:
			v31 = true
		}
		pos += 8 + int(pairLen)
	}
	return
}

func le64(b []byte) uint64 {
	if len(b) < 8 {
		return 0
	}
	return uint64(b[0]) | uint64(b[1])<<8 | uint64(b[2])<<16 | uint64(b[3])<<24 |
		uint64(b[4])<<32 | uint64(b[5])<<40 | uint64(b[6])<<48 | uint64(b[7])<<56
}

func le32(b []byte) uint32 {
	if len(b) < 4 {
		return 0
	}
	return uint32(b[0]) | uint32(b[1])<<8 | uint32(b[2])<<16 | uint32(b[3])<<24
}

// ---- alignment ----

// InspectAlignment checks zipalign4/16k on .so entries and reads ELF p_align.
// All native libs must be STORED (uncompressed) so the Android linker can mmap.
// For 16 KB pages (Android 15+), ELF PT_LOAD p_align >= 16384.
func (a *APK) InspectAlignment(zr *zip.Reader) AlignmentInfo {
	info := AlignmentInfo{ElfPAlign: map[string]uint64{}}
	allStored := true
	for _, f := range zr.File {
		if !strings.HasPrefix(f.Name, "lib/") || !strings.HasSuffix(f.Name, ".so") {
			continue
		}
		if f.Method != zip.Store {
			allStored = false
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		buf := make([]byte, f.UncompressedSize64)
		if _, err := rc.Read(buf); err != nil {
			rc.Close()
			continue
		}
		rc.Close()
		ef, err := elf.NewFile(bytes.NewReader(buf))
		if err != nil {
			continue
		}
		var maxAlign uint64
		for _, p := range ef.Progs {
			if p.Type == elf.PT_LOAD && p.Align > maxAlign {
				maxAlign = p.Align
			}
		}
		info.ElfPAlign[f.Name] = maxAlign
		ef.Close()
	}
	info.Zipalign4 = allStored
	info.Zipalign16k = allStored
	for _, al := range info.ElfPAlign {
		if al < 16384 {
			info.Zipalign16k = false
			break
		}
	}
	return info
}
