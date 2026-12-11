# SF-005 — Lifecycle: startup timeout, TTL, expiration

- Етап: 1 — Foundation
- Тип: новий функціонал
- Залежності: SF-004, SF-006
- Статус: todo
- Дизайн: design.md §4.3

## Мета

Sandbox не живе вічно: два незалежні таймери (startup timeout, execution TTL), стійкі до рестартів оператора — час не починається заново після відновлення.

## Результати (DoD)

- [ ] `startupTimeout`: не досяг Ready за час → `phase=Failed`, reason=StartupTimeout, запускається cleanup (шлях SF-006).
- [ ] `readyAt` фіксується один раз; `expiresAt = readyAt + ttl` обчислюється один раз і зберігається у status (design §4.3).
- [ ] Reconcile планується на `remainingTTL`; при `<= 0` — expiration: `Expiring` → деліція CR (finalizer гарантує cleanup).
- [ ] TTL переживає рестарт оператора: після рестарту `expiresAt` не пересувається (тест: штучно встановлений минулий `expiresAt` → reconcile видаляє).
- [ ] Джерело правди — збережений `expiresAt`, а не таймери (design §4.3: «не покладатися лише на таймери»); перевірка прострочених виконується кожною reconcile.
- [ ] `ttl` не задано → дефолт 30m (узгоджено з SF-002).

## Поза обсягом

Execution-сесії та їхні таймаути (SF-007), «м'який» Expiring з відмовою в нових операціях як окрема логіка — v1: деліція одразу після TTL (покращення пізніше).
