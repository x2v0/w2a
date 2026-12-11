package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
)

// cmdDecompile wraps `javajive decompile` (pure-Go Java/DEX decompiler).
// Requires `javajive` in PATH: go install github.com/yaklang/javajive/cmd/javajive@latest
func cmdDecompile(args []string) {
	fs := flag.NewFlagSet("decompile", flag.ExitOnError)
	out := fs.String("o", "", "output directory (default: <apk>.src)")
	strict := fs.Bool("strict", false, "fail fast on DEX/Android errors (javajive --strict)")
	quiet := fs.Bool("q", false, "quiet mode")
	mode := fs.String("mode", "", "class decompilation mode: compatibility|precision")
	budget := fs.String("analysis-budget", "", "per-method analysis updates (0 = default)")
	structured := fs.Bool("structured", false, "for archives: emit sources/, resources/, archives/")
	jadx := fs.Bool("jadx", false, "use jadx (Java, better structure) instead of javajive (pure Go)")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: wta decompile <apk> [-o out] [--strict] [-q]")
		fmt.Fprintln(os.Stderr, "  Wraps `javajive decompile` (pure-Go, no JDK) or `jadx` (Java, better structure, --jadx).")
		fmt.Fprintln(os.Stderr, "  Install: go install github.com/yaklang/javajive/cmd/javajive@latest")
		fs.PrintDefaults()
	}
	// Prescan -o/-strict/-q before Parse (Go flag stops at first positional).
	args, preMode := extractStringFlag(args, "mode")
	args, preBudget := extractStringFlag(args, "analysis-budget")
	args, preStructured := extractBoolFlag(args, "structured")
	args, preOut := extractStringFlag(args, "o")
	args, preStrict := extractBoolFlag(args, "strict")
	args, preQuiet := extractBoolFlag(args, "q")
	args, preJadx := extractBoolFlag(args, "jadx")
	if preOut != "" {
		*out = preOut
	}
	if preStrict {
		*strict = true
	}
	if preQuiet {
		*quiet = true
	}
	if preMode != "" { *mode = preMode }
	if preBudget != "" { *budget = preBudget }
	if preStructured { *structured = true }
	if preJadx {
		*jadx = true
	}
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	input := fs.Arg(0)
	if _, err := os.Stat(input); err != nil {
		die(fmt.Errorf("decompile: %w", err))
	}
	if *jadx {
		if _, err := exec.LookPath("jadx"); err != nil {
			die(fmt.Errorf("jadx not found in PATH (pkg install jadx)"))
		}
		if *out == "" {
			*out = input + ".jadx"
		}
		argv := []string{"-d", *out, "--no-res"}
		if *quiet {
			argv = append(argv, "-q")
		}
		argv = append(argv, input)
		cmd := exec.Command("jadx", argv...)
		cmd.Stdout = os.Stdout
		cmd.Stderr = os.Stderr
		if err := cmd.Run(); err != nil {
			die(fmt.Errorf("jadx: %w", err))
		}
		fmt.Println("decompile: OK (jadx, output:", *out, ")")
		return
	}
	if _, err := exec.LookPath("javajive"); err != nil {
		die(fmt.Errorf("javajive not found in PATH (install: go install github.com/yaklang/javajive/cmd/javajive@latest)"))
	}
	argv := []string{"decompile"}
	if *mode != "" { argv = append(argv, "--mode", *mode) }
	if *budget != "" { argv = append(argv, "--analysis-budget", *budget) }
	if *structured { argv = append(argv, "--structured") }
	if *out != "" {
		argv = append(argv, "-o", *out)
	}
	if *strict {
		argv = append(argv, "--strict")
	}
	if *quiet {
		argv = append(argv, "-q")
	}
	argv = append(argv, input)
	cmd := exec.Command("javajive", argv...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		die(fmt.Errorf("javajive decompile: %w", err))
	}
	// javajive -o works, but Go flag stops at first positional; prescan above
	// fixes "-o after <apk>". Verify output exists.
	if *out == "" {
		*out = input + ".src"
	}
	if _, err := os.Stat(*out); err != nil {
		die(fmt.Errorf("decompile: output %q not found (javajive wrote elsewhere?)", *out))
	}
	fmt.Println("decompile: OK (output:", *out, ")")
}
