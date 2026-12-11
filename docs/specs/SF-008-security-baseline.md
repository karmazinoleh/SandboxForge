# SF-008 — Security baseline

- Етап: 1 — Foundation
- Тип: перехід рівня (довірений код → потенційно зловмисний за замовчуванням)
- Залежності: SF-003, SF-007
- Статус: todo
- Дизайн: design.md §7 (профіль Standard), §14.2

## Мета

Виконуваний код вважається потенційно зловмисним: hardened pod за замовчуванням, default-deny мережа, мінімальний RBAC оператора. Профіль isolation=Standard (design §7.1), архітектурно готовий до RuntimeClass (SN-004).

## Результати (DoD)

- [ ] Pod securityContext — повна таблиця design §7.2: runAsNonRoot, privileged=false, allowPrivilegeEscalation=false, capabilities drop ALL, seccompProfile RuntimeDefault, readOnlyRootFilesystem, automountServiceAccountToken=false, без hostPath/hostNetwork/hostPID.
- [ ] `/tmp` та workspace — emptyDir із розміром; `ephemeralStorage` limit діє.
- [ ] NetworkPolicy: default-deny egress для sandbox pods; дозволені лише DNS (+ MCP Gateway, коли з'явиться у Phase 5). FQDN-контроль — не через NetworkPolicy (design §7.3), egress proxy у Phase 5.
- [ ] e2e-перевірка: sandbox не може дістати інтернет (curl → timeout), DNS працює.
- [ ] Namespace з міткою `pod-security.kubernetes.io/enforce=restricted`: sandbox pods проходять restricted PSS.
- [ ] RBAC оператора: лише власні CRD + pods/services/configmaps/secrets/networkpolicies у робочих namespaces; жодного cluster-admin (design §14.2).
- [ ] `security.isolation` валідується; у v1 дозволено лише `standard` (gvisor → SN-004).

## Поза обсягом

gVisor/Kata (SN-004), egress FQDN proxy (Phase 5), credential broker (SN-003), admission webhook tenant-політик (SN-002).
