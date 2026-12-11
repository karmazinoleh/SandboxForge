# SandboxForge

Kubernetes-native платформа для створення, виконання та управління ізольованими середовищами (sandbox) для AI-агентів.
Ми будуємо не агента, а інфраструктуру, на якій можуть працювати тисячі агентів.

## Документація

| Шлях | Що це |
|------|-------|
| [`docs/design.md`](docs/design.md) | Повний технічний дизайн проєкту — єдина книга правди |
| [`docs/specs/README.md`](docs/specs/README.md) | Індекс атомарних специфікацій + правила процесу |
| `docs/specs/SF-*.md` | Етап 1 — Foundation (Phase 1: Core Operator), 11 специфікацій |
| `docs/specs/SN-*.md` | Етап 2 — Next (Phase 2: Security & Multi-Tenancy), 4 специфікації |

Фази 3–5 (Scheduling & Pool, Reliability & Observability, Platform Integration) є лише в backlog — на специфікації свідомо не розбиті (див. `docs/specs/README.md`).

## Як працювати зі специфікаціями

1. Відкрий `docs/specs/README.md`, вибери специфікацію з найменшим номером у статусі `todo`.
2. Реалізуй її до виконання **кожного** пункту DoD (Definition of Done).
3. Познач `done` в індексі, переходь до наступної.
4. Специфікації нового етапу деталізуються лише після завершення поточного.

_Створено: 2026-12-07_
