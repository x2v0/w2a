# STEPS.md — wta (ближайшие шаги)

## ✅ Закрыто (8 направлений + текущая сессия 2026-12-11)
- **1. `wta sign --v3`** — ✅ 1:1 AOSP (V3SchemeSigner).
- **2. `wta sign --v3.1`** — ✅ MVP (rotation + lineage, `138e1cd`).
- **3. `wta sign --v4`** — ✅ `.idsig` + Merkle tree (Hipp closed).
- **4. `wta inspect --security`** — ✅ `InspectSecurity` (debuggable/cleartext/exported).
- **5. `wta optimize --zipalign`** — ✅ pure Go (4K/16K).
- **6. `wta diff --security`** — ✅ Hipp gate (exit 1 on regression).
- **7. `wta convert --aab`** — ✅ MVP (proto manifest + resources.pb).
- **8. `wta init --from-apk`** — ✅ `initFromAPK`.
- **9. `wta inspect --permissions`** — ✅ классификация (dangerous/normal/signature/unknown) + JSON (`d58025d`).
- **10. `wta inspect --pii`** — ✅ assets scan (email/phone/AWS/AIza/token), masked (`d58025d`).
- **11. `fix(signing)`** — ✅ `Sign` facade (pure Go apksig v1/v2/v3/v4) + `Generate` (`415e30b`).
- **12. `decompile` / `dex2jar` / `inspect-javajive`** — ✅ javajive (pure Go) + `--jadx` (`de9f618`, `8ce9f7f`).
- **13. `inspect --root-detect`/`--ssl-pinning`/`--anti-debug`/`--emulator`/`--proxy`/`--frida-detect`/`--xposed-detect`/`--resources`** — ✅ (`6e30d2c`, `d3f52db`).
- **14. `serve`** — ✅ HTTP API `POST /build` -> APK (`6e30d2c`).
- **15. `decompile --jadx`/`--mode`/`--analysis-budget`/`--structured`** — ✅ (`de9f618`, session 3).
- **16. `jimage2jar` / `inspect-class` / `serial`** — ✅ javajive wrappers (session 3).
- **17. `optimize --split` / `convert --apks` / `modify` + `WriteAXML` fix** — ✅ (`2d3c722`, `ae92193`).

## ⏳ Next steps (швейцарский нож)

| # | Команда | Что | Сложность | `f < 1` |
|---|---|---|---|---|
| **1** | `wta install --rish` | install via Shizuku | ⭐ | да |
| **2** | `wta logs <pkg>` | logcat по пакету (нужен Shizuku) | ⭐ | да |
| **3** | `toc.pb` (protobuf) | полный APK Set (bundletool) | ⭐⭐⭐ | да |
| **4** | `deepsick` MCP | `/mcp` stateless HTTP 2026 (не `wta`) | ⭐⭐⭐⭐ | да |

## 📝 Принципы
- **Swiss knife for APK:** инструмент для работы с APK (не web-to-app, не Android-приложение).
- **CLI:** `bin/wta`; `bin/wta.apk` — zip (не Android APK).
- **Termux package:** `pkg install wta` — основной канал (`https://x2v0.github.io/wta-repo/`); `gh release` — вторичный.
- **Платформы:** альфа `aarch64`; после — `linux/amd64` (WSL), `linux/arm64`, `darwin`, `windows`, `android/arm|amd64`.
- **100% Go, без Gradle:** `wta build` + `wta sign` pure Go.
- **Hipp (#27):** любая ошибка → тест.
- **1:1 AOSP:** `~/tmp/aosp-apksig`.
- **`make check` (#41):** build + test.
