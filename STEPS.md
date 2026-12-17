# STEPS.md — wta (актуальные шаги)

**wta — Swiss knife for APK.** CLI (Go). Termux package (`pkg install wta`). Альфа — `aarch64`.

## ✅ Готово

- **`v0.2.1` release** — `gh release` (`.apk`, `.apk.sha256`, `.deb`, `.deb.sha256`), `x2v0/wta-repo` (`gh-pages`: `dists/termux/extras/binary-aarch64/` — `Packages`, `Release`, `wta_0.2.1_aarch64.deb`) — **200** (`https://x2v0.github.io/wta-repo/`).
- **`pkg install wta`** — работает: `0.2.1` (Termux, `$PREFIX/bin/wta`).
- **`.deb` пути** — полные Termux-пути (`./data/data/com.termux/files/usr/bin/wta`, `./data/data/com.termux/files/usr/share/wta/EXTERNALS.md`).
- **`CI`** — success (`go vet` + `make check`), **`Release`** — success (`v0.2.1`).
- **`make pkg`** — `.deb` (`scripts/pkg.py`, `dpkg-deb`), **`make release`** — `apk` + `pkg` + `gh release` + `wta-repo` (`scripts/release_pages.py`).
- **Workflows** — `.github/workflows/ci.yml`, `release.yml` (`sha256` step).
- **Идеология** — Swiss knife for APK / CLI / Termux package (`AGENTS.md`, `GOALS.md`, `STEPS.md`, `README.md`).
- **Обнуление** — git history → 1 коммит (`3a17fa5`); теги/ветки/WebToApp-наследие удалены.
- **`Version`** — `0.2.1` (`cmd/wta/version.go`).

## ⏳ Next (альфа → платформы)

1. **Платформы** — `linux/amd64` (WSL — первый), `linux/arm64`, `linux/arm`, `linux/386`, `darwin`, `windows`, `android/arm|amd64`.
   - `EXTERNALS` — условно (`ifeq ($(GOOS),android)` → Termux-пути; иначе — `$(PATH)`/`$(HOME)/go/bin`; `javajive` — pure Go, везде).
   - `wta.yml` `Architecture` — генерировать под целевую платформу.
2. **Сборка пакетов — только на GitHub** (CI). `make release` локально — проверка.
3. **`release.yml`** — `gh release` (вторичный); `wta-repo` — вручную (`make release`).
4. **GUI frontend** — `x2v0/goshell` (потом).

## 📝 Принципы
- **Swiss knife for APK:** инструмент для работы с APK (не web-to-app, не Android-приложение).
- **CLI:** `bin/wta`; `bin/wta.apk` — zip (не Android APK).
- **Termux package:** `pkg install wta` — основной канал (`https://x2v0.github.io/wta-repo/`); `gh release` — вторичный.
- **Платформы:** альфа `aarch64`; после — `linux/amd64` (WSL), `linux/arm64`, `darwin`, `windows`, `android/arm|amd64`.
- **100% Go, без Gradle:** `wta build` + `wta sign` pure Go.
- **Hipp (#27):** любая ошибка → тест.
- **1:1 AOSP:** `~/tmp/aosp-apksig`.
- **`make check` (#41):** build + test.
