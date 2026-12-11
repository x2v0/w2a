package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"github.com/x2v0/w2a/go/internal/build"
	"github.com/x2v0/w2a/go/internal/config"
)

// cmdServe starts a stateless HTTP API: POST /build {config: <yaml>} -> APK bytes.
func cmdServe(args []string) {
	fs := flag.NewFlagSet("serve", flag.ExitOnError)
	addr := fs.String("addr", "127.0.0.1:8080", "listen address")
	token := fs.String("token", "", "bearer token (empty = no auth, local-only)")
	workDir := fs.String("work", "", "work dir (default: $TMPDIR)")
	noSign := fs.Bool("no-sign", true, "force unsigned APKs (default: true in serve; set -no-sign=false to sign)")
	signFlag := fs.Bool("sign", false, "force signing")
	fs.Usage = func() {
		fmt.Fprintln(os.Stderr, "Usage: wta serve [-addr 127.0.0.1:8080] [-token <secret>] [-work <dir>]")
		fmt.Fprintln(os.Stderr, "  POST /build  {\"config\": \"<wta.yaml>\"} -> APK bytes")
		fmt.Fprintln(os.Stderr, "  GET  /healthz -> {\"ok\": true}")
		fmt.Fprintln(os.Stderr, "  -no-sign=false / -sign: enable signing (default: unsigned in serve)")
		fs.PrintDefaults()
	}
	fs.Parse(args)

	if *workDir == "" {
		*workDir = os.Getenv("TMPDIR")
		if *workDir == "" {
			*workDir = os.TempDir()
		}
	}
	if err := os.MkdirAll(*workDir, 0o755); err != nil {
		die(fmt.Errorf("serve: workdir: %w", err))
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprintln(w, `{"ok":true}`)
	})
	mux.HandleFunc("/build", func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		if *token != "" && r.Header.Get("Authorization") != "Bearer "+*token {
			http.Error(w, "unauthorized", http.StatusUnauthorized)
			return
		}
		body, err := io.ReadAll(io.LimitReader(r.Body, 1<<20))
		if err != nil {
			http.Error(w, "read body: "+err.Error(), http.StatusBadRequest)
			return
		}
		var req struct {
			Config string `json:"config"`
		}
		if err := json.Unmarshal(body, &req); err != nil || req.Config == "" {
			http.Error(w, "expected JSON {\"config\": \"<wta.yaml>\"}", http.StatusBadRequest)
			return
		}
		dir := filepath.Join(*workDir, fmt.Sprintf("build-%d", time.Now().UnixNano()))
		if err := os.MkdirAll(dir, 0o755); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		cfgPath := filepath.Join(dir, "wta.yaml")
		if err := os.WriteFile(cfgPath, []byte(req.Config), 0o644); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		cfg, err := config.Load(cfgPath)
		if err != nil {
			http.Error(w, "config: "+err.Error(), http.StatusBadRequest)
			return
		}
		if *signFlag {
			enabled := true
			cfg.Sign.Enabled = &enabled
		} else if *noSign {
			enabled := false
			cfg.Sign.Enabled = &enabled
		}
		res, err := build.Build(cfg)
		if err != nil {
			http.Error(w, "build: "+err.Error(), http.StatusInternalServerError)
			return
		}
		apk, err := os.ReadFile(res.OutputPath)
		if err != nil {
			http.Error(w, "read apk: "+err.Error(), http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/vnd.android.package-archive")
		w.Header().Set("Content-Disposition", "attachment; filename=app.apk")
		w.Write(apk)
	})

	fmt.Fprintf(os.Stderr, "wta serve: listening on %s (auth=%v)\n", *addr, *token != "")
	if err := http.ListenAndServe(*addr, mux); err != nil {
		die(err)
	}
}
