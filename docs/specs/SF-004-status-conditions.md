# SF-004 — Status: phase, conditions, observedGeneration

- Етап: 1 — Foundation
- Тип: новий функціонал
- Залежності: SF-003
- Статус: todo
- Дизайн: design.md §3.1, §4.1

## Мета

Статус правдиво відображає реальний стан і не оновлюється без фактичної зміни. Користувач бачить не просто «Running», а що відбувається з ресурсом.

## Результати (DoD)

- [ ] Фази — MVP-підмножина design §4.1: `Pending → Provisioning → Ready | Failed | Terminating/Expired` (Queued/Allocating додаються разом зі scheduler у Phase 3).
- [ ] Conditions за design §3.1: `Accepted` (reason: ValidConfiguration / InvalidConfiguration), `Ready` (reason: SandboxAvailable / StartupTimeout), з `lastTransitionTime`; `observedGeneration` оновлюється.
- [ ] `Ready=True` ставиться лише коли Pod пройшов readiness probe (до SF-007 — відповідна pod condition; після — `/ready` агента).
- [ ] `status.runtime.podName` та `endpoint` заповнені при готовності.
- [ ] Немає churn: повторна reconcile без змін не робить жодного оновлення Status (перевірка: дві reconcile поспіль → не більше одного write).
- [ ] Невалідна конфігурація → `phase=Failed` + condition із reason; без нескінченного retry (design §11.3).

## Поза обсягом

Тайминги TTL (SF-005), метрики поверх статусу (SF-010), окрема інформація про execution-сесії (SF-007, потім Phase 5).
