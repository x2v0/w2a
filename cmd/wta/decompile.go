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
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: wta decompile <apk> [-o out] [--strict] [-q]")
		fmt.Fprintln(os.Stderr, "  Wraps `javajive decompile` (pure-Go, no JDK).")
		fmt.Fprintln(os.Stderr, "  Install: go install github.com/yaklang/javajive/cmd/javajive@latest")
		fs.PrintDefaults()
	}
	// Prescan -o/-strict/-q before Parse (Go flag stops at first positional).
	args, preOut := extractStringFlag(args, "o")
	args, preStrict := extractBoolFlag(args, "strict")
	args, preQuiet := extractBoolFlag(args, "q")
	if preOut != "" {
		*out = preOut
	}
	if preStrict {
		*strict = true
	}
	if preQuiet {
		*quiet = true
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
	if _, err := exec.LookPath("javajive"); err != nil {
		die(fmt.Errorf("javajive not found in PATH (install: go install github.com/yaklang/javajive/cmd/javajive@latest)"))
	}
	argv := []string{"decompile"}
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
