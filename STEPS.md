# STEPS.md — wta (ближайшие шаги)

## ✅ Закрыто (8 направлений)
- **1. `wta sign --v3`** — ✅ 1:1 AOSP (V3SchemeSigner).
- **3. `wta sign --v4`** — ✅ `.idsig` + Merkle tree (Hipp closed).
- **4. `wta inspect --security`** — ✅ `InspectSecurity` (debuggable/cleartext/exported).
- **5. `wta optimize --zipalign`** — ✅ pure Go (4K/16K).
- **6. `wta diff --security`** — ✅ Hipp gate (exit 1 on regression).
- **7. `wta convert --aab`** — ✅ MVP (proto manifest + resources.pb).
- **8. `wta init --from-apk`** — ✅ `initFromAPK`.

## ⏳ Next steps (швейцарский нож)

| # | Команда | Что | Сложность |
|---|---|---|---|
| **1** | `wta sign --v3.1` | v3.1 (rotation + lineage) | ⭐⭐⭐⭐ |
| **2** | `wta inspect --trackers` | analytics/ads SDK (по DEX) | ⭐⭐⭐ |
| **3** | `wta inspect --permissions` | разрешения (опасные / обычные) | ⭐ |
| **4** | `wta inspect --pii` | PII в assets (email, phone, token) | ⭐⭐ |
| **5** | `wta optimize --strip` | удалить debug символы из `.so` | ⭐⭐ |
| **6** | `wta optimize --split` | split APK (ABI / density) | ⭐⭐⭐ |
| **7** | `wta convert --apks` | split APKs | ⭐⭐⭐ |
| **8** | `wta serve` | HTTP API (`POST /build` → APK) | ⭐⭐ |
| **9** | `wta install --rish` | install via Shizuku | ⭐ |
| **10** | `wta logs <pkg>` | logcat по пакету | ⭐ |

## 📝 Принципы
- **Hipp (#27):** любая ошибка → тест.
- **1:1 AOSP:** `~/tmp/aosp-apksig`.
- **`make check` (#41):** build + test.
