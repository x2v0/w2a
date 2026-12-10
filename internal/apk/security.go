package apk

// InspectSecurity returns a security summary for a loaded APK.
// Mirrors the checks from AOSP ApkVerifier and Google Play target-SDK rules.
type SecurityInfo struct {
	Debuggable            bool                `json:"debuggable"`
	UsesCleartextTraffic  bool                `json:"usesCleartextTraffic"`
	AllowBackup           bool                `json:"allowBackup"`
	BackupAgent           string              `json:"backupAgent,omitempty"`
	FullBackupContent     string              `json:"fullBackupContent,omitempty"`
	NetworkSecurityConfig string              `json:"networkSecurityConfig,omitempty"`
	ExportedComponents    []ExportedComponent `json:"exportedComponents,omitempty"`
	LowTargetSdk          bool                `json:"lowTargetSdk"`
	LowMinSdk             bool                `json:"lowMinSdk"`
	Findings              []string            `json:"findings,omitempty"`
}

// ExportedComponent is one activity/service/receiver/provider with android:exported="true".
type ExportedComponent struct {
	Kind string `json:"kind"`
	Name string `json:"name"`
}

// InspectSecurity reads <application> attributes and counts exported components.
func (a *APK) InspectSecurity() SecurityInfo {
	info := SecurityInfo{}
	if a.Manifest == nil || a.Manifest.Root == nil {
		return info
	}
	root := a.Manifest.Root
	app := root.FindChild("application")
	if app == nil {
		return info
	}

	info.Debuggable = boolAttr(app, "debuggable")
	info.UsesCleartextTraffic = boolAttr(app, "usesCleartextTraffic")
	// Android default: allowBackup = true (if the attribute is absent).
	if attr := app.Attr("allowBackup"); attr != nil {
		info.AllowBackup = boolAttr(app, "allowBackup")
	} else {
		info.AllowBackup = true
	}
	info.BackupAgent = app.AttrValue("backupAgent")
	info.FullBackupContent = app.AttrValue("fullBackupContent")
	info.NetworkSecurityConfig = app.AttrValue("networkSecurityConfig")

	for _, kind := range []string{"activity", "service", "receiver", "provider"} {
		for _, c := range app.FindChildren(kind) {
			if !boolAttr(c, "exported") {
				continue
			}
			name := c.AttrValue("name")
			info.ExportedComponents = append(info.ExportedComponents, ExportedComponent{Kind: kind, Name: name})
		}
	}

	if sdk := root.FindChild("uses-sdk"); sdk != nil {
		if target := intAttr(sdk, "targetSdkVersion"); target > 0 && target < 33 {
			info.LowTargetSdk = true
		}
		if min := intAttr(sdk, "minSdkVersion"); min > 0 && min < 21 {
			info.LowMinSdk = true
		}
	}

	// Findings: human-readable summary.
	if info.Debuggable {
		info.Findings = append(info.Findings, "debuggable: true (release APKs must be non-debuggable)")
	}
	if info.UsesCleartextTraffic {
		info.Findings = append(info.Findings, "usesCleartextTraffic: true (HTTP allowed)")
	}
	if info.AllowBackup {
		info.Findings = append(info.Findings, "allowBackup: true (default; use android:allowBackup=\"false\" for secrets)")
	}
	if info.LowTargetSdk {
		info.Findings = append(info.Findings, "targetSdk < 33 (Google Play requirement since 2023-08)")
	}
	if info.LowMinSdk {
		info.Findings = append(info.Findings, "minSdk < 21 (Android 5.0 Lollipop)")
	}
	if n := len(info.ExportedComponents); n > 0 {
		info.Findings = append(info.Findings, "exported components: "+itoa(n))
	}
	return info
}

func itoa(n int) string {
	if n == 0 {
		return "0"
	}
	neg := n < 0
	if neg {
		n = -n
	}
	var b [20]byte
	i := len(b)
	for n > 0 {
		i--
		b[i] = byte('0' + n%10)
		n /= 10
	}
	if neg {
		i--
		b[i] = '-'
	}
	return string(b[i:])
}
