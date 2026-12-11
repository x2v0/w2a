# w2a — Android APK builder (100% on phone)

**Go CLI** для сборки APK из `wta.yaml` на телефоне (Termux). **Без** Gradle, **без** Android Studio, **без** JDK для подписи (v2 — pure Go). **Сборка** — **~20 сек**, **APK** — **29–77 КБ**.

## Что это

`w2a` — **инструмент** + **шаблоны** + **библиотека** для упаковки HTML/JS в Android APK. **Один** бинарник `wta` + **pure Go signing**. **`make check`** — одна команда (build + test).

## Быстрый старт

```bash
# 1. Go (если нет)
pkg install golang

# 2. Клон + сборка
git clone https://github.com/x2v0/w2a.git
cd w2a
make build          # bin/wta
make check          # build + go test ./... (одна команда)

# 3. Собрать APK из wta.yaml
./bin/wta build -c wta.yaml

# 4. Подписать (внешний apksigner)
./bin/wta sign build/app.apk --v2

# 5. Подписать (pure Go, без apksigner/JDK)
./bin/wta sign build/app.apk --v1 --v2 --v3 --v4 -ks release.pem -o build/app-signed.apk
```

## Требования (Termux)

**Обязательно (1 строка):**
```bash
pkg install golang binutils termux-elf-cleaner apksigner openjdk-17
```

## Требования (Termux)

**Обязательно (1 строка):**
```bash
pkg install golang binutils termux-elf-cleaner apksigner openjdk-17
```

**Внешние инструменты** (не pure Go; `wta` вызывает их через `exec.Command`):

| Tool | `pkg` | Где нужно | Fallback в `wta` |
|---|---|---|---|
| `objcopy` / `strip` | `binutils` | `optimize --strip debug\|all` | **нет** (ошибка + hint) |
| `termux-elf-cleaner` | `termux-elf-cleaner` | `optimize --strip android\|all` | **нет** (ошибка + hint) |
| `apksigner` | `apksigner` | `inspect --signature`, `verify` | `wta sign` (pure Go) — **есть** |
| `java` | `openjdk-17` | `apksigner`, `aapt2`, `d8` (если не pure Go) | `wta sign` (pure Go) — **есть** |
| `aapt2` / `d8` | `android-tools` | `wta build` (toolchain) | `wta optimize --zipalign` (pure Go) — **есть** |
| `git`, `make` | `git`, `make` | CI/release | — |

**Проверка:** `wta doctor` (показывает `pkg install <pkg>` для отсутствующих).

**Pure Go (без внешних tools):** `wta sign` (v1/v2/v3/v3.1/v4), `wta optimize --zipalign`, `wta inspect` (кроме `--signature`), `wta diff`, `wta convert --aab`.


**Внешние инструменты** (не pure Go; `wta` вызывает их через `exec.Command`):

| Tool | `pkg` | Где нужно | Fallback в `wta` |
|---|---|---|---|
| `objcopy` / `strip` | `binutils` | `optimize --strip debug\|all` | **нет** (ошибка + hint) |
| `termux-elf-cleaner` | `termux-elf-cleaner` | `optimize --strip android\|all` | **нет** (ошибка + hint) |
| `apksigner` | `apksigner` | `inspect --signature`, `verify` | `wta sign` (pure Go) — **есть** |
| `java` | `openjdk-17` | `apksigner`, `aapt2`, `d8` (если не pure Go) | `wta sign` (pure Go) — **есть** |
| `aapt2` / `d8` | `android-tools` | `wta build` (toolchain) | `wta optimize --zipalign` (pure Go) — **есть** |
| `git`, `make` | `git`, `make` | CI/release | — |

**Проверка:** `wta doctor` (показывает `pkg install <pkg>` для отсутствующих).

**Pure Go (без внешних tools):** `wta sign` (v1/v2/v3/v3.1/v4), `wta optimize --zipalign`, `wta inspect` (кроме `--signature`), `wta diff`, `wta convert --aab`.


