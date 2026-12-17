// Command wta is the w2a CLI — builds APKs from a wta.yaml config.
package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"
	"regexp"
	"strings"
	"time"

	"github.com/x2v0/w2a/go/internal/build"
	"github.com/x2v0/w2a/go/internal/config"
)

const usage = `wta — w2a CLI (Swiss knife for APK)

Usage:
  wta build    -c wta.yaml [--json]     Build APK from config
  wta sign <apk> [--v1] [--v2] [--v3] [--v3.1 --lineage old.pem] [--v4] -ks <pem>  Sign APK (pure Go)
  wta inspect  <apk> [--json] [--full-audit]   Inspect APK (all audit flags)
               [--security] [--permissions] [--pii] [--trackers] [--root-detect]
               [--ssl-pinning] [--anti-debug] [--emulator] [--proxy] [--frida-detect]
               [--xposed-detect] [--resources] [--cert-chain] [--native] [--dex-classes]
               [--bridge] [--bridge-risk] [--file-provider] [--sanitizer]
  wta optimize <apk> --zipalign [--16k] [--check]  Pure Go zipalign
  wta optimize <apk> --split abi|density|dex   Split APK (writes <apk>-<part>.apk)
  wta optimize <apk> --strip debug|android|all  Strip .so (objcopy/termux-elf-cleaner)
  wta convert  <apk> --aab [-o out.aab]            Convert APK to AAB
  wta convert  <apk> --apks [-o out.apks]     Split APKs + empty toc.pb (MVP)
  wta decompile <apk> [-o out] [--jadx] [--strict] [--mode compatibility|precision] [--analysis-budget N] [--structured] [--smali] [--to-go]   Java source
  wta dex2jar <apk> -o out.jar                DEX -> JAR (javajive, pure Go)
  wta inspect-javajive <apk> [--no-disasm]    Read-only JAR/DEX analysis (javajive, JSON)
  wta jimage2jar <lib/modules> -o out.jar     JDK 9+ .jimage -> JAR (javajive, pure Go)
  wta inspect-class <file.class>               .class metadata (javajive, pure Go)
  wta serial <tojson|fromjson> <file|->        Java ObjectStream <-> JSON (javajive)
  wta serve [-addr 127.0.0.1:8080] [-token <secret>]   HTTP API POST /build (stateless)
  wta modify <apk> [--debuggable|--no-debuggable] [--cleartext] [-o out] --yes   Patch manifest (OWN APK only)
  wta init     --from-apk <apk>                    Reverse-engineer APK to wta.yaml
  wta init     -type web -name "..."               Generate starter wta.yaml
  wta validate -c wta.yaml [--explain]  Validate config only
  wta dump-manifest <apk>               Print decoded AndroidManifest.xml
  wta baseline <save|compare|list> ...  Snapshot / diff against baseline
  wta strings  <apk> [--json]           Print decoded strings.xml
  wta logs     [--pkg <pkg>] [--errors] [-n 200]  Show logcat (Termux sandbox; own apps)
  wta rebuild  <apk> -o out.apk [-ks ks.jks]    Decompile->javac->d8->repack (needs ANDROID_HOME)
  wta patch    <apk> --smali <file> -o out.apk   Patch DEX (stub: needs baksmali/smali)
  wta frida    --class <name> --method <name>    Generate Frida hook (stub: use deepsick for dynamic)
  wta cert     --cn "My Cert" -o cert.pem -k key.pem  Generate cert
  wta sbom     <apk>                             Detect known libs in DEX
  wta types                             List supported app types
  wta test     <dir> [--json] [--filter <s>] [--list]  Build/list *.yaml
  wta version                           Print version
  wta doctor                            Check environment (SDK, tools)
  wta verify   <apk>                    Verify APK signature

External tools (optional; pure Go fallback: sign, zipalign, convert, inspect):
  pkg install binutils termux-elf-cleaner apksigner openjdk-17
  - objcopy/strip    (binutils)          optimize --strip debug|all
  - termux-elf-cleaner                   optimize --strip android|all
  - apksigner        (apksigner)         inspect --signature, verify
  - java             (openjdk-17)        apksigner/aapt2/d8 (if not pure Go)
  Run wta doctor to see which tools are missing.

Examples:
  wta build -c wta.yaml
  wta sign build/app.apk --v2 --v3 -ks release.pem
  wta inspect build/app.apk --security
  wta inspect build/app.apk --full-audit
  wta decompile build/app.apk -o build/src        # javajive (pure Go)
  wta decompile build/app.apk --jadx -o build/src # jadx (Java, better structure)
  wta dex2jar build/app.apk -o build/app.jar
  wta serve -addr 127.0.0.1:8080                  # POST /build -> APK
  wta jimage2jar $JAVA_HOME/lib/modules -o build/jdk.jar
  wta serial tojson build/session.bin -hex
  wta optimize build/app.apk --split abi
  wta convert build/app.apk --apks -o build/app.apks
  wta modify build/app.apk --debuggable -o build/app-dbg.apk --yes   # OWN APK only

Templates:
  Внутренние шаблоны (каркасы APK) лежат в shells/ (используются автоматически).

Assets (type: custom):
  В wta.yaml для type: custom можно указать путь к папке assets/:
    custom:
      assets: "android/app/src/main/assets"
  Все файлы из этой папки будут упакованы в APK.
`

