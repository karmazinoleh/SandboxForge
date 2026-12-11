# SN-004 — RuntimeClass профілі ізоляції

- Етап: 2 — Next
- Тип: покращення (ізоляція недовіреного коду)
- Залежності: SF-008
- Статус: todo
- Дизайн: design.md §7.1, §14.4

## Мета

`security.isolation` — реальний перемикач, а не рядок у статусі: `standard` + `gvisor` (де інфраструктура дозволяє), з двома профілями розгортання (LocalDevelopment vs Kyma-compatible).

## Результати (DoD)

- [ ] `security.isolation ∈ {standard, gvisor}` валідація; `gvisor` → оператор виставляє `runtimeClassName` у Pod spec (design §7.1).
- [ ] Конфіг профілів кластера: перелік доступних RuntimeClass-імен; недоступний клас → `Accepted=False`, reason=RuntimeClassUnavailable (без падіння оператора).
- [ ] kind + gvisor: інсталяція runsc через RuntimeClass provider описана; якщо недоступно — задокументований fallback-профіль без gvisor (design §14.4: не припускати gvisor у будь-якому managed K8s).
- [ ] E2E: gvisor-sandbox виконує код і бачить runsc у `/proc/version` (якщо доступно), або ж протестовано шлях відхилення з ясним статусом.
- [ ] Kyma-compatible профіль: чеклист design §14.4 (RBAC, CNI, RuntimeClass, NetworkPolicy, storage, metrics) як документ + конфіг профілю.

## Поза обсягом

Kata/microVM (High Isolation, Phase 5+), автоматичний підбір профілю під кластер, egress FQDN proxy.
