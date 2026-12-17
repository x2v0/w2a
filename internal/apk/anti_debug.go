package apk


type AntiDebugInfo struct {
	Findings []RootFinding `json:"findings,omitempty"`
}

var antiDebugTable = []rootPattern{
	{"isDebuggerConnected", []string{"isDebuggerConnected", "Debug.isDebuggerConnected"}},
	{"ptrace", []string{"ptrace", "PTRACE_TRACEME"}},
	{"tracerpid", []string{"/proc/self/status", "TracerPid"}},
	{"wait-for-debugger", []string{"waitForDebugger", "android.os.Debug.waitForDebugger"}},
}

// InspectAntiDebug scans classes*.dex for anti-debug signatures.
func (a *APK) InspectAntiDebug() AntiDebugInfo {
	return AntiDebugInfo{Findings: a.scanDEX(antiDebugTable)}
}
