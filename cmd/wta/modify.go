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
	if preYes { *yes = true }
	if preDbg { *debuggable = true }
	if preDbgOff { *debuggableOff = true }
	if preClear { *cleartext = true }
	if preOut != "" { *out = preOut }
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	if !*yes {
		die(fmt.Errorf("modify: refusing without --yes (only for your own APK; third-party modification is a ToS/copyright violation)"))
	}
	if !*debuggable && !*cleartext && !*debuggableOff {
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
