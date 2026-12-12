# SF-002 — CRD AgentSandbox: API та валідація

- Етап: 1 — Foundation
- Тип: новий функціонал
- Залежності: SF-001
- Статус: todo
- Дизайн: design.md §1, §3.1

## Мета

API-контракт платформи: користувач створює `AgentSandbox` через YAML; валідні запити приймаються, невалідні відхиляються admission із ясною причиною. Контролер нічого ще не створює — статус лишається порожнім до SF-003.

## Результати (DoD)

- [ ] `api/v1alpha1/agentsandbox_types.go`: spec-блоки за design §3.1 — `runtime` (type, version), `resources` (requests/limits: cpu, memory, ephemeralStorage), `lifecycle` (ttl, startupTimeout), `security` (isolation, networkProfile, readOnlyRootFilesystem), `tools.allowed`, `workspace.size`, `scheduling` (poolRef, priority).
- [ ] Status-підресурс за схемою design §3.1: `phase`, `observedGeneration`, `conditions`, `runtime` (podName, endpoint), `allocated`, `lifecycle` (createdAt, readyAt, expiresAt).
- [ ] CRD згенерований (`make manifests`) і встановлений; `kubectl apply -f config/samples/` приймає зразок із design §1.
- [ ] Admission-валідація: `runtime.type ∈ {python, node, go}` (enum); відсутні/негативні `ttl`, `startupTimeout`, `resources` → reject із человекочитаемою помилкою.
- [ ] Defaulting: `isolation: standard`, `networkProfile: restricted`, `readOnlyRootFilesystem: true`, `ttl: 10m`, `startupTimeout: 2m`.
- [ ] `+kubebuilder:printcolumn` для phase та expiresAt — видно у `kubectl get agentsandboxes`.
- [ ] Unit-тести defaulting/валідації: валідний зразок; невалідний runtime.type; відсутній ttl → дефолт 10m.

## Поза обсягом

Поведінка контролера (SF-003), `SandboxPool`/`SandboxTenant` (design §3.2–3.3; Етап 2), довільні користувацькі образи — свідомо заборонені в v1 (design §3.1).
