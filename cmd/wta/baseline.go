package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

// baselineDoc is a saved snapshot of `wta inspect --json`.
type baselineDoc struct {
	Name        string                 `json:"name"`
	SavedAt     string                 `json:"savedAt"`
	VersionName string                 `json:"versionName,omitempty"`
	ApkSha256   string                 `json:"apkSha256,omitempty"`
	Inspect     map[string]interface{} `json:"inspect"`
}

func cmdBaseline(args []string) {
	if len(args) == 0 {
		usageBaseline()
		os.Exit(2)
	}
	switch args[0] {
	case "save":
		cmdBaselineSave(args[1:])
	case "compare":
		cmdBaselineCompare(args[1:])
	case "list":
		cmdBaselineList(args[1:])
	case "help", "-h", "--help":
		usageBaseline()
	default:
		fmt.Fprintf(os.Stderr, "wta baseline: unknown subcommand %q\n\n", args[0])
		usageBaseline()
		os.Exit(2)
	}
}

func usageBaseline() {
	fmt.Fprintf(os.Stderr, `Usage: wta baseline <save|compare|list> ...

  wta baseline save <apk> [-out file] [-name name]
      Save an APK's inspect --json output as a baseline file.

  wta baseline compare <apk> <baseline.json> [--json] [--ignore path1,path2]
      Compare an APK against a baseline. Exits 1 if anything changed.
      Default ignores: file, buildTime.

  wta baseline list <baseline.json>
      Print a summary of a baseline file.
`)
}

func cmdBaselineSave(args []string) {
	args, _ = extractJSONFlag(args)
	args, outVal, _ := prescanFlag(args, "out")
	args, nameVal, _ := prescanFlag(args, "name")
	fs := flag.NewFlagSet("baseline save", flag.ExitOnError)
	out := fs.String("out", outVal, "output file (default: stdout)")
	name := fs.String("name", nameVal, "baseline name (default: apk basename)")
	fs.Usage = usageBaseline
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	apkPath := expandHome(fs.Arg(0))

	ins, err := execInspect(apkPath)
	if err != nil {
		die(fmt.Errorf("baseline save: %w", err))
	}

	doc := baselineDoc{
		Name:        *name,
		SavedAt:     time.Now().UTC().Format(time.RFC3339),
		VersionName: getStr(ins, "versionName"),
		ApkSha256:   getStr(ins, "apkSha256"),
		Inspect:     ins,
	}
	if doc.Name == "" {
		doc.Name = baseName(apkPath)
	}

	var enc *json.Encoder
	if *out != "" {
		f, err := os.Create(expandHome(*out))
		if err != nil {
			die(err)
		}
		defer f.Close()
		enc = json.NewEncoder(f)
	} else {
		enc = json.NewEncoder(os.Stdout)
	}
	enc.SetIndent("", "  ")
	if err := enc.Encode(&doc); err != nil {
		die(err)
	}
	if *out != "" {
		fmt.Fprintf(os.Stderr, "baseline saved: %s (%s)\n", *out, doc.Name)
	}
}

var defaultIgnorePaths = []string{"file", "buildTime"}

