# Changelog

## 2026-12-17 — v0.2.2 (pkg paths + Version 0.2.1)

### Fixed
- `scripts/pkg.py`: полные Termux-пути в `.deb` — `./data/data/com.termux/files/usr/bin/wta`, `./data/data/com.termux/files/usr/share/wta/EXTERNALS.md` (было `./bin/wta` → `dpkg` → `/bin/wta` read-only; было `./data/bin/wta` → `$PREFIX/data/bin/wta`).
- `scripts/pkg.py`: `.sha256` (`bin/wta_<ver>_<arch>.deb.sha256`).
- `cmd/wta/version.go`: `Version = "0.2.1"` (было `0.2.0`).
- `STEPS.md`: актуализирован (v0.2.1 release, `pkg install wta` 0.2.1, пути, платформы).
- `.deb` в `wta-repo` — `dists/termux/extras/binary-aarch64/` (`Packages`, `Release` валидный `Date` RFC 2822, `Packages.xz` удалён).

### Notes
- `pkg install wta` — `0.2.1` (Termux, `$PREFIX/bin/wta`).
- `apt` — `Candidate: 0.2.1`, `Installed: 0.2.1`.
- `wta version` — `0.2.1` (Version), `0.2.0`? — **нет** (Version = 0.2.1).

## 2026-12-17 — v0.2.1 (Version fix)

### Fixed
- `cmd/wta/version.go`: `Version = "0.2.0"` (was `4.5.0` — pre-reset).
- `STEPS.md`: актуализирован (v0.2.0 release, wta-repo 200, CI/Release, pkg install, Version).

## 2026-12-17 — v0.2.0 (first release after reset)

### Added
- `make pkg` — `.deb` (`scripts/pkg.py`, `dpkg-deb`, `bin/wta_0.2.0_aarch64.deb`).
- `make release` — `apk` + `pkg` + `gh release` (`x2v0/w2a`) + `x2v0/wta-repo` (`gh-pages`: `Packages`, `Packages.gz`, `wta.deb`, `wta.list`) — `scripts/release_pages.py`.
- `.github/workflows/ci.yml` (`go vet` + `make check`), `release.yml` (`make pkg` → `sha256` → `gh release`).
- **Идеология** — Swiss knife for APK / CLI / Termux package (`pkg install wta`, `https://x2v0.github.io/wta-repo/`).
- **Платформы** — альфа `aarch64`; после — `linux/amd64` (WSL), `linux/arm64`, `darwin`, `windows`, `android/arm|amd64`.
- **git history** — обнулено → 1 коммит (`3a17fa5`), теги/ветки/WebToApp-наследие удалены.

### Fixed
- `internal/v4/signature.go`: `WriteTo(io.Writer) (int64, error)` — `go vet` clean (`sign.go`, `signature_test.go`).
- `release.yml`: `sha256` step before `gh release` (`no matches for *.sha256`).
- `v0.2.0` — re-tag на `6b05b94`, `gh release` опубликован (`.apk`, `.apk.sha256`, `.deb`, `.deb.sha256`).
- `wta-repo` — `Packages`/`wta.list`/`.deb` — **200** (`https://x2v0.github.io/wta-repo/`).

### Notes
- `CI` — success (`50103434242`), `Release` — success (`50125549449`).
- `pkg install wta` — проверено (Termux, `wta 0.2.0`).

## 2026-12-17 — ideology + Termux package (pkg/release) + workflows + platforms

### Added
- `AGENTS.md`, `GOALS.md`, `STEPS.md`, `README.md`: **Идеология** — wta is Swiss knife for APK; CLI; Termux package (`pkg install wta`, `https://x2v0.github.io/wta-repo/`); платформы (альфа `aarch64`, после — `linux/amd64`/WSL, `linux/arm64`, `darwin`, `windows`, `android/arm|amd64`); 100% Go без Gradle.
- `Makefile`: `pkg` (`dpkg-deb`, `wta_<ver>_<arch>.deb` из `wta.yml`), `release` (`apk` + `pkg` + `gh release` + push в `x2v0/wta-repo` `gh-pages`: `Packages`, `Packages.gz`, `wta.deb`, `wta.list`).
- `.github/workflows/ci.yml`: `go vet` + `make check` (Ubuntu, Go 1.22).
- `.github/workflows/release.yml`: `make pkg` + `make apk` (best-effort) → `gh release` (`.deb`, `.apk`, `.sha256`); `wta-repo` — вручную (`make release`).

### Notes
- `wta-repo` — отдельный репо `x2v0/wta-repo` (ветка `gh-pages`), Pages `https://x2v0.github.io/wta-repo/`. Сейчас пуст (`Packages` 404) — заполняется `make release`.
- `release.yml` — **только** `gh release` (вторичный). `wta-repo` — вручную (локально `GITHUB_TOKEN`/`gh`).
- `.github/` пересоздан: только `workflows/{ci,release}.yml` (WebToApp-наследие удалено в `28f17af`).
- `make check` PASS.


