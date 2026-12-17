package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"sort"

	"github.com/x2v0/w2a/go/internal/apk"
)

func cmdStrings(args []string) {
	fs := flag.NewFlagSet("strings", flag.ExitOnError)
	asJSON := fs.Bool("json", false, "JSON output")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: wta strings <apk> [--json]\n\n")
		fmt.Fprintf(os.Stderr, "Prints the decoded strings.xml (string resources, default config).\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	path := fs.Arg(0)
	a, err := apk.LoadAPK(path)
	if err != nil {
		die(err)
	}
	m, err := a.ListStringResources()
	if err != nil {
		die(err)
	}

	if *asJSON {
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(m)
		return
	}

	keys := make([]string, 0, len(m))
	for k := range m {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	fmt.Println(`<?xml version="1.0" encoding="utf-8"?>`)
	fmt.Println("<resources>")
	for _, k := range keys {
		fmt.Printf("  <string name=%q>%s</string>\n", k, xmlEscape(m[k]))
	}
	fmt.Println("</resources>")
}

func xmlEscape(s string) string {
	var b []byte
	for i := 0; i < len(s); i++ {
		switch s[i] {
		case '&':
			b = append(b, "&amp;"...)
		case '<':
			b = append(b, "&lt;"...)
		case '>':
			b = append(b, "&gt;"...)
		case '"':
			b = append(b, "&quot;"...)
		default:
			b = append(b, s[i])
		}
	}
	return string(b)
}
