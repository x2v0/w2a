package apk


type XposedInfo struct {
	Findings []RootFinding `json:"findings,omitempty"`
}

var xposedTable = []rootPattern{
	{"xposed-bridge", []string{"XposedBridge", "de/robv/android/xposed"}},
	{"xposed-helpers", []string{"XposedHelpers", "XposedBridge.log"}},
	{"edxposed", []string{"org.meowcat.edxposed", "EdXposed", "SandHook"}},
}

// InspectXposed scans classes*.dex for Xposed signatures.
func (a *APK) InspectXposed() XposedInfo {
	return XposedInfo{Findings: a.scanDEX(xposedTable)}
}
