# SN-001 — Tenant namespaces, ResourceQuota, LimitRange

- Етап: 2 — Next (design §16, Phase 2: Security & Multi-Tenancy)
- Тип: перехід рівня (один користувач → multi-tenant платформа)
- Залежності: SF-011
- Статус: todo
- Дизайн: design.md §8, §14.1, §14.2

## Мета

Один tenant = один namespace з enforced межами: оператор працює лише в tenant namespaces, квоти рахуються з реальних CR (level-based), а не з приросту подій.

## Результати (DoD)

- [ ] Bootstrap-процес (окремий Makefile target / скрипт, НЕ контролер — design §14.2): створює `sandbox-tenant-<name>` з ResourceQuota, LimitRange, default-deny NetworkPolicy, міткою `sandboxforge.dev/tenant=true` та PSS restricted.
- [ ] Оператор читає лише namespaces із tenant-міткою (cache/label selector); решту кластера не бачить.
- [ ] Облік квот у reconcile: кількість активних sandbox + сума cpu/memory по CR у фазах Ready/Provisioning; перевищення → `Accepted=False`, reason=QuotaExceeded, Pod не створюється (design §11.1 «зрозумілий статус»).
- [ ] Облік level-based: після рестарту оператора суми збігаються з фактичним list CR (тест).
- [ ] envtest: tenant над квотою → status із reason, без Pod; під квотою → provisioning йде.

## Поза обсягом

CRD `SandboxTenant` (SN-002), спільні пули між tenant (Phase 3, нюанс design §8), створення namespaces самим оператором (свідомо поза ним — RBAC-гігієна).
