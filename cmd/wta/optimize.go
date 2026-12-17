package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/x2v0/w2a/go/internal/apk"
)

func cmdOptimize(args []string) {
	// Prescan bool flags (Go flag stops at first positional).
	args, zipalignOn := extractBoolFlag(args, "zipalign")
	args, stripOn := extractStringFlag(args, "strip")
	args, splitOn := extractStringFlag(args, "split")
	args, checkOn := extractBoolFlag(args, "check")
	args, page16kOn := extractBoolFlag(args, "16k")
	fs := flag.NewFlagSet("optimize", flag.ExitOnError)
	zipalign := fs.Bool("zipalign", zipalignOn, "rebuild APK with .so/resources.arsc data offsets aligned")
	strip := fs.String("strip", stripOn, "strip .so: debug|android|all (objcopy / termux-elf-cleaner)")
	split := fs.String("split", splitOn, "split APK: abi|density|dex (writes <apk>-<part>.apk)")
	page16k := fs.Bool("16k", page16kOn, "use 16 KB page size (Android 15+); implies --zipalign")
	check := fs.Bool("check", checkOn, "only check alignment (exit 1 if not aligned)")
	out := fs.String("o", "", "output APK (default: overwrite input)")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: wta optimize <apk> [--zipalign] [--16k] [--check] [-o out.apk]\n\n")
		fmt.Fprintf(os.Stderr, "  --zipalign  rebuild zip, .so/resources.arsc aligned (pure Go)\n")
		fmt.Fprintf(os.Stderr, "  --16k       pageSize=16384 (Android 15+, 16 KB pages)\n")
		fmt.Fprintf(os.Stderr, "  --check     only check (Hipp: exit 1 if not aligned)\n")
		fmt.Fprintf(os.Stderr, "  --strip M   strip .so: debug|android|all\n")
		fmt.Fprintf(os.Stderr, "  --split M   split APK: abi|density|dex\n")
		fmt.Fprintf(os.Stderr, "  -o <path>   output APK (default: overwrite input; caller re-signs)\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	input := fs.Arg(0)
	if *split != "" {
		doSplit(input, apk.SplitMode(*split))
		return
	}
	if *strip != "" {
		doStrip(input, *out, apk.StripMode(*strip))
		return
	}
	if *check && !*zipalign {
		doCheck(input, *page16k)
		return
	}
	if !*zipalign {
		fmt.Fprintln(os.Stderr, "wta optimize: nothing to do (use --zipalign, --strip, or --check)")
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

// doStrip strips .so files inside the APK (debug|android|all) and writes the result.
func doStrip(input, out string, mode apk.StripMode) {
	src, err := os.ReadFile(input)
	if err != nil {
		die(err)
	}
	zipArch, err := apk.LoadZip(src)
	if err != nil {
		die(fmt.Errorf("strip: load zip: %w", err))
	}
	count := 0
	for _, e := range zipArch.Entries {
		if !strings.HasPrefix(e.Name, "lib/") || !strings.HasSuffix(e.Name, ".so") {
			continue
		}
		stripped, err := apk.StripELF(e.Data, mode)
		if err != nil {
			fmt.Fprintf(os.Stderr, "strip: %s: %v\n", e.Name, err)
			continue
		}
		zipArch.Replace(e.Name, stripped)
		count++
	}
	if count == 0 {
		fmt.Fprintln(os.Stderr, "strip: no .so files found in lib/")
		os.Exit(1)
	}
	final, err := zipArch.Save()
	if err != nil {
		die(err)
	}
	if out == "" {
		out = input
	}
	if err := os.WriteFile(out, final, 0o644); err != nil {
		die(err)
	}
	fmt.Printf("strip: %s (mode=%s, %d .so files, signature stripped — re-sign with wta sign --v2)\n", out, mode, count)
}

// extractStringFlag removes --name=value / --name value from args; returns remainder and value.
func extractStringFlag(args []string, name string) ([]string, string) {
	var out []string
	val := ""
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--"+name || a == "-"+name {
			if i+1 < len(args) {
				val = args[i+1]
				i++
			}
			continue
		}
		if strings.HasPrefix(a, "--"+name+"=") {
			val = strings.TrimPrefix(a, "--"+name+"=")
			continue
		}
		out = append(out, a)
	}
	return out, val
}

// doSplit splits an APK by ABI/density/DEX and writes <apk>-<part>.apk files.
func doSplit(input string, mode apk.SplitMode) {
	src, err := os.ReadFile(input)
	if err != nil {
		die(err)
	}
	parts, err := apk.SplitAPK(src, mode)
	if err != nil {
		die(fmt.Errorf("split: %w", err))
	}
	base := strings.TrimSuffix(input, ".apk")
	for _, p := range parts {
		out := base + "-" + p.Suffix + ".apk"
		if err := os.WriteFile(out, p.Data, 0o644); err != nil {
			die(err)
		}
		fmt.Printf("split: wrote %s (%d bytes, %s)\n", out, len(p.Data), p.Suffix)
	}
	fmt.Printf("split: %d part(s) from %s (mode=%s)\n", len(parts), input, mode)
}
