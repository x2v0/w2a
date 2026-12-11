# Changelog

## 2026-12-11 — javajive extra + split + modify + axml fix (session 3)

### Added
- `wta jimage2jar <lib/modules|input.jimage> -o out.jar` — JDK 9+ .jimage
  -> JAR view (javajive JImageToJar, pure Go).
- `wta inspect-class <file.class>` — classfile metadata: version, access,
  fields, methods, constant pool (javajive ParseClass / classinfo).
- `wta serial <tojson|fromjson> <file|-> [--hex] [-o out]` — Java
  ObjectStream <-> JSON, byte-exact (javajive serial).
- `wta decompile --mode compatibility|precision`, `--analysis-budget N`,
  `--structured` — pass-through to javajive (precision = better structure,
  98.62% strict on pure-Java JARs).
- `wta optimize <apk> --split abi|density|dex` — SplitAPK (internal/apk/
  split.go), writes <apk>-<part>.apk.
- `wta convert <apk> --apks [-o out.apks]` — MVP APK Set (split abi+density+dex,
  zip with splits/*.apk + empty toc.pb; bundletool needs real toc.pb, ⭐⭐⭐).
- `wta modify <apk> --debuggable|--no-debuggable|--cleartext -o out --yes`
  — patch AndroidManifest attributes. WARNING: only for YOUR OWN APK.
  Prescan flags (Go flag stops at first positional). Signature stripped.

### Fixed
- `internal/apk/axml_write.go`: WriteAXML string pool entry (utf16len u16 BE
  || bytelen u16 BE || bytes || 0x00) — was writeVarLenBE (1-2 byte varint),
  incompatible with decodeUTF8String. `inspect` on a modified APK failed with
  "axml: string pool: invalid chunk"; now round-trips.
- `internal/apk/axml_roundtrip_test.go`: unskip TestRoundtripSimple,
  TestRoundtripModify (Hipp: fail on old, pass on new).
- `cmd/wta/main.go` usage: jimage2jar/inspect-class/serial were one line with
  literal \n; split into 3.

### Notes
- `wta serial -h` shows 'serial -h' (no subcommand); use 'wta serial tojson -h'
  or 'wta serial fromjson -h'.
- javajive 1.3.0 GA: 0 syntax errors, 0 VerifyError, 40/40 production APKs.

## 2026-12-11 — reverse engineering + serve (session 2)

### Added
- `wta decompile <apk> [-o out] [--jadx] [--strict] [-q]` — Java source.
  Default: `javajive` (pure Go, no JDK). `--jadx`: jadx 1.5.7 (Java, better
  structure recovery: 1393 vs 1511 diff lines on shell_webview MainActivity,
  704 orig lines; neither is 1:1, decompilers lose comments/final/interface).
- `wta dex2jar <apk> -o out.jar [--strict] [-q]` — DEX -> JAR (javajive,
  pure Go). Smoke: shell_webview.apk -> shell.jar 67 KB, 32 classes,
  108/113 methods translated, 0 warnings.
- `wta inspect-javajive <apk> [--no-disasm] [-q]` — read-only JAR/DEX
  analysis (javajive inspect --format json; keys: schema_version, status,
  archive, artifact, dex_files, diagnostics).
- `wta inspect --root-detect` — su/busybox/Magisk/superuser/Xposed/root-check.
- `wta inspect --ssl-pinning` — CertificatePinner/TrustManager/HostnameVerifier/
  network-security-config/conscrypt.
- `wta inspect --anti-debug` — isDebuggerConnected/ptrace/TracerPid/waitForDebugger.
- `wta inspect --emulator` — fingerprint/goldfish/ranchu/qemu.
- `wta inspect --proxy` — ProxySelector/http.proxyHost/ProxyInfo.
- `wta inspect --frida-detect` — frida-server/linjector/gum-js-loop/27042/27043.
- `wta inspect --xposed-detect` — XposedBridge/XposedHelpers/EdXposed.
- `wta inspect --resources` — resources.arsc summary (packages, types, global strings).
- `wta serve [-addr 127.0.0.1:8080] [-token <secret>] [-work <dir>] [-no-sign] [-sign]`
  — stateless HTTP API: `POST /build {"config":"<wta.yaml>"}` -> APK bytes;
  `GET /healthz` -> {"ok":true}. Default unsigned (pure-Go PEM only; p12 fails).

### Fixed
- `Makefile`: `CMDS ?= wta` (build was a no-op: `for c in $(CMDS)` never ran).
- `wta decompile`: prescan -o/-strict/-q before flag.Parse (Go flag stops at
  first positional), verify output exists after javajive.
- `diff.go:101`: runInspectTo 13 -> 21 args (8 new inspect flags).
- `.gitignore`: `*.apk.src/` (smoke decompile output committed by accident).

### Notes
- javajive installed via `go build` from ~/javajive (proxy.golang.org is
  unreachable in RU; `go install @latest` fails with i/o timeout).

## 2026-12-11 — B/C/D/E/F + fixes

### Added
- `wta inspect --security` — debuggable, usesCleartextTraffic, allowBackup,
  backupAgent, fullBackupContent, networkSecurityConfig, exported components,
  minSdk<21 / targetSdk<33. Human-readable findings + JSON.
- `wta diff --security` — Hipp gate: exit 1 only on a security regression
  (debuggable/cleartext/allowBackup/lowTargetSdk/lowMinSdk: false->true;
  exportedComponents: new component). Improvements do not fail.
- `wta optimize <apk> --zipalign [--16k] [--check] [-o out.apk]` — pure Go
  zipalign (1:1 AOSP zipalign -c/align). Reads central directory (local header
  csize may be 0 with data descriptor). APK Signing Block dropped; re-sign with
  `wta-signapk --v2`.
- `wta convert <apk> --aab [-o out.aab] [--unsafe]` — APK -> AAB. Default:
  proto manifest (XmlNode) + `base/resources.pb` (ResourceTable) +
  `BundleConfig.pb` + `base/dex/` + `base/res/` + `BUNDLE-METADATA/`.
  `--unsafe`: AXML manifest + resources.arsc (not for Play).
- `wta init --from-apk <apk>` — reverse-engineer APK into a starter `wta.yaml`
  (package, versionCode, versionName, min/targetSdk, type, assets/jniLibs).

### Fixed
- `internal/v4/sign.go`: SignV4 writes `lp(tree)` (AOSP V4SchemeVerifier
  reads the verity tree as LP-prefixed bytes).
- `internal/v4/sign_test.go`: TestSignV4_Hipp uses `t.TempDir()` (stale
  `.idsig` in `~/tmp` caused NegativeArraySizeException).
- `cmd/wta/convert.go`: `--unsafe` default false (proto is the default),
  `-o` prescanned (Go flag stops at first positional).

## 2026-12-10 — diff --security (Hipp gate)

### Added
- `cmd/wta/diff_security.go`: `securityRegression` (debuggable, cleartext,
  allowBackup, lowTargetSdk, lowMinSdk: `false->true` is a regression;
  exportedComponents: a new component is a regression), `filterSecurity`,
  `anySecurityRegression`, `isSecurityPath`. Improvements (`true->false`,
  removed component) are NOT regressions.
- `cmd/wta/diff.go`: `--security` flag. With it, only `security.*` diffs
  are shown, and `exit 1` fires only on a regression (Hipp-style gate).
  Without `--security`, behaviour is unchanged (exit 1 on any diff).
- `cmd/wta/diff_security_test.go`: Hipp tests — bool regression matrix,
  `anySecurityRegression`, `filterSecurity`, `exportedComponents`
  (new = regression, removed = improvement).

### Behaviour
- `wta diff a.apk b.apk --security` — security regression gate for CI:
  - `debuggable: false -> true`         → exit 1
  - `usesCleartextTraffic: false -> true` → exit 1
  - `allowBackup: false -> true`         → exit 1
  - `lowTargetSdk: false -> true`       → exit 1
  - `lowMinSdk: false -> true`          → exit 1
  - new `exportedComponents` entry       → exit 1
  - reverse direction (`true -> false`, removed component) → exit 0

## 2026-12-10 — inspect --security

### Added
- `internal/apk/security.go`: `SecurityInfo` + `InspectSecurity`. Reads
  `<application>` attrs (debuggable, usesCleartextTraffic, allowBackup
  with Android default `true`, backupAgent, fullBackupContent,
  networkSecurityConfig), counts exported activity/service/receiver/provider,
  flags `minSdk < 21` / `targetSdk < 33`. Human-readable `Findings`.
- `internal/apk/security_test.go`: Hipp test on `shells/go-webview/shell_webview.apk`
  (skip if absent, or `WTA_TEST_APK` env).
- `cmd/wta/inspect.go`: `--security` flag, `printSecurity`, JSON `"security"`
  field (alongside existing `"signing"`). `runInspectTo` gains `showSecurity`.

### Changed
- `cmd/wta/diff.go`: `runInspectTo` call updated for the new `showSecurity`
  parameter (diff always passes `false`).

### Verified
- `shell_webview.apk`: debuggable=true, cleartext=true, allowBackup=false,
  targetSdk<33, 1 exported component (`wta.shell.MainActivity`).

## 2026-12-10 — v4 Hipp closed (ExtractV3ApkDigest, 1:1 AOSP)

### Added
- `internal/apksig/v3_parse.go`: `findApkSigningBlock`, `ExtractV3ApkDigest`.
  1:1 AOSP `V4SchemeSigner.getBestV3Digest` / `pickBestDigest`.
  Parses APK Signing Block, locates v3 pair (0xf05368c0), reads
  `LP(LP(signer))` -> `signer` -> `sd` -> `digestsContent` -> `record` -> `digest`.
  Picks strongest by AOSP sorting order (CHUNKED_SHA256=0, VERITY=1, CHUNKED_SHA512=2).
- `internal/v4/sign_test.go`: `TestSignV4_Hipp` unskipped. `apkDigest`
  from `apksig.ExtractV3ApkDigest` (was `apksig.ComputeV2Digest` on the
  final APK — wrong, because the final APK already contains the v3
  signing block; the digest must come from the block itself).
  `apksigner verify --v4-signature-file <idsig> <apk>` -> PASS.

### Fixed
- `findApkSigningBlock`: `sizeOfBlock` from `ApkSigningBlockUtils.findApkSigningBlock`
  is `pairs_len + 8 + 16` (does not include the leading size prefix itself);
  `pairsLen = sizeOfBlock - 24`, `start = magicStart - 8 - pairsLen - 8`,
  compare `leadSize == sizeOfBlock`.

### Notes
- `buildV3SignedData` keeps `LP(LP(record))` (double LP) — apksigner
  accepts this, `TestV3Sign` PASS. Parsing mirrors that layout:
  `sd` starts with `LP(44) || LP(40) || record`, so the parser needs
  `lpParse(sd, 0)` (digestsContent = `LP(40)||record`) before the loop,
  then `lpParse(digestsContent, pos)` -> `record` (40), then
  `lpParse(record, 4)` -> digest (32). AOSP-style single `LP(record)`
  breaks `TestV3Sign` (`Malformed signer block`), so the double-LP
  layout is the one we ship.

## 2026-12-10 — v3, verity, v4 (1:1 AOSP)

### Added
- `internal/apksig/v3_constants.go`, `v3_sign.go`, `v3_inject.go`:
  v3 signing (1:1 AOSP `V3SchemeSigner`/`V3SchemeVerifier`).
  `signedData = LP(digests) || LP(certs) || LE32(minSdk) || LE32(maxSdk) || LP(attrs)`,
  `signer = LP(sd) || LE32(minSdk) || LE32(maxSdk) || LP(sigs) || LP(pk)`.
  ID = `0xf05368c0`, `minSdkV3 = 28`, `maxSdkV3 = 0x7fffffff`.
- `internal/apksig/v3_test.go`: `TestV3Sign`, `TestV3Sign_NoRotation` — Hipp
  (`apksigner verify --verbose --min-sdk-version 28` → `Verified using v3 scheme: true`).
- `internal/verity/`: fs-verity Merkle tree (4K blocks, SHA-256), 1:1 AOSP
  `VerityTreeBuilder`. `ComputeVerityTree`, `ComputeVerityTreeRoot`.
- `internal/verity/verity_test.go`: 4 Hipp tests (Empty, Small, 10K, APK).
- `internal/v4/signature.go`: `HashingInfo`, `SigningInfo`, `SigningInfoBlock`,
  `SigningInfos`, `V4Signature`, `GetSignedData` (1:1 AOSP `V4Signature.java`).
- `internal/v4/signature_test.go`: 5 Hipp tests (roundtrip ×4, getSignedData).
- `internal/v4/sign.go`: `SignV4(apk, idsig, cert, key, apkDigest)` —
  `.idsig` (V4Signature + verity tree, 1:1 AOSP `V4SchemeSigner`).
- `internal/v4/sign_test.go`: `TestSignV4_Hipp` (skip: TODO digest from v3 block).
- `cmd/wta-signapk`: `-v3`, `-v4` flags (pure Go).
- `internal/apksig.ComputeV2Digest` (exported wrapper, used by v4).

### TODO
- `TestSignV4_Hipp`: `apkDigest` must come from v3 signature block
  (`computeV2Digest` on final APK includes the signing block).

### Tests
- `TestV2Sign`, `TestV3Sign`, `TestV3Sign_NoRotation`, verity (4),
  v4 signature (5) — PASS. `TestSignV4_Hipp` — skip (TODO).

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
