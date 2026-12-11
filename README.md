# w2a — Android APK builder (100% on phone)

**Go CLI** для сборки APK из `wta.yaml` на телефоне (Termux). **Без** Gradle, **без** Android Studio, **без** JDK для подписи (v2 — pure Go). **Сборка** — **~20 сек**, **APK** — **29–77 КБ**.

## Что это

`w2a` — **инструмент** + **шаблоны** + **библиотека** для упаковки HTML/JS в Android APK. **Один** бинарник `wta` + **`wta-signapk`** (pure Go v2). **`make check`** — одна команда (build + test).

## Быстрый старт

```bash
# 1. Go (если нет)
pkg install golang

# 2. Клон + сборка
git clone https://github.com/x2v0/w2a.git
cd w2a
make build          # bin/wta + bin/wta-signapk
make check          # build + go test ./... (одна команда)

# 3. Собрать APK из wta.yaml
./bin/wta build -c wta.yaml

# 4. Подписать (внешний apksigner)
./bin/wta sign build/app.apk --v2

# 5. Подписать (pure Go, без apksigner/JDK)
./bin/wta-signapk -in build/app.apk -out build/app-signed.apk -keystore release.pem -v2
```

## Команды `wta`

```bash
wta build -c wta.yaml                    # Собрать APK
wta sign <apk> [--v2]                    # Подписать (apksigner CLI)
wta inspect <apk> [--json] [--diff <apk2>]  # manifest/abis/signing/alignment/elf/dex
wta inspect <apk> --security              # security findings (debuggable, cleartext, exported, allowBackup, targetSdk)
wta diff <a> <b> --security               # Hipp gate: exit 1 only on security regression
wta optimize <apk> --zipalign [--16k] [--check]  # pure Go zipalign (4K/16K, no build-tools)
wta convert <apk> --aab [-o out.aab] [--unsafe]  # APK -> AAB (proto manifest + resources.pb)
wta init --from-apk <apk>                 # reverse-engineer APK into wta.yaml
wta diff <a.apk> <b.apk> [--ignore p1,p2]  # Сравнить (exit 1 на diff)
wta dump-manifest <apk>                  # AXML → XML
wta baseline save|compare|list ...        # Snapshot + регрессия
wta strings <apk>                        # resources.arsc strings
wta validate -c wta.yaml [--explain]     # Проверить конфиг
wta init -type <name> [-list] [-template <name>]  # Шаблон wta.yaml
wta test <dir> [--json] [--filter <s>]   # Сборка/список *.yaml
wta submissions [--check] [--offline]    # modules/submissions.json
wta modules                              # modules/ catalog
wta musl [--ndk <path>]                  # musl libs (NDK)
wta doctor                              # SDK/tools check
wta verify <apk>                        # Verify signature
wta version                             # Версия
```

## Подпись

**`wta sign`** — **внешний** `apksigner` (CLI, JDK). **`wta-signapk`** — **pure Go** (`internal/apksig/`), **без** JDK.

**v1** (JAR) — **работает**. **v2** (APK Signature Scheme) — **работает** (**1:1** AOSP `V2SchemeSigner`/`V2SchemeVerifier`, `TestV2Sign` PASS, `apksigner verify --verbose` → `Verified using v2 scheme: true`). **v3/v3.1/v4** — **⏳**.

```bash
# Pure Go (без apksigner/JDK)
cd ~/w2a && ./bin/wta-signapk -in build/app.apk -out build/app-signed.apk -keystore release.pem -v2
```

## Архитектура

```text
w2a/
├── bin/
│   ├── wta              # Go CLI (build, inspect, diff, sign, ...)
│   └── wta-signapk      # pure Go v1+v2 signing (без apksigner/JDK)
├── cmd/
│   ├── wta/             # CLI (main.go + 20+ файлов)
│   └── wta-signapk/     # pure Go signing
├── internal/
│   ├── apksig/          # v1 + v2 (pure Go, 1:1 AOSP)
│   ├── apk/             # inspect (manifest/abis/signing/alignment/elf/dex)
│   ├── signing/         # apksigner CLI wrapper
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
make build              # bin/wta + bin/wta-signapk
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
