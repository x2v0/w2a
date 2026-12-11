package apk

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
)

// BridgeFinding is one JS-bridge signature found in DEX.
type BridgeFinding struct {
	Kind     string `json:"kind"`
	Evidence string `json:"evidence"`
}

type BridgeInfo struct {
	Findings []BridgeFinding `json:"findings,omitempty"`
}

var bridgeTable = []rootPattern{
	{"addJavascriptInterface", []string{"addJavascriptInterface", "addJavascriptInterface("}},
	{"JavascriptInterface-annotation", []string{"@JavascriptInterface", "JavascriptInterface;"}},
	{"postEvent", []string{"postEvent", "postEvent("}},
	{"resolveShare", []string{"resolveShare", "resolveShare("}},
	{"getUserInfo", []string{"getUserInfo", "getUserInfo("}},
}

func InspectBridge(zr *zip.Reader) BridgeInfo {
	info := BridgeInfo{}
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
		for _, p := range bridgeTable {
			if seen[p.kind] {
				continue
			}
			for _, n := range p.needles {
				if bytes.Contains(data, []byte(n)) {
					info.Findings = append(info.Findings, BridgeFinding{Kind: p.kind, Evidence: n})
					seen[p.kind] = true
					break
				}
			}
		}
	}
	return info
}
