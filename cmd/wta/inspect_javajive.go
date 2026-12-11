package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
)

// cmdInspectJavajive wraps `javajive inspect --format json` (read-only analysis).
func cmdInspectJavajive(args []string) {
	fs := flag.NewFlagSet("inspect-javajive", flag.ExitOnError)
	noDisasm := fs.Bool("no-disasm", false, "skip per-instruction DEX disassembly")
	quiet := fs.Bool("q", false, "quiet mode")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: wta inspect-javajive <apk> [--no-disasm] [-q]")
		fmt.Fprintln(os.Stderr, "  Wraps `javajive inspect --format json` (read-only, pure Go).")
		fs.PrintDefaults()
	}
	args, preNoDisasm := extractBoolFlag(args, "no-disasm")
	args, preQuiet := extractBoolFlag(args, "q")
	if preNoDisasm {
		*noDisasm = true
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
		die(fmt.Errorf("inspect-javajive: %w", err))
	}
	if _, err := exec.LookPath("javajive"); err != nil {
		die(fmt.Errorf("javajive not found in PATH (install: go install github.com/yaklang/javajive/cmd/javajive@latest)"))
	}
	argv := []string{"inspect", input, "--format", "json"}
	if *noDisasm {
		argv = append(argv, "--disassembly=false")
	}
	if *quiet {
		argv = append(argv, "-q")
	}
	cmd := exec.Command("javajive", argv...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil {
		die(fmt.Errorf("javajive inspect: %w", err))
	}
}
