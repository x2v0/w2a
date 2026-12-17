# AGENTS.md — w2a

**Специфика `w2a`** (сборка APK на телефоне). **Общие правила** — в [`~/deepsick/AGENTS.md`](../deepsick/AGENTS.md). **Этот файл** — **дополнение**, **не** **замена**.

## Общие правила
Все **`#-1`**, **`#0`**, **`#3`**, **`#12`**, **`#31`**, **`#33`**, **`#38`**, **`#45`**, **`#47`** — **из** `~/deepsick/AGENTS.md`. **Здесь** — **только** **`w2a`**.

## Среда (жёстко)
- **Только** `python3` для правок. **Запрещено:** `sed`, `awk`, `perl`, `cat > file`.
- **Только** `~/tmp`, **не** `/tmp`.
- **Только** `tee >(termux-clipboard-set)` для **любого** вывода. **Запрещено:** `head`, `tail`, `grep` (для вывода).
- **Сборка:** `make check` (**одна** команда). **Запрещено:** `go build && go test` (**две**).
- **Пакеты:** `pkg install`, **не** `apt`. **Запрещено:** `sudo`.

## Команды (точные)
- **Проверка:** `cd ~/w2a && make check 2>&1 | tee >(termux-clipboard-set)`.
- **Один тест:** `cd ~/w2a && go test ./internal/apksig/ -run TestV2Sign -v 2>&1 | tee >(termux-clipboard-set)`.
- **Сборка APK:** `cd ~/w2a && make apk 2>&1 | tee >(termux-clipboard-set)`.
- **Подпись:** `cd ~/w2a && ./bin/wta sign <apk> --v2 2>&1 | tee >(termux-clipboard-set)`.
- **Проверка подписи:** `apksigner verify --verbose <apk> 2>&1 | tee >(termux-clipboard-set)`.

## #31-ext — после расширения сигнатуры: go vet + go test (не go build)

**Правило (расширение `#31`, `~/deepsick/AGENTS.md`):** если расширил сигнатуру функции
(добавил параметр) — **всегда** `go vet ./... && go test ./...`, **не** только `go build ./...`.

**Почему:** `go build` компилирует **не** тестовые файлы и **не** ловит вызовы из
**других `.go` того же пакета** (только `go vet`/`go test`). Пример (сессия 2026-12-11):
`runInspectTo` 10→11 args (`showPII`), `diff.go:101` не поймали `go build`, поймали `go test`.

**Правило:** после `runInspectTo`/`SignFile`/любой экспортируемой сигнатуры —
`go vet ./... && go test ./... && make check`.

## External tools (Termux)

## bridge:file-share (future, goshell/deepsick)
FileProvider + FLAG_GRANT_READ_URI_PERMISSION + filename sanitizer. Not for wta (static); goshell/deepsick plugin.

**Не pure Go, `wta` вызывает через `exec.Command`:**

| Tool | `pkg` | Где | Fallback |
|---|---|---|---|
| `objcopy` / `strip` | `binutils` | `optimize --strip debug\|all` | нет (hint) |
| `termux-elf-cleaner` | `termux-elf-cleaner` | `optimize --strip android\|all` | нет (hint) |
| `apksigner` | `apksigner` | `inspect --signature`, `verify` | `wta sign` (pure Go) |
| `java` | `openjdk-17` | `apksigner`, `aapt2`, `d8` | `wta sign` (pure Go) |

**Проверка:** `wta doctor` → `pkg install <pkg>` для отсутствующих.
**Установка одной строкой:** `pkg install binutils termux-elf-cleaner apksigner openjdk-17`.

**Правило для агента:** перед `exec.Command(name, ...)` — `exec.LookPath(name)`, при отсутствии — **hint** `pkg install <pkg>` (не generic error). #13 — расширять, не заменять.

## External tools (Termux)

**Не pure Go, `wta` вызывает через `exec.Command`:**