func main() {
	if len(os.Args) < 2 {
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}

	switch os.Args[1] {
	case "build":
		cmdBuild(os.Args[2:])
	case "validate":
		cmdValidate(os.Args[2:])
	case "init":
		cmdInit(os.Args[2:])
	case "inspect":
		cmdInspect(os.Args[2:])
	case "diff":
		cmdDiff(os.Args[2:])
	case "dump-manifest":
		cmdDumpManifest(os.Args[2:])
	case "baseline":
		cmdBaseline(os.Args[2:])
	case "strings":
		cmdStrings(os.Args[2:])
	case "logs":
		cmdLogs(os.Args[2:])
	case "rebuild":
		cmdRebuild(os.Args[2:])
	case "patch":
		cmdPatch(os.Args[2:])
	case "frida":
		cmdFrida(os.Args[2:])
	case "cert":
		cmdCert(os.Args[2:])
	case "sbom":
		cmdSBOM(os.Args[2:])
	case "types":
		cmdTypes(os.Args[2:])
	case "test":
		cmdTest(os.Args[2:])
	case "submissions":
		cmdSubmissions(os.Args[2:])
	case "modules":
		cmdModules(os.Args[2:])
	case "musl":
		cmdMusl(os.Args[2:])
	case "doctor":
		cmdDoctor(os.Args[2:])
	case "sign":
		cmdSign(os.Args[2:])
	case "optimize":
		cmdOptimize(os.Args[2:])
	case "convert":
		cmdConvert(os.Args[2:])
		case "decompile":
			cmdDecompile(os.Args[2:])
		case "dex2jar":
			cmdDex2Jar(os.Args[2:])
	case "verify":
		cmdVerify(os.Args[2:])
		case "inspect-javajive":
			cmdInspectJavajive(os.Args[2:])
		case "jimage2jar":
			cmdJImage2Jar(os.Args[2:])
		case "inspect-class":
			cmdInspectClass(os.Args[2:])
		case "serial":
			cmdSerial(os.Args[2:])
		case "serve":
			cmdServe(os.Args[2:])
		case "modify":
			cmdModify(os.Args[2:])
	case "version", "-v", "--version":
		cmdVersion(os.Args[2:])
	case "help", "-h", "--help":
		fmt.Print(usage)
	default:
		fmt.Fprintf(os.Stderr, "wta: unknown command %q\n\n", os.Args[1])
		fmt.Fprint(os.Stderr, usage)
		os.Exit(2)
	}
}

