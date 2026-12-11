# SF-010 — Базові Prometheus metrics

- Етап: 1 — Foundation
- Тип: новий функціонал
- Залежності: SF-004, SF-005
- Статус: todo
- Дизайн: design.md §12.1

## Мета

Платформу видно: скільки sandbox живе, як швидко вони стають Ready, де помилки reconciliation. Достатній мінімум, щоб відповісти на питання 1–4 design §12 хоча б числами.

## Результати (DoD)

- [ ] Operator віддає `/metrics` — підмножина design §12.1:
  - `sandbox_active_total`, `sandbox_pending_total` (gauge);
  - `sandbox_creation_duration_seconds` (histogram, від створення до Ready);
  - `sandbox_reconcile_duration_seconds` (histogram);
  - `sandbox_reconcile_errors_total`, `sandbox_expiration_total` (counter).
- [ ] Жодних labels `sandboxId`/`tenantId` — правило кардинальності design §12.1 (деталізація — traces/logs пізніше).
- [ ] Prometheus у kind скрейпить оператора (ServiceMonitor або static config).
- [ ] Ручна перевірка: після створення/деліції sandbox значення змінюються коректно.

## Поза обсягом

Metrics від Runtime Agent, tracing, Grafana dashboards, SLI/SLO (Phase 4).
