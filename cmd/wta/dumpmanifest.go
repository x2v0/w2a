package main

import (
	"flag"
	"fmt"
	"os"

	"github.com/x2v0/w2a/go/internal/apk"
)

func cmdDumpManifest(args []string) {
	fs := flag.NewFlagSet("dump-manifest", flag.ExitOnError)
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: wta dump-manifest <apk>\n\n")
		fmt.Fprintf(os.Stderr, "Prints the decoded AndroidManifest.xml as readable XML.\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	path := fs.Arg(0)
	a, err := apk.LoadAPK(path)
	if err != nil {
		die(err)
	}
	out := apk.WriteTextXML(a.Manifest)
	if out == nil {
		die(fmt.Errorf("dump-manifest: nil manifest"))
	}
	os.Stdout.Write(out)
}
