# STEPS.md — 8 текущих (швейцарский нож)

## ⏳ 8 направлений

| # | Команда | Что | Сложность | Статус |
|---|---|---|---|---|
| **1** | `wta sign --v3` | v3 (Android 9+), 1:1 AOSP `V3SchemeSigner.java` | ⭐⭐⭐ | ✅ |
| **2** | `wta sign --v3.1` | v3.1 (rotation + lineage) | ⭐⭐⭐⭐ | ⏳ |
| **3** | `wta sign --v4` | v4 (`.idsig`, Android 11+) | ⭐⭐ | ⏳ (функционально; Hipp TODO) |
| **4** | `wta inspect --security` | security scan (debuggable, cleartext, exported, allowBackup) | ⭐⭐ | ⏳ |
| **5** | `wta optimize --zipalign` | zipalign (4 / 16K) | ⭐ | ⏳ |
| **6** | `wta diff --security` | Hipp-style (exit 1 если security ухудшился) | ⭐ | ⏳ |
| **7** | `wta convert --aab` | APK → AAB (Play Store) | ⭐⭐⭐ | ⏳ |
| **8** | `wta init --from-apk` | обратная инженерия APK → `wta.yaml` | ⭐⭐⭐ | ⏳ |

## Как ведём учёт

1. Каждый шаг — **отдельный** коммит (`git log --oneline`).
2. Каждый шаг — **`make check`** PASS.
3. Каждый шаг — **Hipp-test** (#27).
4. **AOSP** — источник правды (`~/tmp/aosp-apksig`).
5. **`x2v0/wta-examples`** — примеры (вне `w2a`).
