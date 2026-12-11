package main

import (
	"archive/zip"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"strings"

	"github.com/x2v0/w2a/go/internal/apk"
)

func cmdInspect(args []string) {
	fs := flag.NewFlagSet("inspect", flag.ExitOnError)
	verbose := fs.Bool("v", false, "verbose (list entries)")
	asJSON := fs.Bool("json", false, "output as JSON")
	showTree := fs.Bool("tree", false, "tree view of APK")
	showSize := fs.Bool("size", false, "size breakdown by type")
	showAssets := fs.Bool("assets", false, "list assets/ entries")
	showLibs := fs.Bool("libs", false, "list lib/ entries per ABI")
	showPerms := fs.Bool("permissions", false, "list declared permissions")
	showSig := fs.Bool("signature", false, "show APK signature (apksigner)")
	showCertChain := fs.Bool("cert-chain", false, "show full cert chain (SHA-256, DN, expiry) via apksigner")
	showNative := fs.Bool("native", false, "show native .so (ELF class/machine/type/static, PT_LOAD)")
	showDexClasses := fs.Bool("dex-classes", false, "list DEX classes (javajive inspect; requires javajive)")
	showBridge := fs.Bool("bridge", false, "detect JS-bridge (addJavascriptInterface/postEvent/resolveShare)")
	showBridgeRisk := fs.Bool("bridge-risk", false, "detect dangerous bridge methods (exec/readFile/getClipboard/FileOutputStream)")
	showFileProvider := fs.Bool("file-provider", false, "detect FileProvider + FLAG_GRANT_READ_URI_PERMISSION + getCacheDir")
	showSanitizer := fs.Bool("sanitizer", false, "detect path sanitizers (getCanonicalPath/normalize/..)")
	showFullAudit := fs.Bool("full-audit", false, "enable ALL audit flags: --security --permissions --pii --trackers --root-detect --ssl-pinning --anti-debug --emulator --proxy --frida-detect --xposed-detect --resources --cert-chain --native --dex-classes --bridge --bridge-risk --file-provider --sanitizer")
	showSecurity := fs.Bool("security", false, "show security findings (debuggable, cleartext, exported, allowBackup)")
	showPII := fs.Bool("pii", false, "scan assets/res for PII (email, phone, AWS/Google keys, tokens)")
	showTrackers := fs.Bool("trackers", false, "detect analytics/ads/crash/push SDKs in DEX")
	showRootDetect := fs.Bool("root-detect", false, "detect root signatures in DEX (su/busybox/Magisk/Xposed)")
	showSSLPinning := fs.Bool("ssl-pinning", false, "detect SSL-pinning signatures in DEX (CertificatePinner/TrustManager)")
	showAntiDebug := fs.Bool("anti-debug", false, "detect anti-debug signatures in DEX")
	showEmulator := fs.Bool("emulator", false, "detect emulator signatures in DEX")
	showProxy := fs.Bool("proxy", false, "detect proxy-detection signatures in DEX")
	showFrida := fs.Bool("frida-detect", false, "detect Frida signatures in DEX")
	showXposed := fs.Bool("xposed-detect", false, "detect Xposed signatures in DEX")
	showResources := fs.Bool("resources", false, "print parsed resources.arsc summary")
	args, diffVal, _ := prescanFlag(args, "diff")
	fs.Usage = func() {
		fmt.Fprintf(os.Stderr, "Usage: wta inspect [flags] <apk>\n\n")
		fs.PrintDefaults()
		fmt.Fprintf(os.Stderr, "\n  --diff <apk2>  compare against another APK (exit 1 on diff)\n")
	}
	// Go's flag package stops at first non-flag arg.
	// Reorder: "-flag" args first, positional last, so
	//   wta inspect <apk> --tree
	// parses --tree correctly.
	{
		var flagArgs, posArgs []string
		for _, a := range args {
			if strings.HasPrefix(a, "-") {
				flagArgs = append(flagArgs, a)
			} else {
				posArgs = append(posArgs, a)
			}
		}
		args = append(flagArgs, posArgs...)
	}
	fs.Parse(args)

	if fs.NArg() < 1 {
		fs.Usage()
		os.Exit(2)
	}
	path := fs.Arg(0)

	if diffVal != "" {
		changed, err := runInspectDiff(path, diffVal, *asJSON)
		if err != nil {
			die(err)
		}
		if changed {
			os.Exit(1)
		}
		return
	}

	if *showFullAudit {
		*showSecurity = true
		*showPerms = true
		*showPII = true
		*showTrackers = true
		*showRootDetect = true
		*showSSLPinning = true
		*showAntiDebug = true
		*showEmulator = true
		*showProxy = true
		*showFrida = true
		*showXposed = true
		*showResources = true
		*showCertChain = true
		*showNative = true
		*showDexClasses = true
		*showBridge = true
		*showBridgeRisk = true
		*showFileProvider = true
		*showSanitizer = true
	}
	if err := runInspect(path, *verbose, *asJSON, *showTree, *showSize, *showAssets, *showLibs, *showPerms, *showSig, *showSecurity, *showPII, *showTrackers, *showRootDetect, *showSSLPinning, *showAntiDebug, *showEmulator, *showProxy, *showFrida, *showXposed, *showResources, *showCertChain, *showNative, *showDexClasses, *showBridge, *showBridgeRisk, *showFileProvider, *showSanitizer); err != nil {
		die(err)
	}
}