| Tool | `pkg` | Где | Fallback |
|---|---|---|---|
| `objcopy` / `strip` | `binutils` | `optimize --strip debug\|all` | нет (hint) |
| `termux-elf-cleaner` | `termux-elf-cleaner` | `optimize --strip android\|all` | нет (hint) |
| `apksigner` | `apksigner` | `inspect --signature`, `verify` | `wta sign` (pure Go) |
| `java` | `openjdk-17` | `apksigner`, `aapt2`, `d8` | `wta sign` (pure Go) |

**Проверка:** `wta doctor` → `pkg install <pkg>` для отсутствующих.
**Установка одной строкой:** `pkg install binutils termux-elf-cleaner apksigner openjdk-17`.

**Правило для агента:** перед `exec.Command(name, ...)` — `exec.LookPath(name)`, при отсутствии — **hint** `pkg install <pkg>` (не generic error). #13 — расширять, не заменять.

## Триггеры (Skills)
- **Правка `internal/apksig/`** → **`read_skill("apksig-v2")`** (1:1 порт Java → Go).
- **Новый `MCP`-инструмент** → **`read_skill("mcp-tool")`** (схема, `inputSchema`, ошибки).
- **Сборка APK** → **`read_skill("apk-build")`** (`make apk`, `wta sign`, `apksigner verify`).

## Идеология (жёстко)
1. **`wta` is Swiss knife for APK** — инструмент для работы с APK (build/sign/inspect/diff/optimize/convert/decompile/…), не web-to-app, не Android-приложение, не «конструктор приложений».
2. **`wta` is CLI** — командная строка (Go binary `bin/wta`), не GUI, не Android-приложение. `bin/wta.apk` — zip (CLI + externals), не Android APK.
3. **`wta` is Termux package** — распространяется через `pkg install wta` (основной канал, `https://x2v0.github.io/wta-repo/`); `gh release` — вторичный. Сборка пакетов — только на GitHub; `make release` локально — обновляет `x2v0/wta-repo` (`gh-pages`).
4. **Платформы:** альфа — `aarch64` (Termux/Android). После альфы — `linux/amd64` (WSL — первый), `linux/arm64`, `darwin/amd64|arm64`, `windows/amd64`, `android/arm|amd64`. Externals — только доступные на платформе (`javajive` — pure Go, везде; Termux — полный набор).
5. **100% Go, без Gradle** — сборка APK на телефоне/ПК (`wta build` + `wta sign` pure Go), альтернатива Android Studio (для `custom` — JDK/SDK опционально).

## Приоритеты (сверху вниз)
1. **Корректность** (тесты, `apksigner verify`, `make check`). **Никогда** не «зелёный» тест на битом APK.
2. **Правила `AGENTS.md`** (`~/deepsick/AGENTS.md`, `#-1`–`#47`). **Если** правило мешает — **скажи**, **не** **обходи**.
3. **Стабильность API** (не ломать `wta`/`goshell`/`mtapi`).
4. **Минимальные изменения** (`#13`: расширять, не заменять).

**Если задача конфликтует с правилом — стоп (`#25`), объясни конфликт, жди решения.**

## Signature v2 (1:1 из AOSP apksig)
- **Источник правды:** **AOSP `platform/tools/apksig`** (Java) — **`V2SchemeSigner.java`**, **`V2SchemeVerifier.java`**, **`ApkSigningBlockUtils.java`**.
- **Порт** — **1:1**, **буквально** (`ChunkDigests`, `ChunkSupplier`, `computeOneMbChunkContentDigests`).
- **Запрещено:** угадывать LP-уровни / `sigAlg` / digest по байткоду `javap` (**15 итераций** — **провал**).
- **Проверка:** `TestV2Sign` (`apksigner verify --min-sdk-version 28 <apk>`) → **PASS**.

## История развития
**Перед** **новой** **сессией** — **`git log`** + **`CHANGELOG`** (`#47` в `~/deepsick/AGENTS.md`):
```bash
cd ~/w2a && git log --oneline -20 2>&1 | tee >(termux-clipboard-set)
cd ~/w2a && cat CHANGELOG.md 2>&1 | tee >(termux-clipboard-set)
cd ~/w2a && git status 2>&1 | tee >(termux-clipboard-set)
```
