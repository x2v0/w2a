package apk

import (
	"fmt"
	"sort"
)

// ListPermissions returns all android:name values of <uses-permission>.
func (a *APK) ListPermissions() []string {
	var out []string
	if a.Manifest == nil || a.Manifest.Root == nil {
		return nil
	}
	for _, child := range a.Manifest.Root.FindChildren("uses-permission") {
		name := child.AttrValue("name")
		if name == "" {
			// Fallback: sometimes attribute is namespace-qualified.
			for i := range child.Attributes {
				if child.Attributes[i].Name == "name" {
					name = child.Attributes[i].ValueStr
					if name == "" {
						name = child.Attributes[i].RawValue
					}
				}
			}
		}
		if name != "" {
			out = append(out, name)
		}
	}
	return out
}

// PermissionsInfo is a classified summary of declared permissions.
type PermissionsInfo struct {
	Total     int      `json:"total"`
	Dangerous []string `json:"dangerous,omitempty"`
	Normal    []string `json:"normal,omitempty"`
	Signature []string `json:"signature,omitempty"`
	Unknown   []string `json:"unknown,omitempty"`
	Findings  []string `json:"findings,omitempty"`
}

// dangerousPerms is the AOSP dangerous-permission set (Android 13/14).
// Reference: frameworks/base/core/res/AndroidManifest.xml, protectionLevel="dangerous".
var dangerousPerms = map[string]bool{
	"android.permission.READ_CALENDAR": true,
	"android.permission.WRITE_CALENDAR": true,
	"android.permission.CAMERA": true,
	"android.permission.READ_CONTACTS": true,
	"android.permission.WRITE_CONTACTS": true,
	"android.permission.GET_ACCOUNTS": true,
	"android.permission.ACCESS_FINE_LOCATION": true,
	"android.permission.ACCESS_COARSE_LOCATION": true,
	"android.permission.ACCESS_BACKGROUND_LOCATION": true,
	"android.permission.RECORD_AUDIO": true,
	"android.permission.READ_PHONE_STATE": true,
	"android.permission.READ_PHONE_NUMBERS": true,
	"android.permission.CALL_PHONE": true,
	"android.permission.READ_CALL_LOG": true,
	"android.permission.WRITE_CALL_LOG": true,
	"android.permission.ADD_VOICEMAIL": true,
	"android.permission.USE_SIP": true,
	"android.permission.PROCESS_OUTGOING_CALLS": true,
	"android.permission.ANSWER_PHONE_CALLS": true,
	"android.permission.READ_SMS": true,
	"android.permission.RECEIVE_SMS": true,
	"android.permission.SEND_SMS": true,
	"android.permission.RECEIVE_MMS": true,
	"android.permission.RECEIVE_WAP_PUSH": true,
	"android.permission.BODY_SENSORS": true,
	"android.permission.ACTIVITY_RECOGNITION": true,
	"android.permission.READ_EXTERNAL_STORAGE": true,
	"android.permission.WRITE_EXTERNAL_STORAGE": true,
	"android.permission.ACCESS_MEDIA_LOCATION": true,
	"android.permission.BLUETOOTH_SCAN": true,
	"android.permission.BLUETOOTH_CONNECT": true,
	"android.permission.BLUETOOTH_ADVERTISE": true,
	"android.permission.POST_NOTIFICATIONS": true,
	"android.permission.NEARBY_WIFI_DEVICES": true,
	"android.permission.UWB_RANGING": true,
}

// InspectPermissions classifies declared <uses-permission> (and -sdk-23) entries.
func (a *APK) InspectPermissions() PermissionsInfo {
	info := PermissionsInfo{}
	if a.Manifest == nil || a.Manifest.Root == nil {
		return info
	}
	seen := map[string]bool{}
	for _, kind := range []string{"uses-permission", "uses-permission-sdk-23"} {
		for _, child := range a.Manifest.Root.FindChildren(kind) {
			name := child.AttrValue("name")
			if name == "" {
				for i := range child.Attributes {
					if child.Attributes[i].Name == "name" {
						name = child.Attributes[i].ValueStr
						if name == "" {
							name = child.Attributes[i].RawValue
						}
					}
				}
			}
			if name == "" || seen[name] {
				continue
			}
			seen[name] = true
			info.Total++
			switch {
			case dangerousPerms[name]:
				info.Dangerous = append(info.Dangerous, name)
			case isSignaturePerm(name):
				info.Signature = append(info.Signature, name)
			case isNormalPerm(name):
				info.Normal = append(info.Normal, name)
			default:
				info.Unknown = append(info.Unknown, name)
			}
		}
	}
	sort.Strings(info.Dangerous)
	sort.Strings(info.Normal)
	sort.Strings(info.Signature)
	sort.Strings(info.Unknown)

	if n := len(info.Dangerous); n > 0 {
		info.Findings = append(info.Findings, "dangerous permissions: "+itoa(n)+" (runtime prompt required)")
	}
	if n := len(info.Signature); n > 0 {
		info.Findings = append(info.Findings, "signature permissions: "+itoa(n)+" (granted only if same cert)")
	}
	return info
}

