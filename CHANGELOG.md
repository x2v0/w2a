# Changelog

## [Unreleased] — wta inspect Tier 1-3.3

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
