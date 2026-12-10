package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/x2v0/w2a/go/internal/apk"
)

func cmdOptimize(args []string) {
	// Prescan bool flags (Go flag stops at first positional).
	args, zipalignOn := extractBoolFlag(args, "zipalign")
	args, checkOn := extractBoolFlag(args, "check")
	args, page16kOn := extractBoolFlag(args, "16k")
	fs := flag.NewFlagSet("optimize", flag.ExitOnError)
	zipalign := fs.Bool("zipalign", zipalignOn, "rebuild APK with .so/resources.arsc data offsets aligned")
	page16k := fs.Bool("16k", page16kOn, "use 16 KB page size (Android 15+); implies --zipalign")
	check := fs.Bool("check", checkOn, "only check alignment (exit 1 if not aligned)")
	out := fs.String("o", "", "output APK (default: overwrite input)")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: wta optimize <apk> [--zipalign] [--16k] [--check] [-o out.apk]\n\n")
		fmt.Fprintf(os.Stderr, "  --zipalign  rebuild zip, .so/resources.arsc aligned (pure Go)\n")
		fmt.Fprintf(os.Stderr, "  --16k       pageSize=16384 (Android 15+, 16 KB pages)\n")
		fmt.Fprintf(os.Stderr, "  --check     only check (Hipp: exit 1 if not aligned)\n")
		fmt.Fprintf(os.Stderr, "  -o <path>   output APK (default: overwrite input; caller re-signs)\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	input := fs.Arg(0)
	if *check && !*zipalign {
		doCheck(input, *page16k)
		return
	}
	if !*zipalign {
		fmt.Fprintln(os.Stderr, "wta optimize: nothing to do (use --zipalign or --check)")
		os.Exit(2)
	}
	doZipalign(input, *out, *page16k)
}

func doCheck(input string, page16k bool) {
	src, err := os.ReadFile(input)
	if err != nil {
		die(err)
	}
	pageSize := 4
	if page16k {
		pageSize = 16384
	}
	info, err := apk.InspectAlignmentOffset(src, pageSize)
	if err != nil {
		die(err)
	}
	if info.OK {
		fmt.Printf("zipalign: OK (pageSize=%d, %d entries)\n", pageSize, len(info.Entries))
		return
	}
	fmt.Fprintf(os.Stderr, "zipalign: NOT aligned (pageSize=%d)\n", pageSize)
	for _, n := range info.Bad {
		fmt.Fprintf(os.Stderr, "  %s  offset=%d (must be multiple of %d)\n", n, info.Entries[n], pageSize)
	}
	os.Exit(1)
}

func doZipalign(input, out string, page16k bool) {
	pageSize := 4
	if page16k {
		pageSize = 16384
	}
	src, err := os.ReadFile(input)
	if err != nil {
		die(err)
	}
	aligned, err := apk.Zipalign(src, pageSize)
	if err != nil {
		die(err)
	}
	if out == "" {
		out = input
	}
	if err := os.WriteFile(out, aligned, 0o644); err != nil {
		die(err)
	}
	info, err := apk.InspectAlignmentOffset(aligned, pageSize)
	if err != nil {
		die(err)
	}
	if !info.OK {
		fmt.Fprintf(os.Stderr, "zipalign: post-check failed (%d bad entries)\n", len(info.Bad))
		for _, n := range info.Bad {
			fmt.Fprintf(os.Stderr, "  %s\n", n)
		}
		os.Exit(1)
	}
	fmt.Printf("zipalign: wrote %s (pageSize=%d, %d entries, signature stripped — re-sign with wta-signapk --v2)\n",
		out, pageSize, len(info.Entries))
}
