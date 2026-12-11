package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/x2v0/w2a/go/internal/apk"
)

// cmdModify patches AndroidManifest attributes (debuggable, cleartext).
// WARNING: only for YOUR OWN APKs (debugging, testing). Modifying third-party
// APKs violates ToS and copyright; wta is a tool, not a cracker.
func cmdModify(args []string) {
	fs := flag.NewFlagSet("modify", flag.ExitOnError)
	debuggable := fs.Bool("debuggable", false, "set android:debuggable=\"true\"")
	cleartext := fs.Bool("cleartext", false, "set android:usesCleartextTraffic=\"true\"")
	debuggableOff := fs.Bool("no-debuggable", false, "set android:debuggable=\"false\"")
	perm := fs.String("permission", "", "add|remove <perm> (e.g. add:android.permission.INTERNET)")
	appName := fs.String("app-name", "", "set android:label (resolves string ref)")
	newPkg := fs.String("package", "", "set package name")
	newVC := fs.String("version-code", "", "set versionCode (uint32)")
	newVN := fs.String("version-name", "", "set versionName")
	minSdk := fs.String("min-sdk", "", "set uses-sdk minSdkVersion")
	targetSdk := fs.String("target-sdk", "", "set uses-sdk targetSdkVersion")
	out := fs.String("o", "", "output APK (default: overwrite input)")
	yes := fs.Bool("yes", false, "confirm: only for your own APK")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: wta modify <apk> [--debuggable|--no-debuggable] [--cleartext] [-o out] --yes")
		fmt.Fprintln(os.Stderr, "  WARNING: only for YOUR OWN APK (debugging). Third-party = ToS/copyright violation.")
		fmt.Fprintln(os.Stderr, "  Signature is stripped; re-sign with wta sign --v2.")
		fs.PrintDefaults()
	}
	// Prescan flags (Go flag stops at first positional).
	args, preYes := extractBoolFlag(args, "yes")
	args, preDbg := extractBoolFlag(args, "debuggable")
	args, preDbgOff := extractBoolFlag(args, "no-debuggable")
	args, preClear := extractBoolFlag(args, "cleartext")
	args, preOut := extractStringFlag(args, "o")
	args, prePerm := extractStringFlag(args, "permission")
	args, preAppName := extractStringFlag(args, "app-name")
	args, prePkg := extractStringFlag(args, "package")
	args, preVC := extractStringFlag(args, "version-code")
	args, preVN := extractStringFlag(args, "version-name")
	args, preMin := extractStringFlag(args, "min-sdk")
	args, preTarget := extractStringFlag(args, "target-sdk")
	if preYes { *yes = true }
	if preDbg { *debuggable = true }
	if preDbgOff { *debuggableOff = true }
	if preClear { *cleartext = true }
	if preOut != "" { *out = preOut }
	if prePerm != "" { *perm = prePerm }
	if preAppName != "" { *appName = preAppName }
	if prePkg != "" { *newPkg = prePkg }
	if preVC != "" { *newVC = preVC }
	if preVN != "" { *newVN = preVN }
	if preMin != "" { *minSdk = preMin }
	if preTarget != "" { *targetSdk = preTarget }
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	if !*yes {
		die(fmt.Errorf("modify: refusing without --yes (only for your own APK; third-party modification is a ToS/copyright violation)"))
	}
	if !*debuggable && !*cleartext && !*debuggableOff && *perm == "" && *appName == "" && *newPkg == "" && *newVC == "" && *newVN == "" && *minSdk == "" && *targetSdk == "" {
		fs.Usage()
		os.Exit(2)
	}
	input := fs.Arg(0)
	a, err := apk.LoadAPK(input)
	if err != nil {
		die(err)
	}
	if a.Manifest == nil || a.Manifest.Root == nil {
		die(fmt.Errorf("modify: no manifest"))
	}
	app := a.Manifest.Root.FindChild("application")
	if app == nil {
		die(fmt.Errorf("modify: no <application>"))
	}
	if *debuggable || *debuggableOff {
		val := "true"
		if *debuggableOff {
			val = "false"
		}
		app.SetAttr("debuggable", val)
		fmt.Println("modify: android:debuggable =", val)
	}
	if *cleartext {
		app.SetAttr("usesCleartextTraffic", "true")
		fmt.Println("modify: android:usesCleartextTraffic = true")
	}
	if *newPkg != "" {
		a.SetPackage(*newPkg)
		fmt.Println("modify: package =", *newPkg)
	}
	if *newVC != "" {
		var vc uint32
		if _, err := fmt.Sscanf(*newVC, "%d", &vc); err != nil {
			die(fmt.Errorf("modify: --version-code: %w", err))
		}
		a.SetVersionCode(vc)
		fmt.Println("modify: versionCode =", vc)
	}
	if *newVN != "" {
		a.SetVersionName(*newVN)
		fmt.Println("modify: versionName =", *newVN)
	}
	if *appName != "" {
		if err := a.SetAppName(*appName); err != nil {
			fmt.Fprintf(os.Stderr, "modify: app-name: %v\n", err)
		} else {
			fmt.Println("modify: app-name =", *appName)
		}
	}
	if *perm != "" {
		add := true
		name := *perm
		if len(name) > 4 && name[:4] == "add:" { name = name[4:] } else if len(name) > 7 && name[:7] == "remove:" { name = name[7:]; add = false }
		if add {
			if err := a.AddPermission(name); err != nil {
				fmt.Fprintf(os.Stderr, "modify: permission add: %v\n", err)
			} else { fmt.Println("modify: permission add", name) }
		} else {
			n := a.RemovePermission(name)
			fmt.Println("modify: permission remove", name, "(", n, "removed)")
		}
	}
	if *minSdk != "" {
		sdk := a.Manifest.Root.FindChild("uses-sdk")
		if sdk == nil { die(fmt.Errorf("modify: no <uses-sdk> (create it first)")) }
		sdk.SetAttr("minSdkVersion", *minSdk)
		fmt.Println("modify: minSdkVersion =", *minSdk)
	}
	if *targetSdk != "" {
		sdk := a.Manifest.Root.FindChild("uses-sdk")
		if sdk == nil { die(fmt.Errorf("modify: no <uses-sdk> (create it first)")) }
		sdk.SetAttr("targetSdkVersion", *targetSdk)
		fmt.Println("modify: targetSdkVersion =", *targetSdk)
	}
	a.MarkManifestDirty()
	data, err := a.SaveAPKBytes()
	if err != nil {
		die(err)
	}
	outPath := *out
	if outPath == "" {
		outPath = input
	}
	if err := os.WriteFile(outPath, data, 0o644); err != nil {
		die(err)
	}
	fmt.Printf("modify: wrote %s (signature stripped; re-sign with wta sign --v2)\n", outPath)
}
