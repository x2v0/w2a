package apk

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
)

type FileProviderFinding struct {
	Kind     string `json:"kind"`
	Evidence string `json:"evidence"`
}

type FileProviderInfo struct {
	Findings []FileProviderFinding `json:"findings,omitempty"`
}

var fileProviderTable = []rootPattern{
	{"FileProvider", []string{"FileProvider", "getUriForFile"}},
	{"FLAG_GRANT_READ_URI_PERMISSION", []string{"FLAG_GRANT_READ_URI_PERMISSION"}},
	{"getCacheDir", []string{"getCacheDir", "getExternalCacheDir"}},
	{"FileOutputStream", []string{"FileOutputStream"}},
}

func InspectFileProvider(zr *zip.Reader) FileProviderInfo {
	info := FileProviderInfo{}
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
		for _, p := range fileProviderTable {
			if seen[p.kind] {
				continue
			}
			for _, n := range p.needles {
				if bytes.Contains(data, []byte(n)) {
					info.Findings = append(info.Findings, FileProviderFinding{Kind: p.kind, Evidence: n})
					seen[p.kind] = true
					break
				}
			}
		}
	}
	return info
}
