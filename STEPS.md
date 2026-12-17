# STEPS.md — wta (актуальные шаги)

**wta — Swiss knife for APK.** CLI (Go). Termux package (`pkg install wta`). Альфа — `aarch64`.

## ✅ Готово

- **`v0.2.0` release** — `gh release` (`.apk`, `.apk.sha256`, `.deb`, `.deb.sha256`), `x2v0/wta-repo` (`gh-pages`: `Packages`, `Packages.gz`, `wta.list`, `wta_0.2.0_aarch64.deb`) — **200** (`https://x2v0.github.io/wta-repo/`).
- **`pkg install wta`** — работает (`wta 0.2.0` в `wta-repo`).
- **`CI`** — success (`go vet` + `make check`).
- **`Release`** — success (`v0.2.0`).
- **`make pkg`** — `.deb` (`scripts/pkg.py`, `dpkg-deb`).
- **`make release`** — `apk` + `pkg` + `gh release` + `wta-repo` (`scripts/release_pages.py`).
- **Workflows** — `.github/workflows/ci.yml`, `release.yml` (`sha256` step).
- **Идеология** — Swiss knife for APK / CLI / Termux package (`AGENTS.md`, `GOALS.md`, `STEPS.md`, `README.md`).
- **Обнуление** — git history → 1 коммит (`3a17fa5`); теги/ветки/WebToApp-наследие удалены.
- **`Version`** — `0.2.0` (`cmd/wta/version.go`; ранее `4.5.0` — исправлено).
- **`v0.2.1`** — тег + `release.yml` + `make release` (`wta_0.2.1_aarch64.deb`, `Packages` `0.2.1`, `gh release` Latest).

## ⏳ Next (альфа → платформы)

1. **Платформы** — `linux/amd64` (WSL — первый), `linux/arm64`, `linux/arm`, `linux/386`, `darwin`, `windows`, `android/arm|amd64`.
2. **Платформы (после альфы):**
   - `linux/amd64` (WSL — **первый**), `linux/arm64`, `linux/arm`, `linux/386`;
   - `darwin/amd64`, `darwin/arm64`;
   - `windows/amd64`, `windows/arm64`;
   - `android/arm`, `android/amd64` (эмулятор).
   - `EXTERNALS` — условно (`ifeq ($(GOOS),android)` → Termux-пути; иначе — `$(PATH)`/`$(HOME)/go/bin`; `javajive` — pure Go, везде).
   - `wta.yml` `Architecture` — генерировать под целевую платформу.
3. **Сборка пакетов — только на GitHub** (CI). `make release` локально — проверка.
4. **`release.yml`** — `gh release` (вторичный); `wta-repo` — вручную (`make release`).

## 📝 Принципы
- **Swiss knife for APK:** инструмент для работы с APK (не web-to-app, не Android-приложение).
- **CLI:** `bin/wta`; `bin/wta.apk` — zip (не Android APK).
- **Termux package:** `pkg install wta` — основной канал (`https://x2v0.github.io/wta-repo/`); `gh release` — вторичный.
- **Платформы:** альфа `aarch64`; после — `linux/amd64` (WSL), `linux/arm64`, `darwin`, `windows`, `android/arm|amd64`.
- **100% Go, без Gradle:** `wta build` + `wta sign` pure Go.
- **Hipp (#27):** любая ошибка → тест.
- **1:1 AOSP:** `~/tmp/aosp-apksig`.
- **`make check` (#41):** build + test.
