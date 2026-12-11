package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
)

// cmdDex2Jar wraps `javajive dex2jar` (pure-Go DEX -> JAR).
func cmdDex2Jar(args []string) {
	fs := flag.NewFlagSet("dex2jar", flag.ExitOnError)
	out := fs.String("o", "", "output JAR path (required)")
	strict := fs.Bool("strict", false, "fail fast on any unsupported DEX method/class")
	quiet := fs.Bool("q", false, "quiet mode")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: wta dex2jar <apk> -o out.jar [--strict] [-q]")
		fmt.Fprintln(os.Stderr, "  Wraps `javajive dex2jar` (pure Go, no JDK).")
		fs.PrintDefaults()
	}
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
		die(fmt.Errorf("dex2jar: %w", err))
	}
	if *out == "" {
		die(fmt.Errorf("dex2jar: -o <out.jar> is required"))
	}
	if _, err := exec.LookPath("javajive"); err != nil {
		die(fmt.Errorf("javajive not found in PATH (install: go install github.com/yaklang/javajive/cmd/javajive@latest)"))
	}
	argv := []string{"dex2jar", "-o", *out}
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
		die(fmt.Errorf("javajive dex2jar: %w", err))
	}
	if _, err := os.Stat(*out); err != nil {
		die(fmt.Errorf("dex2jar: output %q not found", *out))
	}
	fmt.Println("dex2jar: OK (output:", *out, ")")
}
