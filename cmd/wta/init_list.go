package main

import "fmt"

// initTemplate is one entry in `wta init --list`.
type initTemplate struct {
	Name  string
	Notes string
}

var initTemplates = []initTemplate{
	{"web", "WebView wrapper for a URL"},
	{"html", "local HTML bundle"},
	{"frontend", "SPA / static build"},
	{"go", "cross-compiled to .so"},
	{"gallery", "image grid"},
	{"image", "single image viewer"},
	{"video", "video player"},
	{"multiweb", "tabbed multi-site"},
	{"custom", "Java + jniLibs (no gradle)"},
	{"nodejs", "nodejs-mobile runtime"},
	{"python", "stub — not implemented"},
}

func printInitList() {
	fmt.Println("Available templates for wta init -type <name> (or --template <name>):")
	fmt.Println()
	for _, t := range initTemplates {
		fmt.Printf("    %-12s  %s\n", t.Name, t.Notes)
	}
	fmt.Println()
	fmt.Println("Builtin templates (--template builtin:<name> on build):")
	fmt.Println("    minimal       Java WebView shell (~29 KB, 0 Kotlin, 0 Compose)")
	fmt.Println("    webview       same as minimal")
	fmt.Println("    headless      (WIP) pure Go NativeActivity — not yet implemented")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println(`  wta init -type web -name "My App" -package com.me.app > wta.yaml`)
	fmt.Println(`  wta init -type html -name "My HTML"`)
	fmt.Println(`  wta init --template nodejs -name "My Node"`)
}
