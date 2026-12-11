package main

import (
	"flag"
	"fmt"
	"os"
	"os/exec"
)

// cmdSerial wraps `javajive serial` (Java ObjectStream <-> JSON).
// Subcommands: tojson | fromjson.
func cmdSerial(args []string) {
	if len(args) < 1 {
		die(fmt.Errorf("serial: subcommand required (tojson | fromjson)"))
	}
	sub := args[0]
	rest := args[1:]
	fs := flag.NewFlagSet("serial "+sub, flag.ExitOnError)
	hexMode := fs.Bool("hex", false, "input/output as hex string")
	out := fs.String("o", "", "output file (fromjson)")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: wta serial %s [flags] <file|->\n", sub)
		fmt.Fprintln(os.Stderr, "  Wraps `javajive serial` (pure Go).")
		fs.PrintDefaults()
	}
	fs.Parse(rest)
	if fs.NArg() < 1 { fs.Usage(); os.Exit(2) }
	input := fs.Arg(0)
	if input != "-" {
		if _, err := os.Stat(input); err != nil { die(fmt.Errorf("serial: %w", err)) }
	}
	if _, err := exec.LookPath("javajive"); err != nil {
		die(fmt.Errorf("javajive not found in PATH (go install github.com/yaklang/javajive/cmd/javajive@latest)"))
	}
	argv := []string{"serial", sub}
	if *hexMode { argv = append(argv, "-hex") }
	if *out != "" { argv = append(argv, "-o", *out) }
	argv = append(argv, input)
	cmd := exec.Command("javajive", argv...)
	cmd.Stdout = os.Stdout
	cmd.Stderr = os.Stderr
	if err := cmd.Run(); err != nil { die(fmt.Errorf("javajive serial %s: %w", sub, err)) }
}