func cmdBuild(args []string) {
	args, jsonOn := extractJSONFlag(args)

	fs := flag.NewFlagSet("build", flag.ExitOnError)
	cfgPath := fs.String("c", "wta.yaml", "config file")
	verbose := fs.Bool("v", false, "verbose")
	asJSON := fs.Bool("json", jsonOn, "machine-readable JSON output")
	outOverride := fs.String("out", "", "override output.path from YAML")
	templateOverride := fs.String("template", "", "override shell template path")
	signFlag := fs.Bool("sign", false, "force signing (even if sign: block absent)")
	noSignFlag := fs.Bool("no-sign", false, "force unsigned output")
	fs.Parse(args)

	if *signFlag && *noSignFlag {
		die(fmt.Errorf("--sign and --no-sign are mutually exclusive"))
	}

	t0 := time.Now()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		if *asJSON {
			jsonError(err)
		}
		die(err)
	}

	if *outOverride != "" {
		cfg.Output.Path = *outOverride
	}
	if *templateOverride != "" {
		if resolved, err := resolveBuiltinTemplate(*templateOverride); err != nil {
			die(err)
		} else if resolved != "" {
			*templateOverride = resolved
		}
		cfg.Template.APK = *templateOverride
	}
	// CLI overrides for sign decision (nil = auto via sign.yaml)
	if *signFlag {
		enabled := true
		cfg.Sign.Enabled = &enabled
	} else if *noSignFlag {
		enabled := false
		cfg.Sign.Enabled = &enabled
	}

	if *verbose && !*asJSON {
		fmt.Printf("config: %s\ntype:   %s\noutput: %s\n",
			*cfgPath, cfg.Type, cfg.Resolve(cfg.Output.Path))
	}

	// В --json режиме заглушаем stdout build.Build (techlogs → stderr),
	// чтобы JSON был единственным выводом в stdout.
	var res *build.Result
	var buildErr error
	if *asJSON {
		realStdout := os.Stdout
		os.Stdout = os.Stderr
		res, buildErr = build.Build(cfg)
		os.Stdout = realStdout
	} else {
		res, buildErr = build.Build(cfg)
	}
	if buildErr != nil {
		if *asJSON {
			jsonError(buildErr)
		}
		die(buildErr)
	}

	dur := time.Since(t0).Milliseconds()

	if *asJSON {
		out := map[string]any{
			"ok":         true,
			"config":     *cfgPath,
			"type":       cfg.Type,
			"package":    cfg.App.Package,
			"path":       res.OutputPath,
			"size":       res.Size,
			"stages":     res.Targets,
			"durationMs": dur,
		}
		if sum, err := fileSHA256(res.OutputPath); err == nil {
			out["sha256"] = sum
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(out)
		return
	}

	fmt.Printf("\nbuilt: %s (%d bytes)\n", res.OutputPath, res.Size)
	fmt.Printf("stages: %v\n", res.Targets)
	fmt.Printf("time:   %d ms\n", dur)
}

// jsonError печатает ошибку в JSON-формате и выходит с кодом 1.
// Структура совместима с validate --json: {ok, errors, error}.
func jsonError(err error) {
	out := map[string]any{
		"ok":     false,
		"errors": 1,
		"error":  err.Error(),
	}
	enc := json.NewEncoder(os.Stdout)
	enc.SetIndent("", "  ")
	enc.Encode(out)
	os.Exit(1)
}

// fileSHA256 считает sha256 файла.
func fileSHA256(path string) (string, error) {
	f, err := os.Open(path)
	if err != nil {
		return "", err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return "", err
	}
	return hex.EncodeToString(h.Sum(nil)), nil
}

