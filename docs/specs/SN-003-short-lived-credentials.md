# SN-003 — Short-lived credentials для виконання коду

- Етап: 2 — Next
- Тип: покращення (безпека виконання коду)
- Залежності: SF-006, SF-007, SF-011
- Статус: todo
- Дизайн: design.md §7.4, §4.4

## Мета

Виконання коду доступне лише за короткоживучим scoped token, прив'язаним до sandbox; деліція → гарантоване відкликання. Довготривалі ключі не потрапляють у sandbox (design §7.4).

## Результати (DoD)

- [ ] Credential broker в операторі (`internal/security/credentials.go`): генерує per-sandbox token (32 байти random), зберігає у Secret у namespace CR; Pod монтує його.
- [ ] Runtime Agent вимагає `Authorization: Bearer` на ендпоінтах виконання (`/execute`, `/executions/*`); `/health`, `/ready` залишаються відкритими для kubelet probes.
- [ ] Token прив'язаний до sandbox (claim: ім'я sandbox) та обмежений у часі: агент відхиляє запити після `expiresAt` sandbox.
- [ ] Finalizer зі SF-006 виконує реальне відкликання: Secret видалено до зняття finalizer; помилка cleanup → retry (design §4.4).
- [ ] Тести: Pod отримує доступ з валідним token; деліція CR → Secret відсутній; минулий `expiresAt` → виконання відхилене.

## Поза обсягом

JWT/OIDC-інфраструктура, ротація token серед життя, token exchange для MCP Gateway (Phase 5), revocation list — v1: деліція Secret + перевірка часу достатньо.