// runInspectDiff compares two APKs field-by-field via inspect --json.
// Returns true if they differ (caller should exit 1, Hipp-style).
func runInspectDiff(leftPath, rightPath string, asJSON bool) (bool, error) {
	la, err := execInspect(leftPath)
	if err != nil {
		return false, fmt.Errorf("diff: inspect %s: %w", leftPath, err)
	}
	ra, err := execInspect(rightPath)
	if err != nil {
		return false, fmt.Errorf("diff: inspect %s: %w", rightPath, err)
	}
	diffs := diffMaps(la, ra, "")
	if asJSON {
		out := map[string]interface{}{
			"left":    leftPath,
			"right":   rightPath,
			"changed": diffs,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		if err := enc.Encode(out); err != nil {
			return false, err
		}
		return len(diffs) > 0, nil
	}
	fmt.Printf("inspect --diff: %s  vs  %s\n", leftPath, rightPath)
	if len(diffs) == 0 {
		fmt.Println("  (identical)")
		return false, nil
	}
	for _, d := range diffs {
		fmt.Printf("  %-40s  %v -> %v\n", d.Path, fmtVal(d.Left), fmtVal(d.Right))
	}
	fmt.Printf("\n%d field(s) differ\n", len(diffs))
	return true, nil
}

// runInspect is the CLI entry point (writes to os.Stdout).
func runInspect(path string, verbose, asJSON, showTree, showSize, showAssets, showLibs, showPerms, showSig, showSecurity, showPII, showTrackers, showRootDetect, showSSLPinning, showAntiDebug, showEmulator, showProxy, showFrida, showXposed, showResources, showCertChain, showNative, showDexClasses, showBridge, showBridgeRisk, showFileProvider, showSanitizer bool) error {
	return runInspectTo(os.Stdout, path, verbose, asJSON, showTree, showSize, showAssets, showLibs, showPerms, showSig, showSecurity, showPII, showTrackers, showRootDetect, showSSLPinning, showAntiDebug, showEmulator, showProxy, showFrida, showXposed, showResources, showCertChain, showNative, showDexClasses, showBridge, showBridgeRisk, showFileProvider, showSanitizer)
}

func runInspectTo(w io.Writer, path string, verbose, asJSON, showTree, showSize, showAssets, showLibs, showPerms, showSig, showSecurity, showPII, showTrackers, showRootDetect, showSSLPinning, showAntiDebug, showEmulator, showProxy, showFrida, showXposed, showResources, showCertChain, showNative, showDexClasses, showBridge, showBridgeRisk, showFileProvider, showSanitizer bool) error {
	a, err := apk.LoadAPK(path)
	if err != nil {
		return err
	}

	zr, err := zip.OpenReader(path)
	if err != nil {
		return err
	}
	defer zr.Close()

	if showTree || showSize {
		var totalSize int64
		if st, err := os.Stat(path); err == nil {
			totalSize = st.Size()
		}
		if showTree {
			fmt.Fprintf(w, "%s (%s compressed)\n", path, humanBytes(uint64(totalSize)))
			renderTree(buildTree(zr.File), "")
			if showSize {
				fmt.Fprintln(w)
			}
		}
		if showSize {
			printSize(&zr.Reader)
		}
		return nil
	}

	if showAssets || showLibs || showPerms || showSig || showSecurity || showPII || showBridge || showBridgeRisk || showFileProvider || showSanitizer || showCertChain || showNative || showDexClasses || showRootDetect || showSSLPinning || showAntiDebug || showEmulator || showProxy || showFrida || showXposed || showResources || showTrackers {
		first := true
		sep := func() {
			if !first {
				fmt.Fprintln(w)
			}
			first = false
		}
		if showAssets {
			sep()
			printAssets(&zr.Reader)
		}
		if showLibs {
			sep()
			printLibs(&zr.Reader)
		}
		if showPerms {
			sep()
			printPermissions(a)
		}
		if showSig {
			sep()
			printSignature(path)
		}
		if showSecurity {
			sep()
			printSecurity(a)
		}
		if showPII {
			sep()
			printPII(a)
		}
		if showTrackers {
			sep()
			printTrackers(&zr.Reader)
		}
		if showRootDetect {
			sep()
			printRootDetect(a)
		}
		if showSSLPinning {
			sep()
			printSSLPinning(a)
		}
		if showAntiDebug {
			sep()
			printAntiDebug(a)
		}
		if showEmulator {
			sep()
			printEmulator(a)
		}
		if showProxy {
			sep()
			printProxy(a)
		}
		if showFrida {
			sep()
			printFrida(a)
		}
		if showXposed {
			sep()
			printXposed(a)
		}
		if showResources {
			sep()
			printResources(a)
		}
		if showCertChain {
			sep()
			printCertChain(path)
		}
		if showNative {
			sep()
			printNative(&zr.Reader)
		}
		if showDexClasses {
			sep()
			printDexClasses(path)
		}
		if showBridge {
			sep()
			printBridge(&zr.Reader)
		}
		if showBridgeRisk {
			sep()
			printBridgeRisk(&zr.Reader)
		}
		if showFileProvider {
			sep()
			printFileProvider(&zr.Reader)
		}
		if showSanitizer {
			sep()
			printSanitizer(&zr.Reader)
		}
		return nil
	}

	var stored, deflated int
	for _, f := range zr.File {
		switch f.Method {
		case zip.Store:
			stored++
		case zip.Deflate:
			deflated++
		}
	}

	cfgText := ""
	for _, name := range []string{"assets/app_config.json", "assets/webtoapp/config.json"} {
		for _, f := range zr.File {
			if f.Name == name {
				rc, err := f.Open()
				if err == nil {
					buf := make([]byte, f.UncompressedSize64)
					rc.Read(buf)
					rc.Close()
					cfgText = string(buf)
				}
				break
			}
		}
		if cfgText != "" {
			break
		}
	}

	manifest := a.InspectManifest()
	abis := a.InspectAbis()
	signing := a.InspectSigning(path)
	alignment := a.InspectAlignment(&zr.Reader)
	elfInfo := apk.InspectElf(&zr.Reader)
	dexInfo := apk.InspectDex(&zr.Reader)
	entryCRC := apk.InspectEntryCRC(&zr.Reader)
	dups := apk.InspectDuplicates(&zr.Reader)
	bombs := apk.InspectZipBombs(&zr.Reader)
	buildTime := apk.InspectBuildTime(&zr.Reader)
	icons := apk.InspectIcons(a)

	if asJSON {
		type jniLib struct {
			Path   string `json:"path"`
			Size   uint64 `json:"size"`
			SHA256 string `json:"sha256"`
		}
		var libs []jniLib
		for _, f := range zr.File {
			if !strings.HasPrefix(f.Name, "lib/") {
				continue
			}
			rc, err := f.Open()
			if err != nil {
				continue
			}
			h := sha256.New()
			if _, err := io.Copy(h, rc); err != nil {
				rc.Close()
				continue
			}
			rc.Close()
			libs = append(libs, jniLib{
				Path:   f.Name,
				Size:   f.UncompressedSize64,
				SHA256: hex.EncodeToString(h.Sum(nil)),
			})
		}
		apkSHA, _ := fileSHA256(path)
		out := map[string]interface{}{
			"file":        path,
			"package":     a.Package(),
			"versionCode": a.VersionCode(),
			"versionName": a.VersionName(),
			"entries":     len(a.Archive.Entries),
			"stored":      stored,
			"deflated":    deflated,
			"config":      cfgText,
			"apkSha256":   apkSHA,
			"jniLibs":     libs,
			"manifest":    manifest,
			"abis":        abis,
			"signing":     signing,
			"security":    a.InspectSecurity(),
			"permissions": a.InspectPermissions(),
			"pii":         a.InspectPII(),
			"trackers":    apk.InspectTrackers(&zr.Reader),
			"rootDetect": a.InspectRootDetect(),
			"sslPinning": a.InspectSSLPinning(),
			"antiDebug":  a.InspectAntiDebug(),
			"emulator":   a.InspectEmulator(),
			"proxy":      a.InspectProxy(),
			"frida":      a.InspectFrida(),
			"xposed":     a.InspectXposed(),
			"alignment":   alignment,
			"elf":         elfInfo,
			"dex":         dexInfo,
			"entryCRC":    entryCRC,
			"duplicates":  dups,
			"zipBombs":    bombs,
			"buildTime":   buildTime,
			"icon":        icons,
		}
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		enc.Encode(out)
		return nil
	}

	fmt.Fprintf(w, "file:        %s\n", path)
	fmt.Fprintf(w, "package:     %s\n", a.Package())
	fmt.Fprintf(w, "versionCode: %d\n", a.VersionCode())
	fmt.Fprintf(w, "versionName: %s\n", a.VersionName())
	fmt.Fprintf(w, "entries:     %d\n", len(a.Archive.Entries))
	fmt.Fprintf(w, "stored:      %d\n", stored)
	fmt.Fprintf(w, "deflated:    %d\n", deflated)

	fmt.Fprintln(w, "--- manifest ---")
	fmt.Fprintf(w, "  label:                 %s\n", manifest.Label)
	fmt.Fprintf(w, "  minSdk:                %d\n", manifest.MinSdk)
	fmt.Fprintf(w, "  targetSdk:             %d\n", manifest.TargetSdk)
	fmt.Fprintf(w, "  compileSdk:            %d\n", manifest.CompileSdk)
	fmt.Fprintf(w, "  extractNativeLibs:     %v\n", manifest.ExtractNativeLibs)
	fmt.Fprintf(w, "  usesCleartextTraffic:  %v\n", manifest.UsesCleartextTraffic)
	fmt.Fprintf(w, "  debuggable:            %v\n", manifest.Debuggable)
	if len(manifest.ForegroundServiceTypes) > 0 {
		fmt.Fprintf(w, "  foregroundServiceType: %v\n", manifest.ForegroundServiceTypes)
	}

	fmt.Fprintln(w, "--- abis ---")
	fmt.Fprintf(w, "  declared: %v\n", abis.Declared)
	fmt.Fprintf(w, "  present:  %v\n", abis.Present)

	fmt.Fprintln(w, "--- signing ---")
	fmt.Fprintf(w, "  v1=%v v2=%v v3=%v v3_1=%v v4=%v\n",
		signing.V1, signing.V2, signing.V3, signing.V3_1, signing.V4)
	if signing.CertSha256 != "" {
		fmt.Fprintf(w, "  cert:   %s\n", signing.CertSha256)
		fmt.Fprintf(w, "  dn:     %s\n", signing.CertDn)
		fmt.Fprintf(w, "  expiry: %s\n", signing.CertExpiry)
	}

	fmt.Fprintln(w, "--- alignment ---")
	fmt.Fprintf(w, "  zipalign4:   %v\n", alignment.Zipalign4)
	fmt.Fprintf(w, "  zipalign16k: %v\n", alignment.Zipalign16k)
	for path, al := range alignment.ElfPAlign {
		fmt.Fprintf(w, "  elfPAlign %-40s %d\n", path, al)
	}

	fmt.Fprintln(w, "--- tier2 ---")
	fmt.Fprintf(w, "  dex:        count=%d methods=%d limit=%d\n",
		dexInfo.Count, dexInfo.MethodsEstimate, dexInfo.Limit)
	fmt.Fprintf(w, "  entryCRC:   ok=%v", entryCRC.OK)
	if len(entryCRC.Mismatched) > 0 {
		fmt.Fprintf(w, " mismatched=%v", entryCRC.Mismatched)
	}
	fmt.Fprintln(w)
	fmt.Fprintf(w, "  duplicates: %d\n", len(dups))
	if len(dups) > 0 {
		fmt.Fprintf(w, "    %v\n", dups)
	}
	fmt.Fprintf(w, "  zipBombs:   %d\n", len(bombs))
	for _, b := range bombs {
		fmt.Fprintf(w, "    %s %.1fx (%d -> %d)\n", b.Path, b.Ratio, b.Stored, b.Compress)
	}
	fmt.Fprintf(w, "  buildTime:  %s\n", buildTime)
	fmt.Fprintf(w, "  icons:      %d\n", len(icons))
	for _, ic := range icons {
		fmt.Fprintf(w, "    %s (%d bytes, %s)\n", ic.Path, ic.Size, ic.Folder)
	}
	for _, e := range elfInfo {
		fmt.Fprintf(w, "  elf: %-40s %s/%s/%s static=%v\n", e.Path, e.Class, e.Machine, e.Type, e.Static)
	}

	if cfgText != "" {
		fmt.Fprintf(w, "--- config ---\n%s\n", cfgText)
	}

	if verbose {
		fmt.Fprintln(w, "--- entries ---")
		for _, f := range zr.File {
			m := "Deflate"
			if f.Method == zip.Store {
				m = "Stored"
			}
			fmt.Fprintf(w, "  %-50s %10d  %s\n", f.Name, f.UncompressedSize64, m)
		}
	}
	return nil
}


// printSecurity prints the security summary as plain text.
func printSecurity(a *apk.APK) {
	info := a.InspectSecurity()
	fmt.Printf("--- security ---\n")
	fmt.Printf("  debuggable:            %v\n", info.Debuggable)
	fmt.Printf("  usesCleartextTraffic:  %v\n", info.UsesCleartextTraffic)
	fmt.Printf("  allowBackup:           %v\n", info.AllowBackup)
	if info.BackupAgent != "" {
		fmt.Printf("  backupAgent:           %s\n", info.BackupAgent)
	}
	if info.FullBackupContent != "" {
		fmt.Printf("  fullBackupContent:     %s\n", info.FullBackupContent)
	}
	if info.NetworkSecurityConfig != "" {
		fmt.Printf("  networkSecurityConfig: %s\n", info.NetworkSecurityConfig)
	}
	if len(info.ExportedComponents) > 0 {
		fmt.Printf("  exportedComponents:    %d\n", len(info.ExportedComponents))
		for _, c := range info.ExportedComponents {
			fmt.Printf("    %s: %s\n", c.Kind, c.Name)
		}
	}
	if len(info.Findings) > 0 {
		fmt.Printf("  findings:\n")
		for _, f := range info.Findings {
			fmt.Printf("    - %s\n", f)
		}
	} else {
		fmt.Printf("  findings: (none)\n")
	}
}