func cmdValidate(args []string) {
	args, jsonOn := extractJSONFlag(args)

	args, explainOn := extractBoolFlag(args, "explain")

	fs := flag.NewFlagSet("validate", flag.ExitOnError)
	cfgPath := fs.String("c", "wta.yaml", "config file")
	asJSON := fs.Bool("json", jsonOn, "machine-readable JSON output")
	explain := fs.Bool("explain", explainOn, "show hints for failed checks")
	fs.Parse(args)

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		if *asJSON {
			jsonError(err)
		}
		die(err)
	}

	type check struct {
		Name  string `json:"name"`
		OK    bool   `json:"ok"`
		Value string `json:"value,omitempty"`
		Error string `json:"error,omitempty"`
		Hint  string `json:"hint,omitempty"`
	}
	var checks []check
	add := func(name string, ok bool, value, errMsg string, hint ...string) {
		h := ""
		if len(hint) > 0 {
			h = hint[0]
		}
		checks = append(checks, check{Name: name, OK: ok, Value: value, Error: errMsg, Hint: h})
	}

	// type
	knownTypes := map[string]bool{
		"web": true, "html": true, "frontend": true, "go": true,
		"gallery": true, "image": true, "video": true, "multiweb": true,
		"nodejs": true, "python": true,
		"custom": true, // Java + jniLibs (no gradle)
	}
	if cfg.Type == "" {
		add("type", false, "", "empty")
	} else if !knownTypes[cfg.Type] {
		add("type", false, cfg.Type, "unknown type", "use one of: web, html, frontend, go, gallery, image, video, multiweb, custom, nodejs")
	} else {
		add("type", true, cfg.Type, "")
	}

	// package
	pkgRe := regexp.MustCompile(`^[a-zA-Z][a-zA-Z0-9_]*(\.[a-zA-Z][a-zA-Z0-9_]*)+$`)
	if cfg.App.Package == "" {
		add("package", false, "", "empty")
	} else if !pkgRe.MatchString(cfg.App.Package) {
		add("package", false, cfg.App.Package, "invalid format", "must be reverse-DNS: com.example.app")
	} else {
		add("package", true, cfg.App.Package, "")
	}

	// versionCode
	if cfg.App.VersionCode == 0 {
		add("versionCode", false, "0", "should be > 0", "set app.versionCode: 1 (positive int)")
	} else {
		add("versionCode", true, fmt.Sprintf("%d", cfg.App.VersionCode), "")
	}

	// versionName
	if cfg.App.VersionName == "" {
		add("versionName", false, "", "empty", "set app.versionName: \"1.0.0\"")
	} else {
		add("versionName", true, cfg.App.VersionName, "")
	}

	// template (skipped for type=custom — no shell needed)
	if cfg.Type == "custom" {
		add("template", true, "(not needed for custom)", "")
	} else {
		tmplPath := cfg.Template.APK
		if tmplPath == "" {
			tmplPath = os.Getenv("WTA_TEMPLATE")
		}
		if tmplPath == "" {
			tmplPath = "app/src/main/assets/template/webview_shell.apk"
		}
		tmplPath = cfg.Resolve(tmplPath)
		if strings.HasPrefix(tmplPath, "builtin:") {
			if resolved, err := resolveBuiltinTemplate(tmplPath); err != nil {
				add("template", false, tmplPath, "builtin: "+err.Error())
			} else {
				tmplPath = resolved
				add("template", true, tmplPath, "")
			}
		} else if _, err := os.Stat(tmplPath); err != nil {
			add("template", false, tmplPath, "not found", "set template.apk: path/to/shell.apk, or WTA_TEMPLATE env, or builtin:minimal, or use -type custom (no template)")
		} else {
			add("template", true, tmplPath, "")
		}
	}

	// output
	if cfg.Output.Path == "" {
		add("output", false, "", "empty")
	} else {
		add("output", true, cfg.Resolve(cfg.Output.Path), "")
	}

	// output-in-source warning (advisory, does not fail validation)
	if w := validateSourceOutput(cfg); w != "" {
		add("output-in-source", true, "⚠ "+w, "")
	}

	// source (для типов с локальными файлами)
	sourceCheck := func(kind, src string) {
		if src == "" {
			add("source", false, "", "empty ("+kind+")")
			return
		}
		full := cfg.Resolve(src)
		if _, err := os.Stat(full); err != nil {
			add("source", false, full, "not found ("+kind+")")
		} else {
			add("source", true, full, "")
		}
	}
	switch cfg.Type {
	case "html":
		if cfg.HTML != nil {
			sourceCheck("html", cfg.HTML.Source)
		}
	case "frontend":
		if cfg.Frontend != nil {
			sourceCheck("frontend", cfg.Frontend.Source)
		}
	case "go":
		if cfg.Go != nil {
			sourceCheck("go", cfg.Go.Source)
		}
	case "gallery":
		if cfg.Gallery != nil {
			sourceCheck("gallery", cfg.Gallery.Source)
		}
	case "image":
		if cfg.Image != nil {
			sourceCheck("image", cfg.Image.Source)
		}
	case "video":
		if cfg.Video != nil {
			sourceCheck("video", cfg.Video.Source)
		}
	case "web":
		if cfg.Web == nil || cfg.Web.URL == "" {
			add("web.url", false, "", "empty")
		} else {
			add("web.url", true, cfg.Web.URL, "")
		}
	case "multiweb":
		if cfg.MultiWeb == nil || len(cfg.MultiWeb.Sites) == 0 {
			add("multiweb.sites", false, "0", "at least 1 site required")
		} else {
			add("multiweb.sites", true, fmt.Sprintf("%d sites", len(cfg.MultiWeb.Sites)), "")
		}
	}

	// permissions
	add("permissions", true,
		fmt.Sprintf("%d add, %d remove", len(cfg.Permissions.Add), len(cfg.Permissions.Remove)), "")

	// подсчёт ошибок
	errors := 0
	for _, c := range checks {
		if !c.OK {
			errors++
		}
	}

	if *asJSON {
		out := map[string]any{
			"ok":     errors == 0,
			"errors": errors,
			"checks": checks,
		}
		enc := json.NewEncoder(os.Stdout)
		enc.SetIndent("", "  ")
		enc.Encode(out)
		if errors > 0 {
			os.Exit(1)
		}
		return
	}

	for _, c := range checks {
		mark := "✓"
		if !c.OK {
			mark = "✗"
		}
		if c.OK {
			fmt.Printf("%s %-16s %s\n", mark, c.Name+":", c.Value)
		} else {
			fmt.Printf("%s %-16s %s\n", mark, c.Name+":", c.Error)
			if *explain && c.Hint != "" {
				fmt.Printf("    hint: %s\n", c.Hint)
			}
		}
	}
	fmt.Println()
	if errors == 0 {
		fmt.Println("✅ OK")
	} else {
		fmt.Printf("❌ FAIL: %d error(s)\n", errors)
		os.Exit(1)
	}
}

