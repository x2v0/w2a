package apk

import (
	"bytes"
	"strings"
)

// PinFinding is one SSL-pinning signature found in DEX.
type PinFinding struct {
	Kind     string `json:"kind"`
	Evidence string `json:"evidence"`
}

// PinInfo is the summary of an SSL-pinning scan.
type PinInfo struct {
	Findings []PinFinding `json:"findings,omitempty"`
}

var pinTable = []rootPattern{
	{"okhttp-cert-pinner", []string{"okhttp3/CertificatePinner", "CertificatePinner$Builder"}},
	{"trustmanager", []string{"X509TrustManager", "TrustManagerFactory", "checkServerTrusted"}},
	{"hostname-verifier", []string{"HostnameVerifier", "setDefaultHostnameVerifier"}},
	{"network-security-config", []string{"network_security_config", "pin-set", "digest=\"sha256/"}},
	{"conscrypt-pin", []string{"com/android/org/conscrypt", "TrustedCertificateIndex"}},
}

// InspectSSLPinning scans classes*.dex for SSL-pinning signatures.
func (a *APK) InspectSSLPinning() PinInfo {
	info := PinInfo{}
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
		for _, p := range pinTable {
			if seen[p.kind] {
				continue
			}
			for _, n := range p.needles {
				if bytes.Contains(data, []byte(n)) {
					info.Findings = append(info.Findings, PinFinding{Kind: p.kind, Evidence: n})
					seen[p.kind] = true
					break
				}
			}
		}
	}
	return info
}
