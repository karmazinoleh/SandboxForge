# SF-001 — Bootstrap Kubebuilder проєкту

- Етап: 1 — Foundation (design §16, Phase 1)
- Тип: перехід рівня (нуль → репозиторій, який збирається і розгортається)
- Залежності: —
- Статус: todo
- Дизайн: design.md §15, §5.2, §17

## Мета

Робочий скелет: Go/Kubebuilder-проєкт, який збирається, розгортається в kind і запускає порожній (no-op) контролер. Все інше будується на цьому фундаменті.

## Результати (DoD)

- [ ] Структура за орієнтиром design §15 (створюємо лише каталоги, які наповнені; порожніх не лишаємо): `cmd/`, `api/v1alpha1/`, `internal/controller/`, `config/`, `Makefile`, `go.mod`, `PROJECT`.
- [ ] `make build` збирає operator binary без помилок.
- [ ] `make kind-up` підіймає kind-кластер (kubeconfig-контекст перемкнено).
- [ ] `make deploy` розгортає оператора в namespace `sandbox-system`; pod переходить у Running (контролер без CRD — no-op, помилок у логах немає).
- [ ] `docs/decisions/ADR-001-kubernetes-api-as-source-of-truth.md` — чому reservation/allocation живуть у Kubernetes API, а не в зовнішній БД (design §5.2, §17).
- [ ] README: швидкий старт (kind → build → deploy), мапа репозиторію, посилання на `docs/design.md` та `docs/specs/`.

## Поза обсягом

CRD та бізнес-логіка (SF-002+), образи runtime (SF-007), CI, Helm (Phase 5).
