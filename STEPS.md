# STEPS.md — 8 текущих (швейцарский нож)

## ⏳ 8 направлений

| # | Команда | Что | Сложность | Статус |
|---|---|---|---|---|
| **1** | `wta sign --v3` | v3 (Android 9+), 1:1 AOSP `V3SchemeSigner.java` | ⭐⭐⭐ | ✅ |
| **2** | `wta sign --v3.1` | v3.1 (rotation + lineage) | ⭐⭐⭐⭐ | ⏳ |
| **3** | `wta sign --v4` | v4 (`.idsig`, Android 11+) | ⭐⭐ | ✅ (Hipp closed, `ExtractV3ApkDigest`) |
| **4** | `wta inspect --security` | security scan (debuggable, cleartext, exported, allowBackup) | ⭐⭐ | ⏳ |
| **5** | `wta optimize --zipalign` | zipalign (4 / 16K) | ⭐ | ⏳ |
| **6** | `wta diff --security` | Hipp-style (exit 1 если security ухудшился) | ⭐ | ⏳ |
| **7** | `wta convert --aab` | APK → AAB (Play Store) | ⭐⭐⭐ | ⏳ |
| **8** | `wta init --from-apk` | обратная инженерия APK → `wta.yaml` | ⭐⭐⭐ | ⏳ |


## 🚀 Next steps (new session)

**Quota 7** — **мало**. **Следующая** **сессия** — **начинать** **с**:

1. **`cat`** **`STEPS.md`** **+** **`CHANGELOG.md`** (#47).
2. **`make check`** — **убедиться**, **что** **PASS**.
3. ~~**A.** **v4 Hipp**~~ — ✅ **закрыто** (`ExtractV3ApkDigest`, 1:1 AOSP).
4. **B.** **`wta inspect --security`** — **⭐⭐**, **1** **сессия**: **`--security`** **флаг** → **`debuggable`**, **`cleartext`**, **`exported`**, **`allowBackup`**, **`backupRules`**, **`networkSecurityConfig`**.
5. **C.** **`wta optimize --zipalign`** — **⭐**, **1** **сессия**: **`zipalign`** 4/16K (**свой** **Go** **или** **внешний**).
6. **D.** **`wta diff --security`** — **⭐**, **1** **сессия**: **Hipp** (**exit 1**, **если** **security** **ухудшился**).
7. **E.** **`wta convert --aab`** — **⭐⭐⭐**, **сложно** (**BundleTool**).
8. **F.** **`wta init --from-apk`** — **⭐⭐⭐**, **сложно** (**AXML/ARSC** → **YAML**).

**Принципы** (#18):
- **`internal/verity`** — **общий** **примитив** (**`inspect --verity`**).
- **`internal/v4`** — **structs** **+** **sign** (**Hipp** **TODO**).
- **v3** — **закрыто**.
- **v4** — **функционально** (**Hipp** **TODO**).

**AOSP** — **источник** **правды** (`~/tmp/aosp-apksig`).
**Примеры** — **`x2v0/wta-examples`**.

## Как ведём учёт

1. Каждый шаг — **отдельный** коммит (`git log --oneline`).
2. Каждый шаг — **`make check`** PASS.
3. Каждый шаг — **Hipp-test** (#27).
4. **AOSP** — источник правды (`~/tmp/aosp-apksig`).
5. **`x2v0/wta-examples`** — примеры (вне `w2a`).
