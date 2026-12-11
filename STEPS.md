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

## ⏳ Next steps (швейцарский нож)

| # | Команда | Что | Сложность | `f < 1` |
|---|---|---|---|---|
| **1** | `wta optimize --strip` | debug-символы из `.so` (`debug/elf`) | ⭐⭐ | да |
| ~~2~~ | ~~`wta inspect --trackers`~~ | ~~analytics/ads SDK~~ | ~~⭐⭐⭐~~ | ✅ `internal/apk/trackers.go` |
| **3** | `wta serve` | HTTP API (`POST /build` → APK) | ⭐⭐ | да |
| **4** | `wta optimize --split` | split APK (ABI / density) | ⭐⭐⭐ | да |
| **5** | `wta convert --apks` | split APKs | ⭐⭐⭐ | да |
| **6** | `wta install --rish` | install via Shizuku | ⭐ | да |
| **7** | `wta logs <pkg>` | logcat по пакету | ⭐ | да |

## 📝 Принципы
- **Hipp (#27):** любая ошибка → тест.
- **1:1 AOSP:** `~/tmp/aosp-apksig`.
- **`make check` (#41):** build + test.
