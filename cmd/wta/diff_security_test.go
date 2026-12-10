package main

import "testing"

func TestSecurityRegression(t *testing.T) {
	cases := []struct {
		name string
		d    fieldDiff
		want bool
	}{
		{"debuggable off->on (regression)", fieldDiff{Path: "security.debuggable", Left: false, Right: true}, true},
		{"debuggable on->off (improvement)", fieldDiff{Path: "security.debuggable", Left: true, Right: false}, false},
		{"cleartext off->on (regression)", fieldDiff{Path: "security.usesCleartextTraffic", Left: false, Right: true}, true},
		{"allowBackup off->on (regression)", fieldDiff{Path: "security.allowBackup", Left: false, Right: true}, true},
		{"lowTargetSdk off->on (regression)", fieldDiff{Path: "security.lowTargetSdk", Left: false, Right: true}, true},
		{"lowMinSdk off->on (regression)", fieldDiff{Path: "security.lowMinSdk", Left: false, Right: true}, true},
		{"findings diff (ignored)", fieldDiff{Path: "security.findings", Left: []interface{}{}, Right: []interface{}{"x"}}, false},
		{"non-security path", fieldDiff{Path: "package", Left: "a", Right: "b"}, false},
		{"new security field (regression)", fieldDiff{Path: "security.newField", Left: nil, Right: "x"}, true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			if got := securityRegression(c.d); got != c.want {
				t.Errorf("securityRegression(%s) = %v, want %v", c.d.Path, got, c.want)
			}
		})
	}
}

func TestAnySecurityRegression(t *testing.T) {
	if !anySecurityRegression([]fieldDiff{
		{Path: "security.debuggable", Left: false, Right: true},
	}) {
		t.Errorf("expected regression")
	}
	if anySecurityRegression([]fieldDiff{
		{Path: "security.debuggable", Left: true, Right: false},
	}) {
		t.Errorf("expected no regression")
	}
}

func TestFilterSecurity(t *testing.T) {
	in := []fieldDiff{
		{Path: "package", Left: "a", Right: "b"},
		{Path: "security.debuggable", Left: false, Right: true},
		{Path: "security.findings", Left: nil, Right: "x"},
	}
	out := filterSecurity(in)
	if len(out) != 2 {
		t.Fatalf("expected 2, got %d", len(out))
	}
}

func TestSecurityExportedRegression(t *testing.T) {
	left := []interface{}{}
	right := []interface{}{map[string]interface{}{"kind": "activity", "name": "X"}}
	if !securityExportedRegression(left, right) {
		t.Errorf("new exported component must be a regression")
	}
	if securityExportedRegression(right, right) {
		t.Errorf("same exported component is not a regression")
	}
}
