package main

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// builtinTemplates maps "builtin:<name>" to a relative path inside the
// repo (resolved against the wta binary's directory chain).
//
// Resolution order:
//   1. $WTA_ROOT/<rel>           (if env set)
//   2. <exe-dir>/<rel>           (bin/wta -> ../<rel>)
//   3. <exe-dir>/../<rel>
//   4. <exe-dir>/../../<rel>
//
// "builtin:minimal" and "builtin:webview" both resolve to the Java
// WebView shell (shells/go-webview/shell_webview.apk, ~29 KB, 0 Kotlin).
var builtinTemplates = map[string]string{
	"minimal":  "shells/go-webview/shell_webview.apk",
	"webview":  "shells/go-webview/shell_webview.apk",
	"headless": "", // not yet (shells/go-headless WIP)
}

// resolveBuiltinTemplate turns "builtin:<name>" into an absolute path.
// Returns ("", nil) if name does not start with "builtin:".
func resolveBuiltinTemplate(spec string) (string, error) {
	if !strings.HasPrefix(spec, "builtin:") {
		return "", nil
	}
	name := strings.TrimPrefix(spec, "builtin:")
	rel, ok := builtinTemplates[name]
	if !ok {
		return "", fmt.Errorf("unknown builtin template %q (try: minimal, webview)", name)
	}
	if rel == "" {
		return "", fmt.Errorf("builtin %q not yet implemented", name)
	}

	// Candidate roots.
	var roots []string
	if r := os.Getenv("WTA_ROOT"); r != "" {
		roots = append(roots, r)
	}
	if exe, err := os.Executable(); err == nil {
		if real, err := filepath.EvalSymlinks(exe); err == nil {
			exe = real
		}
		dir := filepath.Dir(exe)
		roots = append(roots, dir, filepath.Dir(dir), filepath.Dir(filepath.Dir(dir)))
	}

	for _, root := range roots {
		p := filepath.Join(root, rel)
		if _, err := os.Stat(p); err == nil {
			return p, nil
		}
	}
	return "", fmt.Errorf("builtin %q not found (looked in %v); set WTA_ROOT", name, roots)
}
