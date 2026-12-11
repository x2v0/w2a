package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"io"
	"os/exec"
	"sort"
	"strings"

	"github.com/x2v0/w2a/go/internal/apk"
)

func printAssets(zr *zip.Reader) {
	var files []*zip.File
	for _, f := range zr.File {
		if strings.HasPrefix(f.Name, "assets/") {
			files = append(files, f)
		}
	}
	if len(files) == 0 {
		fmt.Println("(no assets)")
		return
	}
	sort.Slice(files, func(i, j int) bool { return files[i].Name < files[j].Name })
	var total uint64
	fmt.Println("assets/:")
	for _, f := range files {
		rel := strings.TrimPrefix(f.Name, "assets/")
		fmt.Printf("  %-55s %10s\n", rel, humanBytes(f.UncompressedSize64))
		total += f.UncompressedSize64
	}
	fmt.Printf("Total: %d files, %s\n", len(files), humanBytes(total))
}

func printLibs(zr *zip.Reader) {
	abi := map[string][]*zip.File{}
	for _, f := range zr.File {
		if !strings.HasPrefix(f.Name, "lib/") {
			continue
		}
		parts := strings.SplitN(f.Name, "/", 3)
		if len(parts) < 3 {
			continue
		}
		abi[parts[1]] = append(abi[parts[1]], f)
	}
	if len(abi) == 0 {
		fmt.Println("(no native libs)")
		return
	}
	var abis []string
	for a := range abi {
		abis = append(abis, a)
	}
	sort.Strings(abis)
	fmt.Println("lib/:")
	for _, a := range abis {
		var total uint64
		for _, f := range abi[a] {
			total += f.UncompressedSize64
		}
		fmt.Printf("  %s/  (%d files, %s)\n", a, len(abi[a]), humanBytes(total))
		sort.Slice(abi[a], func(i, j int) bool { return abi[a][i].Name < abi[a][j].Name })
		for _, f := range abi[a] {
			base := strings.TrimPrefix(f.Name, "lib/"+a+"/")
			sha := ""
			if rc, err := f.Open(); err == nil {
				h := sha256.New()
				if _, err := io.Copy(h, rc); err == nil {
					sha = hex.EncodeToString(h.Sum(nil))[:16]
				}
				rc.Close()
			}
			fmt.Printf("    %-40s %10s  %s\n", base, humanBytes(f.UncompressedSize64), sha)
		}
	}
}

func printPermissions(a *apk.APK) {
	info := a.InspectPermissions()
	if info.Total == 0 {
		fmt.Println("(no permissions declared)")
		return
	}
	fmt.Printf("Permissions (%d):\n", info.Total)
	if len(info.Dangerous) > 0 {
		fmt.Printf("  dangerous (%d):\n", len(info.Dangerous))
		for _, p := range info.Dangerous {
			fmt.Printf("    %s\n", p)
		}
	}
	if len(info.Signature) > 0 {
		fmt.Printf("  signature (%d):\n", len(info.Signature))
		for _, p := range info.Signature {
			fmt.Printf("    %s\n", p)
		}
	}
	if len(info.Normal) > 0 {
		fmt.Printf("  normal (%d):\n", len(info.Normal))
		for _, p := range info.Normal {
			fmt.Printf("    %s\n", p)
		}
	}
	if len(info.Unknown) > 0 {
		fmt.Printf("  unknown (%d):\n", len(info.Unknown))
		for _, p := range info.Unknown {
			fmt.Printf("    %s\n", p)
		}
	}
	if len(info.Findings) > 0 {
		fmt.Println("  findings:")
		for _, f := range info.Findings {
			fmt.Printf("    - %s\n", f)
		}
	}
}

func printPII(a *apk.APK) {
	info := a.InspectPII()
	if len(info.Findings) == 0 {
		fmt.Println("PII: (none)")
		return
	}
	fmt.Printf("PII (%d):\n", len(info.Findings))
	for _, f := range info.Findings {
		fmt.Printf("  %-20s %-15s %s\n", f.File, f.Kind, f.Match)
	}
}

func printTrackers(zr *zip.Reader) {
	info := apk.InspectTrackers(zr)
	if len(info.Findings) == 0 {
		fmt.Println("Trackers: (none)")
		return
	}
	fmt.Printf("Trackers (%d):\n", len(info.Findings))
	for _, f := range info.Findings {
		fmt.Printf("  %-25s %-12s %s\n", f.SDK, f.Category, f.Evidence)
	}
}

func printSignature(apkPath string) {
	cmd := exec.Command("apksigner", "verify", "--print-certs", apkPath)
	out, err := cmd.CombinedOutput()
	if err != nil {
		fmt.Printf("(apksigner failed: %v)\n", err)
		return
	}
	lines := strings.Split(string(out), "\n")
	var filtered []string
	for _, l := range lines {
		if strings.HasPrefix(l, "WARNING:") {
			continue
		}
		if strings.HasPrefix(l, "Verified using v") ||
			strings.HasPrefix(l, "Number of signers") ||
			strings.Contains(l, "Signer") && (strings.Contains(l, "certificate") || strings.Contains(l, "digest")) {
			filtered = append(filtered, l)
		}
	}
	if len(filtered) == 0 {
		fmt.Println("(no signature info)")
		return
	}
	fmt.Println("Signature:")
	for _, l := range filtered {
		fmt.Printf("  %s\n", l)
	}
}
