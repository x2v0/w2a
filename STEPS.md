# STEPS.md — wta (актуальные шаги)

**wta — Swiss knife for APK.** CLI (Go). Termux package (`pkg install wta`). Альфа — `aarch64`.

## ✅ Готово (HEAD `623fa69`)

- **Идеология** — закреплена: `AGENTS.md`, `GOALS.md`, `STEPS.md`, `README.md`.
- **`make pkg`** — `.deb` (`scripts/pkg.py`, `dpkg-deb`, `bin/wta_0.2.0_aarch64.deb`).
- **`make release`** — `apk` + `pkg` + `gh release` (`x2v0/w2a`) + `x2v0/wta-repo` (`gh-pages`: `Packages`, `Packages.gz`, `wta.deb`, `wta.list`) — `scripts/release_pages.py`.
- **Workflows** — `.github/workflows/ci.yml` (`make check`), `release.yml` (`make pkg` → `gh release`).
- **Обнуление** — git history → 1 коммит (`3a17fa5`), теги/ветки/WebToApp-наследие — удалены.
- **`make check`** — PASS.

## ⏳ Next (альфа → платформы)

1. **Проверка `make release`** — тег `v0.2.0`, `gh release`, `wta-repo` (`gh-pages`), `pkg install wta` на устройстве.
2. **Платформы (после альфы):**
   - `linux/amd64` (WSL — **первый**), `linux/arm64`, `linux/arm`, `linux/386`;
   - `darwin/amd64`, `darwin/arm64`;
   - `windows/amd64`, `windows/arm64`;
   - `android/arm`, `android/amd64` (эмулятор).
   - `EXTERNALS` — условно (`ifeq ($(GOOS),android)` → Termux-пути; иначе — `$(PATH)`/`$(HOME)/go/bin`; `javajive` — pure Go, везде).
   - `wta.yml` `Architecture` — генерировать под целевую платформу.
3. **Сборка пакетов — только на GitHub** (CI). `make release` локально — **проверка**.
4. **`release.yml`** — `gh release` (вторичный); `wta-repo` — **вручную** (`make release`).
5. **Теги** — `v0.2.0` (после проверки).

## 📝 Принципы
- **Swiss knife for APK:** инструмент для работы с APK (не web-to-app, не Android-приложение).
- **CLI:** `bin/wta`; `bin/wta.apk` — zip (не Android APK).
- **Termux package:** `pkg install wta` — основной канал (`https://x2v0.github.io/wta-repo/`); `gh release` — вторичный.
- **Платформы:** альфа `aarch64`; после — `linux/amd64` (WSL), `linux/arm64`, `darwin`, `windows`, `android/arm|amd64`.
- **100% Go, без Gradle:** `wta build` + `wta sign` pure Go.
- **Hipp (#27):** любая ошибка → тест.
- **1:1 AOSP:** `~/tmp/aosp-apksig`.
- **`make check` (#41):** build + test.
