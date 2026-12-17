package apk

import (
	"bytes"
	"strings"
)

// RootFinding is one root-detection signature found in DEX.
type RootFinding struct {
	Kind     string `json:"kind"`
	Evidence string `json:"evidence"`
}

// RootInfo is the summary of a root-detection scan.
type RootInfo struct {
	Findings []RootFinding `json:"findings,omitempty"`
}

type rootPattern struct {
	kind    string
	needles []string
}

var rootTable = []rootPattern{
	{"su-binary", []string{"system/xbin/su", "system/bin/su", "su --"}},
	{"busybox", []string{"busybox", "/system/xbin/busybox"}},
	{"magisk", []string{"com.topjohnwu.magisk", "magisk", "Magisk"}},
	{"superuser", []string{"com.koushikdutta.superuser", "eu.chainfire.supersu", "Superuser"}},
	{"xposed", []string{"de.robv.android.xposed", "XposedBridge"}},
	{"root-check", []string{"test-keys", "ro.debuggable", "ro.secure"}},
}

// InspectRootDetect scans classes*.dex for root-detection signatures.
func (a *APK) InspectRootDetect() RootInfo {
	info := RootInfo{}
	if a.Archive == nil {
		return info
	}
	seen := map[string]bool{}
	for _, e := range a.Archive.Entries {
		base := e.Name
		if idx := strings.LastIndex(base, "/"); idx >= 0 {
			base = base[idx+1:]
		}
		if !strings.HasPrefix(base, "classes") || !strings.HasSuffix(base, ".dex") {
			continue
		}
		data := e.Data
		if len(data) > 16<<20 {
			data = data[:16<<20]
		}
		for _, p := range rootTable {
			if seen[p.kind] {
				continue
			}
			for _, n := range p.needles {
				if bytes.Contains(data, []byte(n)) {
					info.Findings = append(info.Findings, RootFinding{Kind: p.kind, Evidence: n})
					seen[p.kind] = true
					break
				}
			}
		}
	}
	return info
}
