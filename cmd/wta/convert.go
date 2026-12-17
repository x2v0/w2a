package main

import (
	"archive/zip"
	"bytes"
	"flag"
	"fmt"
	"os"

	"github.com/x2v0/w2a/go/internal/aab"
	"github.com/x2v0/w2a/go/internal/apk"
)

func cmdConvert(args []string) {
	args, aabOn := extractBoolFlag(args, "aab")
	args, apksOn := extractBoolFlag(args, "apks")
	args, outVal, outOn := prescanFlag(args, "o")
	fs := flag.NewFlagSet("convert", flag.ExitOnError)
	aabFlag := fs.Bool("aab", aabOn, "convert APK -> AAB")
	apksFlag := fs.Bool("apks", apksOn, "convert APK -> APK Set (.apks: split by abi/density + empty toc.pb)")
	unsafe := fs.Bool("unsafe", false, "MVP AAB: AXML manifest, resources.arsc (not proto) — not for Play")
	out := fs.String("o", "", "output .aab (default: <apk>.aab)")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: wta convert <apk> --aab [-o out.aab] [--unsafe]\n\n")
		fmt.Fprintf(os.Stderr, "  --aab      convert APK -> AAB (Android App Bundle)\n")
		fmt.Fprintf(os.Stderr, "  --apks     convert APK -> APK Set (.apks: split + toc.pb MVP)\n")
		fmt.Fprintf(os.Stderr, "  --unsafe   MVP: AXML manifest, resources.arsc (not proto). Not for Play.\n")
		fmt.Fprintf(os.Stderr, "  -o <path>  output .aab (default: <apk>.aab)\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	if !*aabFlag && !*apksFlag {
		fs.Usage()
		os.Exit(2)
	}
	if *aabFlag && *apksFlag {
		die(fmt.Errorf("convert: --aab and --apks are mutually exclusive"))
	}
	input := fs.Arg(0)
	outPath := *out
	if outOn && outVal != "" {
		outPath = outVal
	}
	if outPath == "" {
		outPath = input + ".aab"
	}
	if *apksFlag {
		doAPKs(input, outPath)
		return
	}
	if *unsafe {
		if err := aab.BuildAAB(input, outPath); err != nil {
			die(err)
		}
		fmt.Printf("convert: wrote %s (unsafe MVP: AXML manifest, resources.arsc)\n", outPath)
		return
	}
	if err := aab.BuildAABProto(input, outPath); err != nil {
		die(err)
	}
	fmt.Printf("convert: wrote %s (proto manifest + resources.pb)\n", outPath)
}

// doAPKs converts an APK to an APK Set (.apks): split by ABI and density,
// pack all parts into a zip with an empty toc.pb (MVP; bundletool needs a
// real toc.pb protobuf, that is a separate step, f < 1 wrapper over SplitAPK).
func doAPKs(input, outPath string) {
	src, err := os.ReadFile(input)
	if err != nil {
		die(err)
	}
	var parts []apk.SplitPart
	if ps, err := apk.SplitAPK(src, apk.SplitABI); err == nil {
		parts = append(parts, ps...)
	}
	if ps, err := apk.SplitAPK(src, apk.SplitDensity); err == nil {
		parts = append(parts, ps...)
	}
	if ps, err := apk.SplitAPK(src, apk.SplitDex); err == nil {
		parts = append(parts, ps...)
	}
	if len(parts) == 0 {
		die(fmt.Errorf("apks: no split keys found (no lib/, res/<density>/, or classes*.dex)"))
	}

	if outPath == "" {
		outPath = input + ".apks"
	}
	var buf bytes.Buffer
	zw := zip.NewWriter(&buf)
	for _, p := range parts {
		name := "splits/" + p.Suffix + ".apk"
		w, err := zw.Create(name)
		if err != nil {
			die(err)
		}
		if _, err := w.Write(p.Data); err != nil {
			die(err)
		}
	}
	tocW, err := zw.Create("toc.pb")
	if err != nil {
		die(err)
	}
	if _, err := tocW.Write(nil); err != nil {
		die(err)
	}
	if err := zw.Close(); err != nil {
		die(err)
	}
	if err := os.WriteFile(outPath, buf.Bytes(), 0o644); err != nil {
		die(err)
	}
	fmt.Printf("convert: wrote %s (MVP .apks: %d splits, empty toc.pb)\n", outPath, len(parts))
}
