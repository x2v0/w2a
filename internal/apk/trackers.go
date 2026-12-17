package apk

import (
	"archive/zip"
	"bytes"
	"io"
	"strings"
)

// TrackerFinding is one analytics/ads SDK detected in the APK DEX.
type TrackerFinding struct {
	SDK      string `json:"sdk"`
	Category string `json:"category"` // analytics | ads | crash | push | attribution
	Evidence string `json:"evidence"` // matched signature, not raw bytes
}

// TrackersInfo is the summary of a tracker scan.
type TrackersInfo struct {
	Findings []TrackerFinding `json:"findings,omitempty"`
}

type trackerPattern struct {
	SDK      string
	Category string
	Needles  []string // matched as raw bytes in classes*.dex
}

// trackerTable lists well-known SDKs by their Java package / class names.
// DEX stores class names as raw UTF-8, so a byte search is enough.
var trackerTable = []trackerPattern{
	{"Firebase", "analytics", []string{"com/google/firebase/FirebaseApp", "com/google/firebase/analytics"}},
	{"Google Analytics", "analytics", []string{"com/google/android/gms/analytics", "com/google/analytics/tracking"}},
	{"AdMob", "ads", []string{"com/google/android/gms/ads/", "com/google/ads/AdRequest"}},
	{"Facebook Audience Network", "ads", []string{"com/facebook/ads/", "com/facebook/ads/Ad"}},
	{"Facebook SDK", "analytics", []string{"com/facebook/appevents", "com/facebook/FacebookSdk"}},
	{"Yandex AppMetrica", "analytics", []string{"com/yandex/metrica/", "io/appmetrica/analytics"}},
	{"Yandex Mobile Ads", "ads", []string{"com/yandex/mobile/ads/", "com/yandex/ads/mobileads"}},
	{"AppsFlyer", "attribution", []string{"com/appsflyer/", "com/appsflyer/AppsFlyerConversionListener"}},
	{"Adjust", "attribution", []string{"com/adjust/sdk/", "com/adjust/sdk/Adjust"}},
	{"Amplitude", "analytics", []string{"com/amplitude/api/", "com/amplitude/Amplitude"}},
	{"Sentry", "crash", []string{"io/sentry/", "io/sentry/Sentry"}},
	{"Crashlytics", "crash", []string{"com/crashlytics/android/", "com/google/firebase/crashlytics"}},
	{"Unity Ads", "ads", []string{"com/unity3d/ads/", "com/unity3d/services"}},
	{"AppLovin", "ads", []string{"com/applovin/", "com/applovin/sdk/AppLovinSdk"}},
	{"OneSignal", "push", []string{"com/onesignal/", "com/onesignal/OneSignal"}},
	{"Branch", "attribution", []string{"io/branch/referral/", "io/branch/Branch"}},
	{"Mixpanel", "analytics", []string{"com/mixpanel/android/", "com/mixpanel/android/mpmetrics"}},
	{"Segment", "analytics", []string{"com/segment/analytics/", "com/segment/analytics/Analytics"}},
}

// InspectTrackers scans classes*.dex for known SDK signatures.
// zr is the open APK zip; each classes*.dex is read (capped at 16 MiB)
// and searched for each needle as raw bytes.
func InspectTrackers(zr *zip.Reader) TrackersInfo {
	info := TrackersInfo{}
	if zr == nil {
		return info
	}
	seen := map[string]bool{}
	for _, f := range zr.File {
		base := f.Name
		if idx := strings.LastIndex(base, "/"); idx >= 0 {
			base = base[idx+1:]
		}
		if !strings.HasPrefix(base, "classes") || !strings.HasSuffix(base, ".dex") {
			continue
		}
		rc, err := f.Open()
		if err != nil {
			continue
		}
		data, err := io.ReadAll(io.LimitReader(rc, 16<<20))
		rc.Close()
		if err != nil {
			continue
		}
		for _, p := range trackerTable {
			if seen[p.SDK] {
				continue
			}
			for _, n := range p.Needles {
				if bytes.Contains(data, []byte(n)) {
					info.Findings = append(info.Findings, TrackerFinding{
						SDK: p.SDK, Category: p.Category, Evidence: n,
					})
					seen[p.SDK] = true
					break
				}
			}
		}
	}
	return info
}
