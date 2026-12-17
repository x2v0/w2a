package apk

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
)

type SanitizerFinding struct {
	Kind     string `json:"kind"`
	Evidence string `json:"evidence"`
}

type SanitizerInfo struct {
	Findings []SanitizerFinding `json:"findings,omitempty"`
}

var sanitizerTable = []rootPattern{
	{"getCanonicalPath", []string{"getCanonicalPath", "getCanonicalFile"}},
	{"getAbsolutePath", []string{"getAbsolutePath"}},
	{"normalize", []string{"normalize(", "Paths.get"}},
	{"dot-dot", []string{"..", "replace(\"..\"", "contains(\"..\""}},
	{"sanitize", []string{"sanitize", "escape"}},
}

func InspectSanitizer(zr *zip.Reader) SanitizerInfo {
	info := SanitizerInfo{}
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
		for _, p := range sanitizerTable {
			if seen[p.kind] {
				continue
			}
			for _, n := range p.needles {
				if bytes.Contains(data, []byte(n)) {
					info.Findings = append(info.Findings, SanitizerFinding{Kind: p.kind, Evidence: n})
					seen[p.kind] = true
					break
				}
			}
		}
	}
	return info
}
