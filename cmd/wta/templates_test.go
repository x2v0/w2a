package main

import (
	"strings"
	"testing"
)

// TestStarterYAML_AllTypes: every wta.yaml starter (our types only).
func TestStarterYAML_AllTypes(t *testing.T) {
	cases := []struct{ typ, wantType string }{
		{"web", "type: web"},
		{"html", "type: html"},
		{"frontend", "type: frontend"},
		{"go", "type: go"},
		{"gallery", "type: gallery"},
		{"image", "type: image"},
		{"video", "type: video"},
		{"multiweb", "type: multiweb"},
		{"custom", "type: custom"},
		{"nodejs", "type: nodejs"},
	}
	for _, c := range cases {
		yaml := starterYAML(c.typ, "Test", "com.test", "https://example.com")
		if !strings.Contains(yaml, c.wantType) {
			t.Errorf("%s: want %q, got:\n%s", c.typ, c.wantType, yaml)
		}
		if !strings.Contains(yaml, `name: "Test"`) || !strings.Contains(yaml, "package: com.test") {
			t.Errorf("%s: missing name/package", c.typ)
		}
	}
}

