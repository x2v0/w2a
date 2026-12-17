# Changelog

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