func cmdBaselineCompare(args []string) {
	args, jsonOn := extractJSONFlag(args)
	args, ignoreVal, _ := prescanFlag(args, "ignore")
	fs := flag.NewFlagSet("baseline compare", flag.ExitOnError)
	asJSON := fs.Bool("json", jsonOn, "machine-readable JSON")
	ignore := fs.String("ignore", ignoreVal, "comma-separated paths (default: file,buildTime)")
	fs.Usage = usageBaseline
	fs.Parse(args)
	if fs.NArg() < 2 {
		fs.Usage()
		os.Exit(2)
	}
	apkPath, baselinePath := expandHome(fs.Arg(0)), expandHome(fs.Arg(1))

	ignoreSet := map[string]bool{}
	ignoreList := defaultIgnorePaths
	if *ignore != "" {
		ignoreList = strings.Split(*ignore, ",")
	}
	for _, p := range ignoreList {
		ignoreSet[strings.TrimSpace(p)] = true
	}

	baseDoc, err := readBaseline(baselinePath)
	if err != nil {
		die(fmt.Errorf("baseline compare: %w", err))
	}
	cur, err := execInspect(apkPath)
	if err != nil {
		die(fmt.Errorf("baseline compare: %w", err))
	}

	diffs := diffMaps(baseDoc.Inspect, cur, "")
	var filtered []fieldDiff
	for _, d := range diffs {
		skip := false
		for ip := range ignoreSet {
			if d.Path == ip || strings.HasPrefix(d.Path, ip+".") {
				skip = true
				break
			}
		}
		if !skip {
			filtered = append(filtered, d)
		}
	}

	if *asJSON {
		out := map[string]interface{}{
			"apk":      apkPath,
			"baseline": baselinePath,
			"name":     baseDoc.Name,
			"count":    len(filtered),
			"changed":  filtered,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(out)
	} else {
		fmt.Printf("baseline: %s (%s)\n", baselinePath, baseDoc.Name)
		fmt.Printf("current:  %s\n", apkPath)
		if len(filtered) == 0 {
			fmt.Println("  (no changes)")
		} else {
			for _, d := range filtered {
				fmt.Printf("  %-40s  %v -> %v\n", d.Path, fmtVal(d.Left), fmtVal(d.Right))
			}
			fmt.Printf("\n%d change(s)\n", len(filtered))
		}
	}

	if len(filtered) > 0 {
		os.Exit(1)
	}
}

func cmdBaselineList(args []string) {
	fs := flag.NewFlagSet("baseline list", flag.ExitOnError)
	fs.Usage = usageBaseline
	fs.Parse(args)
	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	for _, p := range fs.Args() {
		p = expandHome(p)
		doc, err := readBaseline(p)
		if err != nil {
			die(fmt.Errorf("baseline list %s: %w", p, err))
		}
		sha := doc.ApkSha256
		if len(sha) > 16 {
			sha = sha[:16] + "..."
		}
		fmt.Printf("%s\n", p)
		fmt.Printf("  name:        %s\n", doc.Name)
		fmt.Printf("  savedAt:     %s\n", doc.SavedAt)
		fmt.Printf("  versionName: %s\n", doc.VersionName)
		fmt.Printf("  apkSha256:   %s\n", sha)
	}
}

func readBaseline(path string) (*baselineDoc, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var doc baselineDoc
	if err := json.Unmarshal(data, &doc); err != nil {
		return nil, err
	}
	if doc.Inspect == nil {
		return nil, fmt.Errorf("invalid baseline: missing inspect")
	}
	return &doc, nil
}

func getStr(m map[string]interface{}, k string) string {
	if v, ok := m[k].(string); ok {
		return v
	}
	return ""
}

func baseName(p string) string {
	if i := strings.LastIndex(p, "/"); i >= 0 {
		return p[i+1:]
	}
	return p
}


// expandHome replaces a leading "~" or "~/" with the user's home directory.
func expandHome(p string) string {
	if p == "~" {
		if h, err := os.UserHomeDir(); err == nil {
			return h
		}
		return p
	}
	if strings.HasPrefix(p, "~/") {
		if h, err := os.UserHomeDir(); err == nil {
			return h + p[1:]
		}
	}
	return p
}

// prescanFlag removes "-name", "--name", "-name=X", "--name=X" from args and
// returns the filtered slice, the value of the last occurrence, and whether
// the flag was present. Needed because Go flag.Parse stops at first positional.
func prescanFlag(args []string, name string) (filtered []string, value string, found bool) {
	prefixes := []string{name + "=", "-" + name + "=", "--" + name + "="}
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "-"+name || a == "--"+name {
			if i+1 < len(args) {
				value = args[i+1]
				found = true
				i++
			}
			continue
		}
		matched := false
		for _, p := range prefixes {
			if strings.HasPrefix(a, p) {
				value = a[len(p):]
				found = true
				matched = true
				break
			}
		}
		if matched {
			continue
		}
		filtered = append(filtered, a)
	}
	return
}
