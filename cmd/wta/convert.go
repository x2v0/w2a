package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/x2v0/w2a/go/internal/aab"
)

func cmdConvert(args []string) {
	args, aabOn := extractBoolFlag(args, "aab")
	args, outVal, outOn := prescanFlag(args, "o")
	fs := flag.NewFlagSet("convert", flag.ExitOnError)
	aabFlag := fs.Bool("aab", aabOn, "convert APK -> AAB")
	unsafe := fs.Bool("unsafe", false, "MVP AAB: AXML manifest, resources.arsc (not proto) — not for Play")
	out := fs.String("o", "", "output .aab (default: <apk>.aab)")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: wta convert <apk> --aab [-o out.aab] [--unsafe]\n\n")
		fmt.Fprintf(os.Stderr, "  --aab      convert APK -> AAB (Android App Bundle)\n")
		fmt.Fprintf(os.Stderr, "  --unsafe   MVP: AXML manifest, resources.arsc (not proto). Not for Play.\n")
		fmt.Fprintf(os.Stderr, "  -o <path>  output .aab (default: <apk>.aab)\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	if !*aabFlag {
		fs.Usage()
		os.Exit(2)
	}
	input := fs.Arg(0)
	outPath := *out
	if outOn && outVal != "" {
		outPath = outVal
	}
	if outPath == "" {
		outPath = input + ".aab"
	}
	if *unsafe {
		if err := aab.BuildAAB(input, outPath); err != nil {
			die(err)
		}
		fmt.Printf("convert: wrote %s (unsafe MVP: AXML manifest, resources.arsc)\n", outPath)
		return
	}
	if err := aab.BuildAABProtoManifest(input, outPath); err != nil {
		die(err)
	}
	fmt.Printf("convert: wrote %s (proto manifest, resources.arsc — session 3 pending)\n", outPath)
}
