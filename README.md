# w2a — Android APK builder (100% on phone)

**Go CLI** для сборки APK из `wta.yaml` на телефоне (Termux). **Без** Gradle, **без** Android Studio, **без** JDK для подписи (v2 — pure Go). **Сборка** — **~20 сек**, **APK** — **29–77 КБ**.

## Идеология

1. **`wta` is Swiss knife for APK** — инструмент для работы с APK (build/sign/inspect/diff/optimize/convert/decompile/…), не web-to-app, не Android-приложение.
2. **`wta` is CLI** — Go binary `bin/wta`; `bin/wta.apk` — zip (CLI + externals), не Android APK.
3. **`wta` is Termux package** — `pkg install wta` (основной канал, `https://x2v0.github.io/wta-repo/`); `gh release` — вторичный.
4. **Платформы:** альфа — `aarch64` (Termux/Android); после — `linux/amd64` (WSL), `linux/arm64`, `darwin/amd64|arm64`, `windows/amd64`, `android/arm|amd64`.
5. **100% Go, без Gradle** — `wta build` + `wta sign` pure Go, альтернатива Android Studio.

## Что это

`w2a` — **инструмент** + **шаблоны** + **библиотека** для упаковки HTML/JS в Android APK. **Один** бинарник `wta` + **pure Go signing**. **`make check`** — одна команда (build + test).

## Установка (Termux, `pkg install wta`)

```bash
echo 'deb [trusted=yes] https://x2v0.github.io/wta-repo/ termux extras' > $PREFIX/etc/apt/sources.list.d/wta.list
pkg update && pkg install wta
```

Или вручную: `wta_0.2.0_aarch64.deb` из [releases](https://github.com/x2v0/w2a/releases).

---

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

## Externals (javajive, apksigner, ...)

См. [EXTERNALS.md](EXTERNALS.md). `make apk` бандлит `javajive`/`apksigner`/`objcopy`/
`strip`/`termux-elf-cleaner`/`apktool`/`jadx` в `bin/wta.apk` (`externals/`).

## Требования (Termux)

**Обязательно (1 строка):**
```bash
pkg install golang binutils termux-elf-cleaner apksigner openjdk-17
```

## Матрешка: 5 APK из одного репозитория (свой APK как шаблон)

`wta` умеет использовать **готовый APK** как шаблон: `template.apk: <path>`.
Это архитектура «Матрешка» из блога (x2v0, 2026-12-07): `base.apk` → `goRO.apk`
→ `goRW.apk` → `webRO.apk` → `webRW.apk`. Каждый следующий слой наследует
манифест/ресурсы предыдущего и добавляет свой `.so`/`.dex`.

```yaml
# wta-goRW.yaml
template:
  apk: build/goRO.apk   # готовый APK как шаблон
type: go
go:
  binary: build/server-rw
output:
  path: build/goRW.apk
```

```bash
# 1. Собрать базовый APK
./bin/wta build -c wta-goRO.yaml

# 2. Собрать следующий слой поверх него
./bin/wta build -c wta-goRW.yaml

# Или через CLI:
./bin/wta build -c wta.yaml --template build/goRO.apk
```

**Пример:** `x2v0/goshell` — 5 APK (base/goRO/goRW/webRO/webRW), 2.8 MB,
сборка < 2 мин на телефоне. `wta` уже умеет `template.apk` + `target.Prepare`.

**Важно:** шаблон — **свой** APK (ваш ключ/манифест). Модификация чужого APK
(DeepSeek, YouTube и т.п.) нарушает ToS и copyright; `wta` — tool only, не
cracker.

## Команды `wta`

```bash
wta build -c wta.yaml                    # Собрать APK
wta sign <apk> [--v1] [--v2] [--v3] [--v4] -ks release.pem  # Pure Go signing
wta inspect <apk> [-v] [--json] [--security]  # manifest/abis/signing/security
wta inspect <apk> [--security] [--permissions] [--pii] [--trackers]  # + --root-detect/--ssl-pinning/--anti-debug/--emulator/--proxy/--frida-detect/--xposed-detect/--resources
wta jimage2jar <lib/modules> -o out.jar     # JDK 9+ .jimage -> JAR (javajive, pure Go)
wta inspect-class <file.class>              # .class metadata (javajive, pure Go)
wta serial <tojson|fromjson> <file|->       # Java ObjectStream <-> JSON (javajive)
wta inspect <apk> --bridge/--bridge-risk/--file-provider/--sanitizer  # static JS-bridge audit (dex)
wta optimize <apk> --split abi|density|dex  # Split APK (writes <apk>-<part>.apk)
wta convert <apk> --apks [-o out.apks]      # Split APKs + empty toc.pb (MVP)
wta serve [-addr 127.0.0.1:8080] [-token X] # HTTP API POST /build -> APK
wta modify <apk> --debuggable/--cleartext -o out --yes  # OWN APK only
wta decompile <apk> [-o out] [--jadx] [--strict] [--mode compatibility|precision] [--analysis-budget N] [--structured]  # Java source (javajive/jadx)
wta dex2jar <apk> -o out.jar                 # DEX -> JAR (javajive, pure Go)
wta inspect-javajive <apk> [--no-disasm]     # Read-only JAR/DEX analysis (javajive, JSON)
wta serve [-addr 127.0.0.1:8080] [-token X]  # HTTP API: POST /build {config: <yaml>} -> APK
wta diff <a> <b> [--json] [--security]        # Compare (exit 1 on diff/regression)
wta optimize <apk> --zipalign [--16k]         # Pure Go zipalign
wta convert <apk> --aab [-o out.aab]          # APK -> AAB (Play Store)
wta init --from-apk <apk>                     # APK -> wta.yaml
wta init -type <name> [-list]                 # Шаблон wta.yaml
wta validate -c wta.yaml [--explain]          # Проверить конфиг
wta dump-manifest <apk>                       # AXML -> XML
wta baseline save|compare|list ...            # Регрессия
wta strings <apk>                             # resources.arsc strings
wta rebuild <apk> -o out.apk -ks release.jks  # Decompile, recompile, repack
wta logs [--pkg <pkg>] [--errors]             # Show logcat (no mtapi)
wta frida --class <name> --method <name>      # Generate Frida hook
wta cert --cn "My Cert" -o cert.pem -k key.pem # Generate self-signed cert
wta sbom <apk>                                # Detect known libs in DEX
wta test <dir> [--json] [--filter <s>]        # Сборка *.yaml
wta doctor                                    # SDK/tools check
wta verify <apk>                              # Verify signature
```

## Decompilation (1:1)
`wta decompile` использует `javajive` (pure Go) или `jadx` (Java) для получения читаемого Java-кода 1:1.

```bash
wta decompile build/app.apk -o build/src
wta decompile build/app.apk --jadx -o build/src
```
*Проверено на `goshell`: извлекаются `MainActivity.java`, `ServerService.java` и лямбды.*

## Cracking / Dynamic Analysis
- `wta logs` — чтение logcat (без mtapi, чистый Go).
- `wta patch` — патч Smali (MVP).
- `wta frida` — генерация хуков.
- `wta cert` — создание self-signed сертификатов.
- `wta sbom` — поиск библиотек в DEX.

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
