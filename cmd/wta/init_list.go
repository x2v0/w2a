package main

import "fmt"

// initTemplate is one entry in `wta init --list`.
// Kind: "yaml" = config-only (no scaffold), "scaffold" = also writes ./html-project/.
type initTemplate struct {
	Name  string
	Kind  string
	Notes string
}

var initTemplates = []initTemplate{
	// YAML-only types (no scaffold files written)
	{"web", "yaml", "WebView wrapper for a URL"},
	{"html", "yaml", "local HTML bundle (add -with-debug to scaffold html-project/)"},
	{"frontend", "yaml", "SPA / static build"},
	{"go", "yaml", "cross-compiled to .so"},
	{"gallery", "yaml", "image grid"},
	{"image", "yaml", "single image viewer"},
	{"video", "yaml", "video player"},
	{"multiweb", "yaml", "tabbed multi-site"},
	{"custom", "yaml", "Java + jniLibs (no gradle)"},
	{"nodejs", "yaml", "nodejs-mobile runtime"},
	{"python", "yaml", "stub — not implemented"},

	// Scaffold templates (also write ./html-project/)
	{"chat", "scaffold", "OpenAI-compatible chat UI"},
	{"notes", "scaffold", "Markdown notes app"},
	{"dashboard", "scaffold", "API dashboard (fetch + table)"},
	{"rss", "scaffold", "RSS/Atom reader (via allorigins proxy)"},
	{"reader", "scaffold", "MD/HTML/TXT/PDF reader"},
}

func printInitList() {
	fmt.Println("Available templates for wta init -type <name> (or --template <name>):")
	fmt.Println()
	fmt.Println("  YAML types:")
	for _, t := range initTemplates {
		if t.Kind == "yaml" {
			fmt.Printf("    %-12s  %s\n", t.Name, t.Notes)
		}
	}
	fmt.Println()
	fmt.Println("  Scaffold templates (write ./html-project/):")
	for _, t := range initTemplates {
		if t.Kind == "scaffold" {
			fmt.Printf("    %-12s  %s\n", t.Name, t.Notes)
		}
	}
	fmt.Println()
	fmt.Println("Builtin templates (--template builtin:<name> on build):")
	fmt.Println("    minimal       Java WebView shell (~29 KB, 0 Kotlin, 0 Compose)")
	fmt.Println("    webview       same as minimal")
	fmt.Println("    headless      (WIP) pure Go NativeActivity — not yet implemented")
	fmt.Println()
	fmt.Println("Examples:")
	fmt.Println(`  wta init -type web -name "My App" -package com.me.app > wta.yaml`)
	fmt.Println(`  wta init -type chat -name "My Chat"`)
	fmt.Println(`  wta init --template dashboard -name "API"`)
}
