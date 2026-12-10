# Changelog

## 2026-12-10 — apksig: v2 signing (pure Go, 1:1 AOSP)

- `internal/apksig/v2_digest.go`: `computeV2Digest` — leaf+root (1:1 `computeOneMbChunkContentDigests`).
- `internal/apksig/v2_sign.go`: `signedData` (4 LP), `signer` (3 LP), `0x0103`, sign over raw `sd`.
- `internal/apksig/v2_test.go`: `apksigner verify --verbose --min-sdk-version 28` → `Verified using v2 scheme: true`.
- `wta-signapk --v2` — работает (pure Go, без `apksigner`/JDK).


## [Unreleased] — wta diff/init/validate/builtin (session 2026-12-09)

### Added
- `wta inspect --diff <apk2>` — compare two APKs via inspect --json,
  exit 1 on diff (Hipp-style; identical → exit 0). Reuses `diffMaps`,
  `fmtVal`, `execInspect` from `diff.go`.
- `wta init --list` — list available templates (YAML + scaffold + builtin).
- `wta init --template <name>` — alias for `-type <name>` (backward compat).
- `wta validate --explain` — print hints under failed checks; `--json`
  includes `hint` field (omitempty). Hints for: type, package,
  versionCode, versionName, template.
- `wta diff --ignore p1,p2` — filter noise paths. Default: `file,buildTime`
  (shared `filterDiffs` with `baseline compare`; new `cmd/wta/diff_filter.go`).
- `--template builtin:minimal|webview` — resolve to
  `shells/go-webview/shell_webview.apk` (~29 KB, 0 Kotlin).
  Resolution: `$WTA_ROOT` > exe-dir > `../` > `../../`.
  New `cmd/wta/builtin.go` (`resolveBuiltinTemplate`).

### Changed
- `wta diff` now uses `filterDiffs` (default ignore: file, buildTime).
  goRO vs goRW: 6 fields → 4 (package, label, jniLibs, sha256).
- `validate`: `template: builtin:*` resolved before `os.Stat`
  (no false "not found").

### Fixed
- `wta diff` exit code was always 0; now exits 1 on diff (CI-gateable).
- `validate` hint for `template` (was missing).
- `main.go` usage: duplicate `wta strings` line removed (#13).

## [Unreleased-pre] — wta inspect Tier 1-3.3

### Added
- `wta inspect --json` Tier 1:
  - `manifest`: label, minSdk, targetSdk, compileSdk, extractNativeLibs,
    usesCleartextTraffic, debuggable, foregroundServiceType
  - `abis`: declared (uses-native-library), present (lib/)
  - `signing`: v1-v4 (via APK Signing Block + META-INF/*.SF + .idsig),
    certSha256, certDn, certExpiry
  - `alignment`: zipalign4, zipalign16k, elfPAlign (debug/elf PT_LOAD)
- `wta inspect --json` Tier 2:
  - `elf`: class, machine, type, static (no PT_DYNAMIC)
  - `dex`: count, methodsEstimate (DEX header 0x58), limit=65536
  - `entryCRC`: ok, mismatched
  - `duplicates`: names
  - `zipBombs`: ratio > 100
  - `buildTime`: max zip mtime
  - `icon`: path, size, folder
- `wta diff <a.apk> <b.apk> [--json]` — field-by-field comparison
- `wta baseline save/compare/list` — JSON snapshot + regression (exit 1)
- `wta dump-manifest <apk>` — AXML → readable XML
- `internal/apk/axml_to_text.go` + `hasNsDeep` (BUG-012: xmlns:android on
  root if ANY descendant uses the namespace)
- `internal/apk/inspect.go`, `inspect_tier2.go`
- `cmd/wta/diff.go`, `baseline.go`, `dumpmanifest.go`
- `runInspectTo(io.Writer)` (#34) — diff/baseline work in-process, no fork (#32)

### Fixed
- `findAPKSigningBlock`: off-by-16 in start offset (endSize includes 8+16)
- `parseCertFromPKCS7`: encoding/asn1 parse (PKCS#7 → x509.Certificate)
- `hasNsDeep`: xmlns:android from any descendant, not only root

### Tests
- `internal/apk/axml_to_text_test.go`: 8 tests (Basic/Escape/Types/Nested/
  NsFromChild/RealAPK), WTA_TEST_APK env

### Docs
- RULES.md #31-#36: verify patch, don't fork own binary, cat before patch,
  function → io.Writer, case X: body as whole block, cat + clipboard

## [v4.2-unify] — 2026-12-08
- unify examples, extend wta for assets
