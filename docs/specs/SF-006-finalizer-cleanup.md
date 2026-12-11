# SF-006 — Finalizer та cleanup

- Етап: 1 — Foundation
- Тип: новий функціонал
- Залежності: SF-003
- Статус: todo
- Дизайн: design.md §4.4, §13

## Мета

Видалення завжди безпечне і повне: у будь-який момент життєвого циклу (навіть під час provisioning, навіть після crash оператора) cleanup завершується, ресурси не лишаються сиротами, finalizer не «залипає».

## Результати (DoD)

- [ ] Finalizer `sandboxforge.dev/cleanup` додається на першій reconcile, знімається лише після завершення cleanup.
- [ ] Шлях деліції за design §4.4: зупинити прийом виконань → відкликати credentials (v1: явний hook/placeholder для SN-003) → дочірні ресурси видалені/підтверджено відсутні → finalizer знято.
- [ ] Розділення механізмів design §4.4: `ownerReferences` — стандартний GC; finalizer — гарантія відкладених операцій.
- [ ] Видалення CR під час provisioning → Pod не лишається (випадок з design §13).
- [ ] Crash оператора всередині cleanup → після рестарту cleanup завершується (reconcile бачить DeletionTimestamp і повторює).
- [ ] Помилка кроку cleanup → finalizer НЕ знімається, retry з backoff (design §11.1 «Cleanup failure»).

## Поза обсягом

Відкликання реальних credentials (SN-003), artifact/session cleanup назовні Kubernetes (Phase 5), pool deallocation (Phase 3).
