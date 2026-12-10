package main

// securityRegression reports whether a fieldDiff on a "security.*" path
// is a regression (getting worse). Used by `wta diff --security` to
// exit 1 only when security actually degrades (Hipp-style gate), not
// when it improves.
//
// Regression rules:
//   security.debuggable           false -> true
//   security.usesCleartextTraffic false -> true
//   security.allowBackup          false -> true
//   security.lowTargetSdk         false -> true
//   security.lowMinSdk            false -> true
//   security.exportedComponents   (new component in Right; count grows)
//
// Anything else (true -> false, exported component removed) is an
// improvement and does NOT trigger exit 1.

import (
	"reflect"
	"strings"
)

func isSecurityPath(p string) bool {
	return strings.HasPrefix(p, "security.") || p == "security"
}

// securityBoolRegression: left=false, right=true -> regression.
func securityBoolRegression(left, right interface{}) bool {
	lb, lok := left.(bool)
	rb, rok := right.(bool)
	if !lok || !rok {
		return false
	}
	return !lb && rb
}

// securityExportedRegression: a new entry appeared in right that is not
// present in left (by Kind+Name identity).
func securityExportedRegression(left, right interface{}) bool {
	la, lok := left.([]interface{})
	ra, rok := right.([]interface{})
	if !lok || !rok {
		// One side absent -> compare counts.
		if left == nil && right != nil {
			return true
		}
		return false
	}
	seen := make(map[string]bool, len(la))
	for _, v := range la {
		if m, ok := v.(map[string]interface{}); ok {
			seen[componentKey(m)] = true
		}
	}
	for _, v := range ra {
		m, ok := v.(map[string]interface{})
		if !ok {
			continue
		}
		if !seen[componentKey(m)] {
			return true
		}
	}
	return false
}

func componentKey(m map[string]interface{}) string {
	kind, _ := m["kind"].(string)
	name, _ := m["name"].(string)
	return kind + "|" + name
}

// securityRegression returns true if d is a security regression.
func securityRegression(d fieldDiff) bool {
	if !isSecurityPath(d.Path) {
		return false
	}
	switch d.Path {
	case "security.debuggable",
		"security.usesCleartextTraffic",
		"security.allowBackup",
		"security.lowTargetSdk",
		"security.lowMinSdk":
		return securityBoolRegression(d.Left, d.Right)
	case "security.exportedComponents":
		return securityExportedRegression(d.Left, d.Right)
	}
	// findings: skip (derived from the other fields).
	if d.Path == "security.findings" {
		return false
	}
	// Unknown security.* path: be conservative — any diff is a regression
	// only if Right != nil and Left == nil (new field), otherwise not.
	if d.Left == nil && d.Right != nil {
		return true
	}
	_ = reflect.DeepEqual // keep import if unused in future
	return false
}

// filterSecurity returns only the diffs whose Path is under "security.".
func filterSecurity(diffs []fieldDiff) []fieldDiff {
	var out []fieldDiff
	for _, d := range diffs {
		if isSecurityPath(d.Path) {
			out = append(out, d)
		}
	}
	return out
}

// anySecurityRegression returns true if any diff is a regression.
func anySecurityRegression(diffs []fieldDiff) bool {
	for _, d := range diffs {
		if securityRegression(d) {
			return true
		}
	}
	return false
}