## Команды `wta`

```bash
wta build -c wta.yaml                    # Собрать APK
wta sign <apk> [--v1] [--v2] [--v3] [--v4] -ks release.pem  # Pure Go signing
wta inspect <apk> [-v] [--json] [--security]  # manifest/abis/signing/security
wta diff <a> <b> [--json] [--security]        # Compare (exit 1 on diff/regression)
wta optimize <apk> --zipalign [--16k]         # Pure Go zipalign
wta convert <apk> --aab [-o out.aab]          # APK -> AAB (Play Store)
wta init --from-apk <apk>                     # APK -> wta.yaml
wta init -type <name> [-list]                 # Шаблон wta.yaml
wta validate -c wta.yaml [--explain]          # Проверить конфиг
wta dump-manifest <apk>                       # AXML -> XML
wta baseline save|compare|list ...            # Регрессия
wta strings <apk>                             # resources.arsc strings
wta test <dir> [--json] [--filter <s>]        # Сборка *.yaml
wta doctor                                    # SDK/tools check
wta verify <apk>                              # Verify signature
```

## Подпись

**`wta sign`** — **pure Go** (`internal/apksig/`), **v1/v2/v3/v3.1/v4**, **без** `apksigner`/JDK.

**v1** (JAR) — **работает**. **v2** (APK Signature Scheme) — **работает** (**1:1** AOSP `V2SchemeSigner`/`V2SchemeVerifier`, `TestV2Sign` PASS, `apksigner verify --verbose` → `Verified using v2 scheme: true`). **v3/v3.1/v4** — **⏳**.

```bash
# Pure Go (без apksigner/JDK)
cd ~/w2a && ./bin/wta sign build/app.apk --v1 --v2 --v3 --v4 -ks release.pem -o build/app-signed.apk
```

## Архитектура

```text
w2a/
├── bin/
│   ├── wta              # Go CLI (build, inspect, diff, sign, ...)
├── cmd/
│   ├── wta/             # CLI (main.go + 20+ файлов)
│ ├── internal/
│   ├── apksig/          # v1 + v2 + v3 + v3.1 (pure Go, 1:1 AOSP)
│   ├── apk/             # inspect (manifest/abis/signing/alignment/elf/dex)
│   ├── build/           # build (patches APK)
│   ├── modules/         # submissions.json + catalog validate
│   ├── musl/            # musl libs (NDK)
│   └── config/          # wta.yaml parser
├── shells/
│   └── go-webview/
│       └── shell_webview.apk  # 29 КБ, 0 разрешений
├── examples/            # wta.yaml (01-web, 02-html, ..., 15-wiki)
├── Makefile             # build, check, test, demo, wiki
└── CHANGELOG.md
```

## Сборка (Makefile)

```bash
make build              # bin/wta
make check              # build + go test ./...  (#41)
make test               # go test ./...
make test-v             # go test -v ./...
make fmt                # go fmt ./...
make vet                # go vet ./...
make clean              # rm -rf bin/
```

## Безопасность

- **Ноль разрешений** по умолчанию (даже `INTERNET`).
- Права — **явно** в `wta.yaml`: `permissions: add:`.
- **`MANAGE_EXTERNAL_STORAGE`** — **вырезан**.
- **v2-подпись** — **pure Go** (`internal/apksig/`), **1:1** AOSP.
- **`apksigner verify --verbose`** — **PASS** (`TestV2Sign`).

## Документация

- **[`AGENTS.md`](AGENTS.md)** — специфика `w2a` (среда, команды, триггеры, приоритеты, `Signature v2`).
- **[`CHANGELOG.md`](CHANGELOG.md)** — история версий.
- **Примеры:** [github.com/x2v0/wta-examples](https://github.com/x2v0/wta-examples) (`git clone` рядом, `wta build -c ~/wta-examples/01-web.yaml`).

## Лицензия

MIT.