func cmdInit(args []string) {
	// Prescan --template (value flag) before flag.Parse.
	// Go's flag package stops at first positional; prescan lets --template
	// come before positionals. --template is an alias for -type.
	args, tmplVal, tmplOn := prescanFlag(args, "template")

	fs := flag.NewFlagSet("init", flag.ExitOnError)
	typ := fs.String("type", "web", "app type")
	name := fs.String("name", "My App", "app name")
	pkg := fs.String("package", "com.example.app", "package name")
	url := fs.String("url", "https://example.com", "target URL (for type=web)")
	listOn := fs.Bool("list", false, "list available templates and exit")
	fromAPK := fs.String("from-apk", "", "reverse-engineer APK into wta.yaml (incompatible with -type)")
	fs.Parse(args)

	if *listOn {
		printInitList()
		return
	}
	if *fromAPK != "" {
		yaml, err := initFromAPK(*fromAPK)
		if err != nil {
			die(err)
		}
		fmt.Print(yaml)
		return
	}
	if tmplOn {
		*typ = tmplVal
	}

	tmpl := starterYAML(*typ, *name, *pkg, *url)
	fmt.Print(tmpl)

}

func die(err error) {
	fmt.Fprintf(os.Stderr, "wta: %v\n", err)
	os.Exit(1)
}

// extractJSONFlag removes --json / -json from args (anywhere, not just before
// positional args) and returns the filtered list + whether the flag was set.
// Needed because Go's flag package stops parsing at the first positional arg,
// so "wta test dir --json" would silently ignore --json.
func extractJSONFlag(args []string) ([]string, bool) {
	var out []string
	found := false
	for _, a := range args {
		if a == "--json" || a == "-json" || a == "--json=true" {
			found = true
			continue
		}
		out = append(out, a)
	}
	return out, found
}

// extractBoolFlag removes "--name" / "-name" / "--name=true" from args.
// Needed because flag.Parse stops at first positional.
func extractBoolFlag(args []string, name string) ([]string, bool) {
	var out []string
	found := false
	long := "--" + name
	short := "-" + name
	longTrue := long + "=true"
	shortTrue := short + "=true"
	for _, a := range args {
		if a == long || a == short || a == longTrue || a == shortTrue {
			found = true
			continue
		}
		out = append(out, a)
	}
	return out, found
}

// extractTestFlags — pre-scan для cmdTest.
// Go flag.Parse останавливается на первом positional, поэтому:
//
//	wta test dir --filter go    ← --filter не парсится
//	wta test dir --json         ← --json не парсится
//
// Убираем их из args вручную.
func extractTestFlags(args []string) (filtered []string, jsonOn bool, filter string, listOn bool) {
	for i := 0; i < len(args); i++ {
		a := args[i]
		if a == "--json" || a == "-json" {
			jsonOn = true
			continue
		}
		if a == "--list" || a == "-list" {
			listOn = true
			continue
		}
		if a == "--filter" || a == "-filter" {
			if i+1 < len(args) {
				filter = args[i+1]
				i++
			}
			continue
		}
		if strings.HasPrefix(a, "--filter=") {
			filter = a[len("--filter="):]
			continue
		}
		if strings.HasPrefix(a, "-filter=") {
			filter = a[len("-filter="):]
			continue
		}
		filtered = append(filtered, a)
	}
	return
}
