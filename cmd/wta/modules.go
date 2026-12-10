package main

import (
	"flag"
	"os"
	"path/filepath"

	"github.com/x2v0/w2a/go/internal/modules"
)

func cmdModules(args []string) {
	fs := flag.NewFlagSet("modules", flag.ExitOnError)
	repo := fs.String("repo", ".", "repository root")
	fs.Parse(args)

	abs, err := filepath.Abs(*repo)
	if err != nil {
		abs = *repo
	}
	os.Exit(modules.ValidateModulesDir(abs))
}
