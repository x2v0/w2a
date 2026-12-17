package main

import (
	"fmt"
	"strings"

	"github.com/x2v0/w2a/go/internal/apk"
	"gopkg.in/yaml.v3"
)

// initFromAPK reverse-engineers an APK into a starter wta.yaml.
func initFromAPK(apkPath string) (string, error) {
	a, err := apk.LoadAPK(apkPath)
	if err != nil {
		return "", fmt.Errorf("init --from-apk: %w", err)
	}
	m := a.InspectManifest()
	abis := a.InspectAbis()
	pkg := a.Package()
	name := m.Label
	if name == "" || strings.HasPrefix(name, "@0x") {
		name = pkg
	}
	vc := a.VersionCode()
	vn := a.VersionName()
	if vc == 0 {
		vc = 1
	}
	if vn == "" {
		vn = "1.0.0"
	}
	typ := "custom"
	if a.Archive.Has("assets/index.html") && len(abis.Present) == 0 {
		typ = "html"
	}
	app := map[string]any{
		"name": name, "package": pkg,
		"versionCode": vc, "versionName": vn, "engine": "webview",
	}
	doc := map[string]any{"app": app, "type": typ}
	switch typ {
	case "html":
		doc["html"] = map[string]any{"source": ".", "entryFile": "index.html"}
	case "custom":
		c := map[string]any{"manifest": "AndroidManifest.xml", "assets": "assets"}
		if len(abis.Present) > 0 {
			c["jniLibs"] = []string{"libs"}
		}
		if m.MinSdk > 0 {
			c["minApi"] = m.MinSdk
		}
		if m.TargetSdk > 0 {
			c["targetApi"] = m.TargetSdk
		}
		doc["custom"] = c
	}
	doc["output"] = map[string]any{"path": "build/" + pkg + ".apk", "align": 4}
	out, err := yaml.Marshal(doc)
	if err != nil {
		return "", fmt.Errorf("init --from-apk: yaml: %w", err)
	}
	return string(out), nil
}
