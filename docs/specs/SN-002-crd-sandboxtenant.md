# SN-002 — CRD SandboxTenant + admission-політики

- Етап: 2 — Next
- Тип: новий функціонал
- Залежності: SN-001
- Статус: todo
- Дизайн: design.md §3.3

## Мета

Політики tenant — деклараційний контракт `SandboxTenant` (design §3.3), а не ручна конфігурація: дозволені runtimes/tools та ліміти перевіряються під час створення `AgentSandbox`, невідповідні запити відхиляються одразу.

## Результати (DoD)

- [ ] CRD `SandboxTenant` за design §3.3: `limits` (maxActiveSandboxes, maxCPU, maxMemory), `allowedRuntimes`, `allowedTools`; namespaced, один на tenant namespace.
- [ ] Перевірки в reconcile: `runtime.type ∉ allowedRuntimes` → `Accepted=False`, reason=ForbiddenRuntime; tool ∉ `allowedTools` → ForbiddenTool; Pod не створюється.
- [ ] Облік SN-001 (maxActiveSandboxes/maxCPU/maxMemory) читає ліміти з `SandboxTenant`, коли він є; без нього → лише namespace ResourceQuota (поведінка задокументована).
- [ ] Контролер `SandboxTenant` синхронізує ResourceQuota namespace зі своїми limits — джерело правди CRD (design §3.3: tenant-aware логіка понад ResourceQuota).
- [ ] envtest: заборонений runtime → відхилення з reason, без Pod; дозволений → provisioning.

## Поза обсягом

Admission webhook (валідація на рівні API замість reconcile-check) — покращення Phase 4; per-tool rate limits, billing (Phase 5).
