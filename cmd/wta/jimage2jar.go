package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
)

// cmdJImage2Jar wraps `javajive jimage2jar` (JDK 9+ lib/modules -> JAR).
func cmdJImage2Jar(args []string) {
	fs := flag.NewFlagSet("jimage2jar", flag.ExitOnError)
	out := fs.String("o", "", "output JAR path (required)")
	quiet := fs.Bool("q", false, "quiet mode")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: wta jimage2jar <lib/modules|input.jimage> -o out.jar [-q]")
		fmt.Fprintln(os.Stderr, "  Wraps `javajive jimage2jar` (pure Go).")
		fs.PrintDefaults()
	}
	args, preOut := extractStringFlag(args, "o")
	args, preQuiet := extractBoolFlag(args, "q")
	if preOut != "" { *out = preOut }
	if preQuiet { *quiet = true }
	fs.Parse(args)
	if fs.NArg() < 1 { fs.Usage(); os.Exit(2) }
	input := fs.Arg(0)
	if _, err := os.Stat(input); err != nil { die(fmt.Errorf("jimage2jar: %w", err)) }
	if *out == "" { die(fmt.Errorf("jimage2jar: -o <out.jar> is required")) }
	if _, err := exec.LookPath("javajive"); err != nil {
		die(fmt.Errorf("javajive not found in PATH (go install github.com/yaklang/javajive/cmd/javajive@latest)"))
	}
	argv := []string{"jimage2jar", "-o", *out}
	if *quiet { argv = append(argv, "-q") }
	argv = append(argv, input)
	cmd := exec.Command("javajive", argv...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil { die(fmt.Errorf("javajive jimage2jar: %w", err)) }
	if _, err := os.Stat(*out); err != nil { die(fmt.Errorf("jimage2jar: output %q not found", *out)) }
	fmt.Println("jimage2jar: OK (output:", *out, ")")
}
