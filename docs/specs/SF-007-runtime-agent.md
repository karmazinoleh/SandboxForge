# SF-007 — Runtime Agent + образ sandbox-python

- Етап: 1 — Foundation
- Тип: новий функціонал
- Залежності: SF-003
- Статус: todo
- Дизайн: design.md §9

## Мета

Користувацький код виконується всередині sandbox через HTTP, контрольовано: окремі процеси, таймаути, збір виводу, жодних процесів-утікачів після таймауту чи скасування.

## Результати (DoD)

- [ ] `cmd/runtime-agent/main.go` — легкий HTTP-сервер :8080 всередині Pod з ендпоінтами design §9.1: `GET /health`, `GET /ready`, `POST /execute`, `GET /executions/{id}`, `POST /executions/{id}/cancel`, `GET /executions/{id}/logs`.
- [ ] `POST /execute` (JSON: language, code, timeout) → відповідь формату design §9.1 (executionId, status, exitCode, stdout, stderr).
- [ ] Код виконується окремим процесом у власній process group; таймаут/cancel убивають усю групу; після таймауту не лишається живих дочірніх процесів (тест).
- [ ] Execution limits (design §9.2): timeout на виконання, cap на розмір stdout/stderr з обрізанням, максимум 1 паралельна execution-сесія (v1), workspace `/workspace`.
- [ ] Образ `images/python` (Python 3.13 + Runtime Agent, мінімальний base) збирається; pod-шаблон із SF-003 використовує його; readiness probe → `/ready`.
- [ ] Ручна перевірка: port-forward → `POST /execute {"code": "print(2+2)"}` → stdout `"4\n"`.
- [ ] Unit-тести executor: успіх; таймаут; cancel; exit code ≠ 0; великий stdout (обрізання).

## Поза обсягом

Авторизація запитів (SN-003), node/go образи (Phase 5), MCP-виклики (Phase 5), pod-level обмеження поза limits Kubernetes — достатньо limits Pod + process-level timeout.
