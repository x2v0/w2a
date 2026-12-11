# EXTERNALS.md — external tools bundled in wta.apk

`wta` is a Go CLI. Some commands shell out to external tools
(`exec.Command`). `make apk` bundles them into `bin/wta.apk`
(zip: `wta` + `externals/`) so the release is self-contained.

| Tool | `pkg` | Where | Fallback in `wta` |
|---|---|---|---|
| `javajive` | `go install github.com/yaklang/javajive/cmd/javajive@latest` | decompile/dex2jar/inspect-javajive/jimage2jar/inspect-class/serial | **pure Go** (bundled in externals/) |
| `jadx` | `pkg install jadx` | `decompile --jadx` | `javajive` (pure Go) |
| `apktool` | `pkg install apktool` | `decompile --smali`, `build` (manifest patch) | — |
| `apksigner` | `pkg install apksigner` | `inspect --signature`, `inspect --cert-chain`, `verify` | `wta sign` (pure Go) |
| `objcopy`/`strip` | `pkg install binutils` | `optimize --strip debug\|all` | — |
| `termux-elf-cleaner` | `pkg install termux-elf-cleaner` | `optimize --strip android\|all` | — |
| `java` | `pkg install openjdk-17` | `apksigner`, `aapt2`, `d8` (if not pure Go) | `wta sign` (pure Go) |

**One-liner (Termux):** `pkg install binutils termux-elf-cleaner apksigner openjdk-17 apktool jadx`
**javajive (pure Go, no JDK):** `go install github.com/yaklang/javajive/cmd/javajive@latest`

**Self-contained release:** `make apk` copies the tools above into `bin/externals/`
and zips `bin/wta` + `bin/externals/` into `bin/wta.apk` (~30 MB).
`wta` calls `javajive` etc. by name; add `bin/externals/` to `PATH` or run from the
unzipped `wta.apk` directory.

**wta.apk is not an Android APK** — it is a zip of the CLI + externals.