// isSignaturePerm matches common signature-level permissions.
func isSignaturePerm(name string) bool {
	switch name {
	case "android.permission.BIND_ACCESSIBILITY_SERVICE",
		"android.permission.BIND_DEVICE_ADMIN",
		"android.permission.BIND_NOTIFICATION_LISTENER_SERVICE",
		"android.permission.BIND_VPN_SERVICE",
		"android.permission.BIND_INPUT_METHOD",
		"android.permission.BIND_JOB_SERVICE",
		"android.permission.BIND_WALLPAPER",
		"android.permission.BIND_QUICK_SETTINGS_TILE",
		"android.permission.WRITE_SECURE_SETTINGS",
		"android.permission.INSTALL_PACKAGES",
		"android.permission.DELETE_PACKAGES",
		"android.permission.MANAGE_EXTERNAL_STORAGE",
		"android.permission.REQUEST_INSTALL_PACKAGES",
		"android.permission.SYSTEM_ALERT_WINDOW":
		return true
	}
	return false
}

// isNormalPerm matches common normal-level permissions.
func isNormalPerm(name string) bool {
	switch name {
	case "android.permission.INTERNET",
		"android.permission.ACCESS_NETWORK_STATE",
		"android.permission.ACCESS_WIFI_STATE",
		"android.permission.CHANGE_WIFI_STATE",
		"android.permission.CHANGE_NETWORK_STATE",
		"android.permission.WAKE_LOCK",
		"android.permission.VIBRATE",
		"android.permission.FOREGROUND_SERVICE",
		"android.permission.RECEIVE_BOOT_COMPLETED",
		"android.permission.SET_WALLPAPER",
		"android.permission.NFC",
		"android.permission.BLUETOOTH",
		"android.permission.BLUETOOTH_ADMIN",
		"android.permission.EXPAND_STATUS_BAR",
		"android.permission.MODIFY_AUDIO_SETTINGS",
		"android.permission.READ_SYNC_SETTINGS",
		"android.permission.WRITE_SYNC_SETTINGS":
		return true
	}
	return false
}

// AddPermission appends a new <uses-permission android:name="..."/> node.
// Idempotent — returns error if already present.
func (a *APK) AddPermission(name string) error {
	if name == "" {
		return fmt.Errorf("apk: empty permission name")
	}
	if a.Manifest == nil || a.Manifest.Root == nil {
		return fmt.Errorf("apk: no manifest")
	}
	for _, existing := range a.ListPermissions() {
		if existing == name {
			return fmt.Errorf("apk: permission already present: %s", name)
		}
	}
	node := &AXMLNode{
		Name: "uses-permission",
		Attributes: []AXMLAttribute{
			{
				Name:      "name",
				Namespace: "http://schemas.android.com/apk/res/android",
				ValueType: TypeString,
				RawValue:  name,
				ValueStr:  name,
			},
		},
		Parent: a.Manifest.Root,
	}
	a.Manifest.Root.Children = append(a.Manifest.Root.Children, node)
	a.MarkManifestDirty()
	return nil
}

// RemovePermission deletes all <uses-permission> entries with the given name.
// Returns number removed.
func (a *APK) RemovePermission(name string) int {
	if a.Manifest == nil || a.Manifest.Root == nil {
		return 0
	}
	var kept []*AXMLNode
	removed := 0
	for _, child := range a.Manifest.Root.Children {
		if child.Name == "uses-permission" && child.AttrValue("name") == name {
			removed++
			continue
		}
		kept = append(kept, child)
	}
	a.Manifest.Root.Children = kept
	if removed > 0 {
	}
	return removed
}
