# GOALS.md — wta (полный каталог + стратегия)

**wta — tool only.** Не `web-to-app`, не `docs/`, не `modules/`. Только APK-builder + подпись + inspect + diff + baseline.

## Принципы

- **Swiss knife for APK:** wta — инструмент для работы с APK (build/sign/inspect/diff/optimize/convert/decompile/…), не web-to-app, не Android-приложение.
- **CLI:** Go binary `bin/wta`; `bin/wta.apk` — zip (CLI + externals), не Android APK.
- **Termux package:** `pkg install wta` — основной канал (`https://x2v0.github.io/wta-repo/`); `gh release` — вторичный. Пакеты — только на GitHub; `make release` локально обновляет `x2v0/wta-repo` (`gh-pages`).
- **Платформы:** альфа — `aarch64` (Termux/Android). После — `linux/amd64` (WSL), `linux/arm64`, `darwin/amd64|arm64`, `windows/amd64`, `android/arm|amd64`. Externals — только доступные на платформе.
- **100% Go, без Gradle:** `wta build` + `wta sign` pure Go — альтернатива Android Studio.
- **Tool only:** `cmd/wta/` + `internal/` + `shells/go-webview/`. Никаких `docs/`, `modules/`, `sample-bundles/`, `scaffold`, `mtapi-debug`.
- **1:1 AOSP:** v2/v3/v3.1/v4 — порт `platform/tools/apksig` (Java → Go), без гаданий (#3, #10, #33).
- **Hipp (#27):** любая ошибка → тест. `TestV2Sign` — Hipp-style (`apksigner verify --verbose`).
- **`make check` (#41):** build + test одной командой.
- **100% Termux (#17):** `python3 - << 'PYEOF'` (#0), `~/tmp` (#17), `tee >(termux-clipboard-set)` (#38), без `head`/`tail` (#45).
- **Примеры — отдельно:** `x2v0/wta-examples` (`make test-all WTA_EXAMPLES=~/wta-examples`).

## Каталог команд (есть сейчас)

### Build / sign
- `wta build -c wta.yaml` — собрать APK (types: web/html/frontend/go/gallery/image/video/multiweb/custom/nodejs).
- `wta sign <apk> [--v1] [--v2] [--v3] [--v3.1 --lineage old.pem] [--v4] -ks release.pem` — подписать (pure Go, без JDK).
- `wta verify <apk>` — проверить подпись (apksigner verify).

### Inspect / diff / baseline
- `wta inspect <apk> [-v] [--json]` — manifest/abis/signing/alignment/elf/dex/zipBombs/icon.
- `wta inspect <apk> --security` — security findings (debuggable, cleartext, exported, allowBackup, targetSdk<33).
- `wta diff <a> <b> --security` — Hipp gate: exit 1 only on security regression.
- `wta inspect --diff <apk2>` — сравнить два APK (exit 1).
- `wta diff <a.apk> <b.apk> [--json] [--ignore p1,p2]` — field-by-field (exit 1).
- `wta baseline save <apk> --out b.json` — snapshot.
- `wta baseline compare <apk> b.json` — exit 1 на регрессию.
- `wta baseline list` — список baseline.
- `wta dump-manifest <apk>` — AXML → XML.
- `wta strings <apk> [--json]` — resources.arsc strings.
- `wta optimize <apk> --zipalign [--16k] [--check] [-o out.apk]` — pure Go zipalign.
- `wta convert <apk> --aab [-o out.aab] [--unsafe]` — APK → AAB (proto manifest + resources.pb).

### Validate / init / test
- `wta validate -c wta.yaml [--json] [--explain]` — 10 проверок + hints.
- `wta init -type <name> [-name -package -url] [--list] [--template <name>]` — шаблон `wta.yaml` (11 типов).
- `wta init --from-apk <apk>` — reverse-engineer APK into `wta.yaml`.
- `wta test <dir> [--json] [--filter <s>] [--list]` — прогон всех `*.yaml`.
- `wta types` — список supported types.

### Catalog / musl / doctor / version
- `wta submissions [--check] [--offline] [--repo-root .]` — modules/submissions.json.
- `wta modules [-repo .]` — modules/ catalog validate.
- `wta musl [--ndk <path>] [--abis a,b] [--work <dir>]` — musl libs (NDK).
- `wta doctor` — проверка окружения (SDK, tools).
- `wta version [--json] [--short]` — версия (+ commit, go, os/arch, built).

### Builtin templates (build)
- `--template builtin:minimal` → `shells/go-webview/shell_webview.apk` (~29 KB).
- `--template builtin:webview` → same.
- `--template builtin:headless` → WIP (error).

### Флаги build
- `-c <path>` — config.
- `-v` — verbose.
- `--json` — JSON output (stderr — techlogs).
- `--out <path>` — override output.path.
- `--template <path>` — override template.
- `--sign` / `--no-sign` — force sign / unsigned.

## Идеи (швейцарский нож — всё, что можно добавить)

### Подпись
| Команда | Что | Сложность |
|---|---|---|
| `wta sign --v3` | v3 (Android 9+) | ⭐⭐⭐ (✅ done) |
| `wta sign --v3.1` | v3.1 (rotation + lineage) | ⭐⭐⭐⭐ |
| `wta sign --v4` | v4 (`.idsig`, Android 11+) | ⭐⭐ (✅ done) |
| `wta sign --v1 --v2 --v3 --v4` | все схемы сразу | ⭐ (✅ done) |
| `wta verify --all` | проверка всех схем (v1-v4) | ⭐ |
| `wta sign --generate` | создать keystore (PKCS#12 / PEM) | ⭐ |
| `wta sign --backup` | экспорт keystore в base64 | ⭐ |
| `wta keystore list` | список keystore (`~/.config/w2a/`) | ⭐ |

### Inspect / security
| Команда | Что | Сложность |
|---|---|---|
| `wta inspect --security` | security scan (debuggable, cleartext, exported, allowBackup, backup rules) | ⭐⭐ (✅ done) |
| `wta inspect --permissions` | все разрешения + опасные (опасно/обычные) | ⭐ |
| `wta inspect --trackers` | известные SDK (analytics, ads) по DEX | ⭐⭐⭐ |
| `wta inspect --native` | ELF библиотеки, ABI, 16KB alignment | ⭐⭐ |
| `wta inspect --dex` | DEX методы / классы / пакеты | ⭐⭐ |
| `wta inspect --manifest` | полный AXML → XML | ⭐ |
| `wta inspect --cert` | cert chain (SHA-256, DN, expiry) | ⭐ |
| `wta inspect --size` | разбивка по типам (DEX, res, assets, lib) | ⭐ |
| `wta inspect --tree` | дерево APK | ⭐ |
| `wta inspect --pii` | PII в assets (email, phone, token) | ⭐⭐ |

### Diff / baseline (Hipp)
| Команда | Что | Сложность |
|---|---|---|
| `wta diff --security` | diff только security полей (debuggable, cleartext, ...) | ⭐ (✅ done) |
| `wta diff --size` | diff по размерам (что выросло) | ⭐ |
| `wta diff --permissions` | diff разрешений (добавлено / удалено) | ⭐ |
| `wta baseline save --security` | baseline security полей | ⭐ |
| `wta baseline compare --security` | exit 1 если security ухудшился | ⭐ |

### Optimize
| Команда | Что | Сложность |
|---|---|---|
| `wta optimize --zipalign` | zipalign (4 / 16K) | ⭐ (✅ done) |
| `wta optimize --strip` | удалить debug символы из `.so` | ⭐⭐ |
| `wta optimize --split` | split APK по ABI / density | ⭐⭐⭐ |
| `wta optimize --recompress` | пересжать resources.arsc (zopfli) | ⭐⭐⭐ |
| `wta optimize --minify` | R8 / ProGuard | ⭐⭐⭐⭐ |

### Convert / generate
| Команда | Что | Сложность |
|---|---|---|
| `wta convert --aab` | APK → AAB (Play Store) | ⭐⭐⭐ (✅ done) |
| `wta convert --apks` | APK → split APKs | ⭐⭐⭐ |
| `wta convert --pwa` | APK → PWA манифест | ⭐⭐ |
| `wta convert --zip` | APK → zip (F-Droid) | ⭐ |
| `wta init --from-apk` | APK → wta.yaml (обратная инженерия) | ⭐⭐⭐ (✅ done) |
| `wta init --from-pwa <url>` | URL → PWA → wta.yaml | ⭐⭐ |
| `wta init --icons` | генерация иконок (mipmap) из PNG/SVG | ⭐⭐ |

### Tools (разработчик)
| Команда | Что | Сложность |
|---|---|---|
| `wta axml <file>` | AXML → XML (есть `dump-manifest`) | ✅ |
| `wta arsc <file>` | resources.arsc → JSON | ⭐⭐ |
| `wta dex <file>` | DEX → classes list | ⭐⭐ |
| `wta elf <file>` | ELF info (PT_LOAD, static) | ⭐ |
| `wta unzip <apk>` | распаковать APK (safe, zip-slip) | ⭐ |
| `wta rezip <dir>` | собрать APK из директории | ⭐⭐ |

### Ecosystem / CI
| Команда | Что | Сложность |
|---|---|---|
| `wta serve` | HTTP API (`POST /build` → APK) | ⭐⭐ |
| `wta watch` | rebuild при изменении wta.yaml | ⭐⭐ |
| `wta doctor --fix` | авто-фикс (установить apksigner?) | ⭐⭐ |
| `wta env` | показать env (ANDROID_HOME, NDK) | ⭐ |

### Device (через mtapi, опционально)
| Команда | Что | Сложность |
|---|---|---|
| `wta install <apk>` | adb install | ⭐ |
| `wta install --rish` | rish install (Shizuku) | ⭐ |
| `wta logs <pkg>` | logcat по пакету | ⭐ |
| `wta run <pkg>` | launch + logcat | ⭐ |
| `wta screenshot <pkg>` | screenshot через adb | ⭐⭐ |

## 8 направлений (приоритет)

| # | Команда | Сложность |
|---|---|---|
| **1** | `wta sign --v3` | ⭐⭐⭐ ✅ |
| **2** | `wta sign --v3.1` | ⭐⭐⭐⭐ |
| **3** | `wta sign --v4` | ⭐⭐ ✅ |
| **4** | `wta inspect --security` | ⭐⭐ ✅ |
| **5** | `wta optimize --zipalign` | ⭐ ✅ |
| **6** | `wta diff --security` | ⭐ ✅ |
| **7** | `wta convert --aab` | ⭐⭐⭐ ✅ |
| **8** | `wta init --from-apk` | ⭐⭐⭐ ✅ |

## Ссылки

- **AOSP apksig:** `https://android.googlesource.com/platform/tools/apksig` (клон: `~/tmp/aosp-apksig`).
- **`x2v0/wta-examples`:** `https://github.com/x2v0/wta-examples` (примеры).
- **Релизы:** `https://github.com/x2v0/w2a/releases`.
- **`AGENTS.md` (deepsick):** `~/.deepsick/AGENTS.md` (`#-1`–`#47`).
- **`AGENTS.md` (w2a):** `~/w2a/AGENTS.md` (специфика `wta`).