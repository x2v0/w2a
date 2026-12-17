package apk

import (
	"archive/zip"
	"bytes"
	"fmt"
	"sort"
	"strings"
)

// SplitMode selects what to split on.
type SplitMode string

const (
	SplitABI     SplitMode = "abi"
	SplitDensity SplitMode = "density"
	SplitDex     SplitMode = "dex"
)

// SplitPart is one output APK (bytes + suggested filename suffix).
type SplitPart struct {
	Suffix string
	Data   []byte
}

// SplitAPK splits an APK by ABI, density or DEX. Each output keeps all
// non-matching entries (base). Split key entries go to exactly one part.
func SplitAPK(src []byte, mode SplitMode) ([]SplitPart, error) {
	zr, err := zip.NewReader(bytes.NewReader(src), int64(len(src)))
	if err != nil {
		return nil, fmt.Errorf("split: %w", err)
	}
	buckets := map[string]map[string]bool{}
	all := map[string][]byte{}
	var names []string
	for _, f := range zr.File {
		rc, err := f.Open()
		if err != nil {
			return nil, fmt.Errorf("split: open %s: %w", f.Name, err)
		}
		var buf bytes.Buffer
		if _, err := buf.ReadFrom(rc); err != nil {
			rc.Close()
			return nil, fmt.Errorf("split: read %s: %w", f.Name, err)
		}
		rc.Close()
		all[f.Name] = buf.Bytes()
		names = append(names, f.Name)
		key := splitKey(f.Name, mode)
		if key == "" {
			continue
		}
		if buckets[key] == nil {
			buckets[key] = map[string]bool{}
		}
		buckets[key][f.Name] = true
	}
	sort.Strings(names)
	if len(buckets) == 0 {
		return nil, fmt.Errorf("split: no %s entries found", mode)
	}
	var keys []string
	for k := range buckets {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	var parts []SplitPart
	for _, k := range keys {
		var out bytes.Buffer
		zw := zip.NewWriter(&out)
		for _, n := range names {
			if !buckets[k][n] {
				other := false
				for k2, set := range buckets {
					if k2 != k && set[n] {
						other = true
						break
					}
				}
				if other {
					continue
				}
			}
			w, err := zw.Create(n)
			if err != nil {
				return nil, fmt.Errorf("split: create %s: %w", n, err)
			}
			if _, err := w.Write(all[n]); err != nil {
				return nil, fmt.Errorf("split: write %s: %w", n, err)
			}
		}
		if err := zw.Close(); err != nil {
			return nil, fmt.Errorf("split: close: %w", err)
		}
		parts = append(parts, SplitPart{Suffix: k, Data: out.Bytes()})
	}
	return parts, nil
}

// splitKey returns the bucket key for a file name, or "" if not a split key.
func splitKey(name string, mode SplitMode) string {
	switch mode {
	case SplitABI:
		if strings.HasPrefix(name, "lib/") {
			rest := name[len("lib/"):]
			if i := strings.IndexByte(rest, '/'); i > 0 {
				return rest[:i]
			}
		}
	case SplitDensity:
		for _, prefix := range []string{"res/", "assets/"} {
			if strings.HasPrefix(name, prefix) {
				rest := name[len(prefix):]
				if i := strings.IndexByte(rest, '/'); i > 0 {
					seg := rest[:i]
					if strings.Contains(seg, "-") {
						return seg
					}
				}
			}
		}
	case SplitDex:
		base := name
		if i := strings.LastIndex(base, "/"); i >= 0 {
			base = base[i+1:]
		}
		if strings.HasPrefix(base, "classes") && strings.HasSuffix(base, ".dex") {
			return strings.TrimSuffix(base, ".dex")
		}
	}
	return ""
}
