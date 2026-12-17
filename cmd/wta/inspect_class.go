package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
)

// cmdInspectClass wraps `javajive classinfo` (read .class metadata).
func cmdInspectClass(args []string) {
	fs := flag.NewFlagSet("inspect-class", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: wta inspect-class <file.class>")
		fmt.Fprintln(os.Stderr, "  Wraps `javajive classinfo` (pure Go).")
	}
	fs.Parse(args)
	if fs.NArg() < 1 { fs.Usage(); os.Exit(2) }
	input := fs.Arg(0)
	if _, err := os.Stat(input); err != nil { die(fmt.Errorf("inspect-class: %w", err)) }
	if _, err := exec.LookPath("javajive"); err != nil {
		die(fmt.Errorf("javajive not found in PATH (go install github.com/yaklang/javajive/cmd/javajive@latest)"))
	}
	cmd := exec.Command("javajive", "classinfo", input)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil { die(fmt.Errorf("javajive classinfo: %w", err)) }
}
