package main

import (
	"bytes"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"reflect"
	"sort"
)

type fieldDiff struct {
	Path  string      `json:"path"`
	Left  interface{} `json:"left,omitempty"`
	Right interface{} `json:"right,omitempty"`
}

func cmdDiff(args []string) {
	args, jsonOn := extractJSONFlag(args)
	args, ignoreVal, _ := prescanFlag(args, "ignore")
	fs := flag.NewFlagSet("diff", flag.ExitOnError)
	asJSON := fs.Bool("json", jsonOn, "machine-readable JSON output")
	securityOn := fs.Bool("security", false, "only security.* fields; exit 1 on regression")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: wta diff <a.apk> <b.apk> [--json] [--ignore path1,path2]\n\n")
		fmt.Fprintf(os.Stderr, "  --security   only security.* fields (Hipp gate: exit 1 on regression)\n")
		fmt.Fprintf(os.Stderr, "Compares two APKs field-by-field (via inspect --json).\n")
		fmt.Fprintf(os.Stderr, "Default ignore: file,buildTime (noise, not structural).\n")
		fs.PrintDefaults()
	}
	fs.Parse(args)
	if fs.NArg() < 2 {
		fs.Usage()
		os.Exit(2)
	}
	left, right := fs.Arg(0), fs.Arg(1)

	la, err := execInspect(left)
	if err != nil {
		die(fmt.Errorf("diff: inspect %s: %w", left, err))
	}
	ra, err := execInspect(right)
	if err != nil {
		die(fmt.Errorf("diff: inspect %s: %w", right, err))
	}

	diffs := filterDiffs(diffMaps(la, ra, ""), ignoreVal)
	isRegression := false
	if *securityOn {
		diffs = filterSecurity(diffs)
		isRegression = anySecurityRegression(diffs)
	}

	if *asJSON {
		out := map[string]interface{}{
			"left":    left,
			"right":   right,
			"changed": diffs,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(out)
		if exitOnDiff(*securityOn, isRegression, len(diffs)) {
			os.Exit(1)
		}
		return
	}

	fmt.Printf("diff: %s  vs  %s\n", left, right)
	if len(diffs) == 0 {
		fmt.Println("  (identical)")
		return
	}
	for _, d := range diffs {
		fmt.Printf("  %-40s  %v -> %v\n", d.Path, fmtVal(d.Left), fmtVal(d.Right))
	}
	fmt.Printf("\n%d field(s) differ\n", len(diffs))
	if exitOnDiff(*securityOn, isRegression, len(diffs)) {
		os.Exit(1)
	}
}

func fmtVal(v interface{}) string {
	if v == nil {
		return "(absent)"
	}
	b, err := json.Marshal(v)
	if err != nil {
		return fmt.Sprintf("%v", v)
	}
	s := string(b)
	if len(s) > 80 {
		s = s[:77] + "..."
	}
	return s
}

func execInspect(path string) (map[string]interface{}, error) {
	var buf bytes.Buffer
	if err := runInspectTo(&buf, path, false, true, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false, false); err != nil {
		return nil, err
	}
	var m map[string]interface{}
	if err := json.Unmarshal(buf.Bytes(), &m); err != nil {
		return nil, fmt.Errorf("parse JSON: %w", err)
	}
	return m, nil
}

func diffMaps(a, b map[string]interface{}, prefix string) []fieldDiff {
	var out []fieldDiff
	seen := map[string]bool{}
	for k, av := range a {
		seen[k] = true
		bv, ok := b[k]
		path := k
		if prefix != "" {
			path = prefix + "." + k
		}
		if !ok {
			out = append(out, fieldDiff{Path: path, Left: av, Right: nil})
			continue
		}
		am, aok := av.(map[string]interface{})
		bm, bok := bv.(map[string]interface{})
		if aok && bok {
			out = append(out, diffMaps(am, bm, path)...)
			continue
		}
		if !reflect.DeepEqual(av, bv) {
			out = append(out, fieldDiff{Path: path, Left: av, Right: bv})
		}
	}
	for k, bv := range b {
		if seen[k] {
			continue
		}
		path := k
		if prefix != "" {
			path = prefix + "." + k
		}
		out = append(out, fieldDiff{Path: path, Left: nil, Right: bv})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Path < out[j].Path })
	return out
}


// exitOnDiff decides the process exit code: with --security, only a
// regression triggers exit 1; without --security, any diff does.
func exitOnDiff(securityOn, isRegression bool, n int) bool {
	if securityOn {
		return isRegression
	}
	return n > 0
}
