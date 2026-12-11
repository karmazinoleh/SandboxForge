# SF-009 — Тести рівнів 1–2: unit + envtest

- Етап: 1 — Foundation
- Тип: покращення (надійність regressions)
- Залежності: SF-002…SF-007 (свита росте разом з ними)
- Статус: todo
- Дизайн: design.md §13 (рівні 1–2)

## Мета

Ключова логіка автоматично перевірена на кожній зміні: алгоритми — unit-тестами, поведінка контролера — envtest. Failing-випадки обов'язкові, не лише happy path.

## Результати (DoD)

- [ ] Unit-тести: defaulting/валідація spec (SF-002); TTL-математика: readyAt/expiresAt/remaining, минулий expiresAt → деліція (SF-005); переходи фаз/conditions (SF-004); executor: таймаут, cancel, cap виводу (SF-007).
- [ ] envtest-свита — acceptance-підмножина design §13, реалізована у v1:
  - [ ] CR → Pod+Service існують, з ownerReferences.
  - [ ] Ідемпотентність: повторна reconcile без дублікатів і без churn статусу.
  - [ ] Деліція → finalizer cleanup проходить; деліція під час provisioning → без сиріт.
  - [ ] Конфлікт optimistic concurrency → requeue.
  - [ ] Startup timeout → Failed; TTL expiry → деліція.
  - [ ] Невалідний spec → Failed без нескінченного retry.
- [ ] Випадки «після рестарту контролера» покриті через властивість level-based reconcile: перевіряється, що reconcile не залежить від in-memory стану (envtest).
- [ ] `make test` зелений локально; setup envtest-бінарних описано у README.

## Поза обсягом

kind E2E (SF-011), chaos/load (Phase 4), мережеві проверки NetworkPolicy у реальному CNI (SF-008 e2e + SF-011).
