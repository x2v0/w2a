package apk


type EmulatorInfo struct {
	Findings []RootFinding `json:"findings,omitempty"`
}

var emulatorTable = []rootPattern{
	{"fingerprint", []string{"generic/sdk", "generic_x86", "google_sdk"}},
	{"goldfish", []string{"goldfish", "ranchu"}},
	{"build-hw", []string{"Build.HARDWARE", "Build.PRODUCT", "Build.MODEL"}},
	{"qemu", []string{"qemu", "QEMU"}},
}

// InspectEmulator scans classes*.dex for emulator signatures.
func (a *APK) InspectEmulator() EmulatorInfo {
	return EmulatorInfo{Findings: a.scanDEX(emulatorTable)}
}
