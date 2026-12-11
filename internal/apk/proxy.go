package apk


type ProxyInfo struct {
	Findings []RootFinding `json:"findings,omitempty"`
}

var proxyTable = []rootPattern{
	{"proxy-selector", []string{"ProxySelector", "getDefault", "select("}},
	{"http-proxy-prop", []string{"http.proxyHost", "https.proxyHost", "http.nonProxyHosts"}},
	{"proxy-info", []string{"ProxyInfo", "getHost", "getPort"}},
}

// InspectProxy scans classes*.dex for proxy-detection signatures.
func (a *APK) InspectProxy() ProxyInfo {
	return ProxyInfo{Findings: a.scanDEX(proxyTable)}
}
