package apk

import (
	"bytes"
	"strings"
)

// scanDEX iterates classes*.dex (cap 16 MiB) and returns one finding
// per kind in table (deduped). Shared by anti_debug/emulator/proxy/
// frida_detect/xposed_detect/root_detect/ssl_pinning.
func (a *APK) scanDEX(table []rootPattern) []RootFinding {
	var out []RootFinding
	if a.Archive == nil {
		return out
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
		for _, p := range table {
			if seen[p.kind] {
				continue
			}
			for _, n := range p.needles {
				if bytes.Contains(data, []byte(n)) {
					out = append(out, RootFinding{Kind: p.kind, Evidence: n})
					seen[p.kind] = true
					break
				}
			}
		}
	}
	return out
}
