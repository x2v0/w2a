package apk

import (
	"regexp"
	"strings"
)

// PIIFinding is one potential secret found in APK assets.
type PIIFinding struct {
	File  string `json:"file"`
	Kind  string `json:"kind"`
	Match string `json:"match"` // masked, e.g. "ab***yz"
}

// PIIInfo is the summary of a PII scan.
type PIIInfo struct {
	Findings []PIIFinding `json:"findings,omitempty"`
}

type piiPattern struct {
	kind string
	re   *regexp.Regexp
}

var piiPatterns = []piiPattern{
	{"email", regexp.MustCompile(`[a-zA-Z0-9._%+\-]+@[a-zA-Z0-9.\-]+\.[a-zA-Z]{2,}`)},
	{"phone", regexp.MustCompile(`\+?[1-9]\d{9,14}`)},
	{"aws-key", regexp.MustCompile(`AKIA[0-9A-Z]{16}`)},
	{"google-api-key", regexp.MustCompile(`AIza[0-9A-Za-z_\-]{35}`)},
	{"generic-token", regexp.MustCompile(`(?i)(token|secret|api[_-]?key|password)\s*[:=]\s*["']?([a-zA-Z0-9_\-]{16,})`)},
}

// InspectPII scans assets/, res/raw/, *.html/*.js/*.json for PII/secrets.
// Files larger than 1 MiB and binary files are skipped.
func (a *APK) InspectPII() PIIInfo {
	info := PIIInfo{}
	if a.Archive == nil {
		return info
	}
	for _, f := range a.Archive.Entries {
		if !isTextCandidate(f.Name) {
			continue
		}
		if len(f.Data) > 1<<20 {
			continue
		}
		text := string(f.Data)
		if strings.IndexByte(text, 0) >= 0 {
			continue // binary
		}
		for _, p := range piiPatterns {
			for _, m := range p.re.FindAllString(text, 8) {
				info.Findings = append(info.Findings, PIIFinding{
					File: f.Name, Kind: p.kind, Match: maskMatch(m),
				})
			}
		}
	}
	return info
}

func isTextCandidate(name string) bool {
	if strings.HasPrefix(name, "assets/") || strings.HasPrefix(name, "res/raw/") {
		return true
	}
	for _, ext := range []string{".html", ".htm", ".js", ".json", ".txt", ".xml", ".yaml", ".yml", ".env", ".properties"} {
		if strings.HasSuffix(name, ext) {
			return true
		}
	}
	return false
}

// maskMatch keeps first/last 2 chars for matches >= 6 chars, else "***".
func maskMatch(s string) string {
	if len(s) < 6 {
		return "***"
	}
	return s[:2] + "***" + s[len(s)-2:]
}
