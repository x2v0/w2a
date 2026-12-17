package main

import "strings"

// defaultIgnorePaths — noise fields that differ between two builds of
// the same APK (absolute path, build timestamp). baseline compare and
// diff both ignore them by default (Hipp-style: only structural changes).
var defaultIgnorePaths = []string{"file", "buildTime"}

// filterDiffs removes diffs whose Path matches any ignore entry
// (exact or dotted prefix). ignore: comma-separated; empty → defaultIgnorePaths.
func filterDiffs(diffs []fieldDiff, ignore string) []fieldDiff {
	ignoreList := defaultIgnorePaths
	if ignore != "" {
		ignoreList = strings.Split(ignore, ",")
	}
	ignoreSet := map[string]bool{}
	for _, p := range ignoreList {
		ignoreSet[strings.TrimSpace(p)] = true
	}
	var out []fieldDiff
	for _, d := range diffs {
		skip := false
		for ip := range ignoreSet {
			if d.Path == ip || strings.HasPrefix(d.Path, ip+".") {
				skip = true
				break
			}
		}
		if !skip {
			out = append(out, d)
		}
	}
	return out
}
