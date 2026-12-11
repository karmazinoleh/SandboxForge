# SF-003 — Reconciliation: створення Pod + Service

- Етап: 1 — Foundation
- Тип: новий функціонал
- Залежності: SF-002
- Статус: todo
- Дизайн: design.md §2.2, §4.2

## Мета

Ядро оператора: зі створеного CR детерміновано та ідемпотентно провіжується worker Pod + Service. Повторна reconcile та рестарт оператора не створюють дублікатів.

## Результати (DoD)

- [ ] `internal/controller/agentsandbox_controller.go`: watch `AgentSandbox`; імена дочірніх ресурсів детерміновані (`<name>-worker`), namespace — той самий, що в CR.
- [ ] Reconcile за level-based моделлю (design §4.2): GET-перевірка → створення лише відсутніх ресурсів; Pod + Service отримують `ownerReferences` на CR.
- [ ] Pod spec будується з `spec.resources`; образ мапиться з `runtime.type` через конфіг оператора (до SF-007 достатньо placeholder-образу з Python).
- [ ] Базовий securityContext (runAsNonRoot) у pod-шаблоні; повне зміцнення — SF-008.
- [ ] Optimistic concurrency: `apierrors.IsConflict` → requeue без panic/crash-loop.
- [ ] Рестарт оператора при наявному Pod: reconcile бачить існуючий Pod, не створює другий (acceptance design §13 «Перезапустити оператора»).

## Поза обсягом

Семантика Ready та повний статус (SF-004), TTL (SF-005), finalizer (SF-006), реальний runtime-образ (SF-007), scheduler/warm pool (Phase 3).
