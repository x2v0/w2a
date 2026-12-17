package apk

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
)

type BridgeRiskFinding struct {
	Kind     string `json:"kind"`
	Evidence string `json:"evidence"`
}

type BridgeRiskInfo struct {
	Findings []BridgeRiskFinding `json:"findings,omitempty"`
}

var bridgeRiskTable = []rootPattern{
	{"exec", []string{"Runtime.getRuntime().exec", "exec("}},
	{"readFile", []string{"readFile", "FileInputStream"}},
	{"getClipboard", []string{"getClipboard", "ClipboardManager"}},
	{"FileOutputStream", []string{"FileOutputStream"}},
	{"os.system", []string{"os.system", "ProcessBuilder"}},
}

func InspectBridgeRisk(zr *zip.Reader) BridgeRiskInfo {
	info := BridgeRiskInfo{}
	if zr == nil {
		return info
	}
	seen := map[string]bool{}
	for _, f := range zr.File {
		base := f.Name
		if idx := strings.LastIndex(base, "/"); idx >= 0 {
			base = base[idx+1:]
		}
		if !strings.HasPrefix(base, "classes") || !strings.HasSuffix(base, ".dex") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(rc, 16<<20))
		rc.Close()
		if err != nil {
			continue
		}
		for _, p := range bridgeRiskTable {
			if seen[p.kind] {
				continue
			}
			for _, n := range p.needles {
				if bytes.Contains(data, []byte(n)) {
					info.Findings = append(info.Findings, BridgeRiskFinding{Kind: p.kind, Evidence: n})
					seen[p.kind] = true
					break
				}
			}
		}
	}
	return info
}
