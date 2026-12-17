package apk


type FridaInfo struct {
	Findings []RootFinding `json:"findings,omitempty"`
}

var fridaTable = []rootPattern{
	{"frida-server", []string{"frida-server", "frida_server", "linjector"}},
	{"frida-agent", []string{"frida-agent", "gum-js-loop", "gmain"}},
	{"frida-port", []string{"27042", "27043"}},
	{"frida-class", []string{"com/frida", "frida/runtime"}},
}

// InspectFrida scans classes*.dex for Frida signatures.
func (a *APK) InspectFrida() FridaInfo {
	return FridaInfo{Findings: a.scanDEX(fridaTable)}
}
