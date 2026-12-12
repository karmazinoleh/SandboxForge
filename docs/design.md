# SandboxForge — технічний дизайн

> **Статус:** design v1 · 2026-12-07
> **Роль документа:** єдине джерело правди проєкту. Атомарні специфікації в `docs/specs/` посилаються на розділи через `§<номер>`.
> **Умовна позначка:** формулювання «я б…» — усвідомлене рішення з trade-offs, а не випадкова звичка.

## Зміст

- §0. Ідея та інженерна мета
- §1. Що саме повинна робити система
- §2. Загальна архітектура
- §3. Kubernetes API: які CRD створюємо
- §4. Sandbox Lifecycle: головна машина станів
- §5. Scheduler: власний механізм розподілу ресурсів
- §6. Warm Pool: швидке виділення готових середовищ
- §7. Security: найсерйозніша частина платформи
- §8. Multi-Tenancy
- §9. Execution Runtime: що відбувається всередині Pod
- §10. MCP Integration
- §11. Reliability Engineering
- §12. Observability
- §13. Testing Strategy
- §14. Deployment у Kubernetes та SAP Kyma
- §15. Структура GitHub Repository
- §16. Roadmap реалізації
- §17. Що зробить цей проєкт сильним для Kyma
- §18. Перша версія: MVP-обсяг
- §19. Пріоритети

---

## §0. Ідея та інженерна мета

Проєкт — власна **Kubernetes-native платформа для створення, виконання та управління ізольованими середовищами для AI-агентів**. Робоча назва — `SandboxForge`.

Головна ідея: зовнішня система (LLM-агент, MCP-клієнт або звичайний API-клієнт) може запросити тимчасове середовище, виконати в ньому код, використати дозволені інструменти, отримати результати, а після завершення роботи середовище автоматично знищується.

Тобто ми будуємо **не AI-агента, а інфраструктуру, на якій можуть працювати тисячі таких агентів**.

Орієнтир із зовнішнього світу: OpenKruise KruiseAgents (openkruise.io) — існуюча реалізація подібної ідеї. Наш проєкт — власна, самостійна реалізація з фокусом на інженерну глибину.

**Основні можливості платформи:**

- Створення ізольованих execution environments.
- Підтримка Python, Node.js та Go.
- Керування ресурсами та scheduling.
- Інтеграція з MCP tools.
- Network isolation та security policies.
- Автоматичне управління життєвим циклом.
- Warm pool для зменшення часу запуску.
- Multi-tenancy та resource quotas.
- Observability та fault recovery.

**Інженерна мета проєкту:**

> Побудувати розподілену систему, яка приймає декларативні запити на створення sandbox, планує їх розміщення, забезпечує ізоляцію, підтримує бажаний стан інфраструктури та автоматично відновлюється після відмов компонентів.

Це головна тема всього проєкту.

---

## §1. Що саме повинна робити система

Типовий сценарій. У LLM-агента є завдання:

«Проаналізуй цей CSV-файл, напиши Python-скрипт, побудуй статистику та поверни результат».

Агенту потрібно:

- запустити Python;
- встановити або використати необхідні бібліотеки;
- отримати доступ до конкретного файлу;
- виконати код;
- зберегти результат;
- повернути його через API.

Не можна просто запустити Python на сервері, де працює сам агент. Тому агент звертається до SandboxForge:

```
POST /api/v1/sandboxes
```

Платформа створює `AgentSandbox`, після чого Kubernetes Operator:

1. Перевіряє запит.
2. Перевіряє квоти користувача.
3. Визначає доступний execution worker.
4. Виділяє або створює Pod.
5. Налаштовує мережеві політики.
6. Надає обмежені credentials.
7. Чекає готовності середовища.
8. Повертає endpoint для виконання коду.

Коли агент завершує роботу, він може видалити sandbox самостійно. Якщо ні — оператор зробить це після закінчення TTL.

### Приклад того, як це виглядатиме для користувача

```yaml
apiVersion: sandbox.sandboxforge.dev/v1alpha1
kind: AgentSandbox
metadata:
  name: python-analysis-001
  namespace: tenant-oleg
spec:
  runtime:
    type: python
    version: "3.13"

  resources:
    requests:
      cpu: "250m"
      memory: "256Mi"
    limits:
      cpu: "1"
      memory: "512Mi"
      ephemeralStorage: "1Gi"

  lifecycle:
    ttl: "30m"
    startupTimeout: "2m"

  security:
    isolation: "gvisor"
    networkProfile: "restricted"
    readOnlyRootFilesystem: true

  tools:
    allowed:
      - csv-reader
      - file-storage
      - statistics

  workspace:
    size: "512Mi"
```

Це приклад бажаного API, а не остаточна схема CRD. Ми ще визначимо, які поля повинні бути обов'язковими, незмінними або прив'язаними до окремих політик.

---

## §2. Загальна архітектура

Я б розділив платформу на Control Plane і Execution Plane.

Це важливе архітектурне рішення: компонент, який приймає рішення про створення та керування sandbox, не повинен бути тим самим середовищем, яке виконує довільний користувацький код.

```
External clients (LLM Agents, MCP Clients)
        |  REST API / Kubernetes API
        v
+------------------ CONTROL PLANE ------------------+
| Sandbox API ......... authentication, validation   |
| Kubernetes CRDs ...... desired state and status    |
| Sandbox Controller ... lifecycle & reconciliation  |
| Scheduler ............ placement & allocation      |
| Pool Manager ......... warm worker management      |
| Security Manager ..... isolation and policies      |
+---------------------------------------------------+
        |                        |
        v                        v
+---- EXECUTION PLANE ----+   Спільна інфраструктура:
| Sandbox Worker A        |   MCP Gateway
|   python runtime        |   Artifact Storage
| Sandbox Worker B        |   Prometheus
|   node runtime          |   OpenTelemetry
| Sandbox Worker C        |
|   go runtime            |
| Sandbox Worker N        |
|   isolated workload     |
+-------------------------+
```

### §2.1 Control Plane

Це інтелектуальна частина системи. Вона не виконує користувацький код. Її завдання — управляти інфраструктурою.

| Компонент          | Відповідальність               |
| ------------------ | ------------------------------ |
| Sandbox Controller | Життєвий цикл sandbox          |
| Scheduler          | Розміщення sandbox             |
| Pool Manager       | Пул підготовлених Pod-ів       |
| Security Manager   | Політики безпеки               |
| Tenant Manager     | Квоти та ізоляція користувачів |
| API Gateway        | Прийом зовнішніх запитів       |

Не потрібно реалізовувати кожен із них як окремий Deployment. На першому етапі це можуть бути окремі Go-пакети в одному operator binary. Важливо розділяти відповідальності в коді, а не штучно множити мікросервіси.

### §2.2 Execution Plane

Це середовище, у якому реально виконується код. Кожен sandbox отримує:

- власний runtime;
- власний workspace;
- CPU та memory limits;
- обмежений мережевий доступ;
- окрему identity;
- тимчасові credentials;
- встановлений execution timeout.

Для першої версії **один sandbox = один Pod**. Це дасть зрозумілу модель управління. Пізніше можна дослідити multi-container sandbox, sidecar runtime, microVM.

### §2.3 MCP Gateway

Я б зробив його окремим компонентом, а не функціональністю самого оператора. Його завдання — бути посередником між sandbox і дозволеними MCP tools.

```
Sandbox
   |  authenticated request
   v
MCP Gateway
   |
   +---- CSV Reader
   +---- File Storage
   +---- Internal API
   +---- Statistics Service
```

Sandbox не повинен мати довільний доступ до всіх MCP-серверів. Gateway перевіряє:

- чи має цей sandbox право використовувати tool;
- чи належить запит правильному tenant;
- чи не перевищений rate limit;
- чи не закінчився credential;
- чи відповідає запит дозволеним scope.

Це дозволить не зберігати довготривалі credentials сторонніх сервісів усередині sandbox.

---

## §3. Kubernetes API: які CRD створюємо

Це одна з найважливіших частин проєкту. Я б не починав із великої кількості CRD — краще невелика, але добре спроєктована API-модель. На початковому етапі достатньо двох основних ресурсів; `SandboxTenant` — на другому етапі.

### §3.1 AgentSandbox

Основний CRD. Описує одне середовище виконання. `spec` розділений на логічні блоки:

| Блок       | Поля                      | Призначення       |
| ---------- | ------------------------- | ----------------- |
| Runtime    | type, version             | Python, Node, Go  |
| Resources  | requests, limits          | CPU, RAM, storage |
| Lifecycle  | ttl, startupTimeout       | Час життя         |
| Security   | isolation, networkProfile | Ізоляція          |
| Tools      | allowed                   | MCP capabilities  |
| Workspace  | size, persistence         | Файлова система   |
| Scheduling | poolRef, priority         | Розміщення        |

**Важливо:** не дозволяти користувачу передавати довільний Docker image у першій версії. Інакше одразу доведеться вирішувати проблеми довіри до образів, image pull secrets та supply chain security. Замість цього оператор використовує заздалегідь визначені runtime images або `SandboxTemplate`.

**Status** повинен показувати не просто `Running`, а те, що реально відбувається з ресурсом:

```yaml
status:
  phase: Ready
  observedGeneration: 1

  conditions:
    - type: Accepted
      status: "True"
      reason: ValidConfiguration
    - type: Scheduled
      status: "True"
      reason: WorkerAllocated
    - type: Ready
      status: "True"
      reason: SandboxAvailable

  runtime:
    podName: python-analysis-001-worker
    endpoint: http://python-analysis-001:8080

  allocated:
    pool: python-standard
    workerID: worker-123

  lifecycle:
    createdAt: "2026-12-06T18:00:00Z"
    readyAt: "2026-12-06T18:00:05Z"
    expiresAt: "2026-12-06T18:30:05Z"
```

`phase` — зручне відображення загального стану, `conditions` — детальна інформація про аспекти системи.

Обов'язково:

- `observedGeneration`;
- `lastTransitionTime`;
- зрозумілі `reason` та `message`;
- відсутність постійних непотрібних оновлень Status.

### §3.2 SandboxPool

Описує пул підготовлених worker-ів:

```yaml
apiVersion: sandbox.sandboxforge.dev/v1alpha1
kind: SandboxPool
metadata:
  name: python-standard
  namespace: tenant-oleg
spec:
  runtime:
    type: python
    version: "3.13"

  replicas:
    minReady: 2
    desired: 3
    maxReady: 5

  resources:
    requests:
      cpu: "250m"
      memory: "256Mi"
    limits:
      cpu: "1"
      memory: "512Mi"

  scaling:
    scaleUpThreshold: 80
    scaleDownIdleTimeout: "5m"
```

Функції:

- підтримувати бажаний розмір пулу;
- створювати нові warm workers;
- знищувати зайві;
- відновлювати пул після відмов;
- не допускати over-allocation;
- вести статистику використання.

Пізніше можна додати: пріоритети пулів; різні security profiles; node affinity; autoscaling залежно від queue depth; runtime-specific pools.

### §3.3 SandboxTenant — наступний CRD

Додається на другому етапі. Відповідає за правила використання платформи окремим tenant:

```yaml
spec:
  limits:
    maxActiveSandboxes: 10
    maxCPU: "8"
    maxMemory: "8Gi"

  allowedRuntimes:
    - python
    - node

  allowedTools:
    - csv-reader
    - file-storage
```

Зверни увагу: Kubernetes `ResourceQuota` сама по собі не замінить логіку tenant-aware scheduling. Вона обмежує ресурси в межах namespace, а наш оператор повинен також враховувати активні резервування та ресурси warm pool.

---

## §4. Sandbox Lifecycle: головна машина станів

Це найважливіша інженерна частина проєкту.

Оператор повинен не реагувати на окремі команди на кшталт «створи Pod», «видали Pod», «перезапусти Pod». Він повинен постійно приводити реальний стан системи до стану, описаного в CRD.

Приклад: користувач створив `AgentSandbox`, але оператор впав після створення Pod. Після перезапуску він повинен самостійно зрозуміти, що Pod вже існує, перевірити його конфігурацію та продовжити роботу. Саме це і є **reconciliation**.

### §4.1 Lifecycle states

1. **Pending** — CRD створений, оператор отримав запит.
2. **Validating** — перевірка конфігурації, tenant quotas, runtime, дозволених tools.
3. **Queued** — запит очікує доступного worker або ресурсів.
4. **Allocating** — Scheduler резервує ресурси або worker із pool.
5. **Provisioning** — створення необхідних Kubernetes resources та налаштування sandbox.
6. **Ready** — Pod доступний, runtime пройшов readiness check, credentials видані.
7. **Running** — виконується код або активна сесія.
8. **Expiring** — час життя закінчується, нові операції не приймаються.
9. **Terminating** — зупинка runtime, відкликання credentials, cleanup.
10. **Expired / Failed** — кінцевий стан із відповідною причиною.

Важлива деталь: `Ready` і `Running` не обов'язково окремі значення `phase`. Я б використовував:

- `phase` для загального життєвого стану;
- `conditions` для деталей;
- окрему інформацію про активну execution session.

Наприклад, sandbox може бути Ready, але поки не виконувати жодного коду.

### §4.2 Reconciliation loop

Спрощений алгоритм:

```go
func (r *AgentSandboxReconciler) Reconcile(
	ctx context.Context,
	req ctrl.Request,
) (ctrl.Result, error) {

	sandbox := &sandboxv1alpha1.AgentSandbox{}

	if err := r.Get(ctx, req.NamespacedName, sandbox); err != nil {
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// Handle deletion before normal provisioning.
	if !sandbox.DeletionTimestamp.IsZero() {
		return r.reconcileDeletion(ctx, sandbox)
	}

	// Ensure cleanup protection is installed.
	if !controllerutil.ContainsFinalizer(sandbox, sandboxFinalizer) {
		controllerutil.AddFinalizer(sandbox, sandboxFinalizer)
		if err := r.Update(ctx, sandbox); err != nil {
			return ctrl.Result{}, err
		}
		return ctrl.Result{Requeue: true}, nil
	}

	// Validate the desired configuration.
	if err := r.validate(ctx, sandbox); err != nil {
		return r.markFailed(ctx, sandbox, err)
	}

	// Allocate execution capacity.
	allocation, err := r.scheduler.Allocate(ctx, sandbox)
	if err != nil {
		return r.handleAllocationError(ctx, sandbox, err)
	}

	// Ensure all required Kubernetes resources exist.
	if err := r.ensureResources(ctx, sandbox, allocation); err != nil {
		return ctrl.Result{}, err
	}

	// Inspect the actual runtime state.
	ready, err := r.isRuntimeReady(ctx, sandbox)
	if err != nil {
		return ctrl.Result{}, err
	}

	if !ready {
		return ctrl.Result{RequeueAfter: 5 * time.Second}, nil
	}

	// Update conditions and timestamps.
	if err := r.markReady(ctx, sandbox); err != nil {
		return ctrl.Result{}, err
	}

	// Schedule expiration.
	remaining := r.remainingTTL(sandbox)
	if remaining <= 0 {
		return r.reconcileExpiration(ctx, sandbox)
	}

	return ctrl.Result{RequeueAfter: remaining}, nil
}
```

Це ілюстрація архітектури. У реалізації я б розділив логіку на менші методи.

Ключові принципи:

- **Idempotency.** Повторний виклик reconciliation не створює дублікатів ресурсів.
- **Level-based reconciliation.** Оператор дивиться на бажаний і реальний стан, а не покладається на те, що конкретна подія обов'язково прийде один раз.
- **Optimistic concurrency.** Якщо інший reconciliation змінив ресурс — коректно обробити `Conflict` та повторити операцію.
- **Status management.** Не можна нескінченно оновлювати Status без фактичної зміни його значення.

Це відповідає рекомендованим практикам Kubebuilder/controller-runtime.

### §4.3 TTL Management

Я б реалізував не один, а два незалежні таймери:

| Таймер          | Призначення                               |
| --------------- | ----------------------------------------- |
| Startup timeout | Максимальний час від створення до Ready   |
| Execution TTL   | Максимальний час доступності після Ready  |

Приклад:

- Sandbox створили о 12:00.
- Startup timeout = 2 хвилини.
- Sandbox став Ready о 12:00:05.
- Execution TTL = 30 хвилин.
- Sandbox повинен бути видалений приблизно о 12:30:05.

Так відокремлюються проблеми provisioning від витрачання користувацького часу.

Важливо, щоб TTL не залежав від того, скільки разів перезапускався оператор. Тому:

- `readyAt` зберігається у Status;
- `expiresAt` обчислюється один раз та зберігається;
- після рестарту час не починається заново;
- кожен reconciliation обчислює `remainingTTL`.

```go
remaining := time.Until(sandbox.Status.ExpiresAt.Time)
if remaining <= 0 {
	return r.expireSandbox(ctx, sandbox)
}
return ctrl.Result{RequeueAfter: remaining}, nil
```

Також потрібен окремий механізм перевірки прострочених sandbox після рестарту контролера. Не варто покладатися лише на таймери — оператор може бути недоступним у момент завершення TTL.

### §4.4 Finalizers та Garbage Collection

Чіткий розподіл відповідальності:

- **OwnerReferences** — для Pod, Service, ConfigMap, NetworkPolicy та інших Kubernetes resources, що належать sandbox (стандартний garbage collection);
- **Finalizer** — для операцій, які потрібно виконати перед остаточним видаленням.

```
AgentSandbox deletion requested
        |
        v
Stop accepting new executions
        |
        v
Revoke temporary credentials
        |
        v
Release pool allocation
        |
        v
Remove external artifact/session references
        |
        v
Remove finalizer
        |
        v
Kubernetes garbage collection
```

Це дасть можливість відпрацювати не лише стандартне видалення, а й складні сценарії часткового cleanup.

---

## §5. Scheduler: власний механізм розподілу ресурсів

Звичайний Kubernetes Scheduler вирішує, на який Node поставити Pod. А наш Sandbox Scheduler вирішує інше питання:

**Яке execution-середовище повинен отримати конкретний запит і чи можна взагалі його зараз виконати?**

Це два різні рівні scheduling.

### §5.1 Scheduler responsibilities

Коли приходить новий `AgentSandbox`, потрібно врахувати:

| Параметр     | Приклад         |
| ------------ | --------------- |
| Runtime     | Python          |
| CPU         | 1 core          |
| Memory      | 512 MiB         |
| Tenant      | tenant-oleg     |
| Priority    | Normal          |
| Isolation   | gVisor          |
| Allowed pool | python-standard |
| TTL         | 30 хвилин       |

Scheduler повинен визначити:

1. Чи має tenant достатньо квоти?
2. Чи є доступний worker?
3. Чи є достатньо зарезервованих ресурсів?
4. Чи відповідає worker потрібному runtime?
5. Чи відповідає він security profile?
6. Чи потрібно створити новий Pod?
7. Чи варто запит поставити в чергу?

### §5.2 Reservation System

Одна з найважливіших функцій. Уявімо, що два запити одночасно намагаються отримати останній доступний worker:

```
Request A --------\
                   \
                    Scheduler ---- Worker 1
                   /
Request B --------/
```

Не можна допустити, щоб обидва запити отримали одну й ту саму allocation.

Можливі рішення:

- atomic allocation через Kubernetes API;
- optimistic locking;
- resource version checks;
- lease-based allocation;
- спеціальні статуси worker-ів.

Я б почав із **Kubernetes API як джерела правди**, а не додавав окрему PostgreSQL чи Redis лише заради reservation. Для складніших сценаріїв можна створити окремий ресурс `SandboxAllocation` або зберігати allocation у статусі worker-а.

### §5.3 Scheduling Algorithm

Для початку достатньо простого алгоритму:

```
1. Filter workers by runtime.
2. Filter workers by security profile.
3. Filter workers by availability.
4. Filter workers by capacity.
5. Check tenant quota.
6. Select the best worker.
7. Atomically reserve it.
8. Return allocation.
```

Далі можна дослідити scoring:

```
Score(w) = α·C_free + β·M_free + γ·T_idle + δ·P_match
```

Де:

- `C_free` — доступна CPU;
- `M_free` — доступна пам'ять;
- `T_idle` — час простою;
- `P_match` — відповідність потрібному профілю.

Коефіцієнти визначатимуть пріоритети алгоритму. Це не обов'язково має бути математично складний scheduler — цінність у можливості пояснити його trade-offs.

---

## §6. Warm Pool: швидке виділення готових середовищ

Це одна з найцікавіших advanced features.

Без Warm Pool:

```
Request → Create Pod → Schedule Pod → Pull Image →
Start Container → Readiness Check → Ready
```

З Warm Pool:

```
Request → Find available worker → Reserve worker →
Initialize session → Ready
```

Але є кілька важливих нюансів.

### §6.1 Як я бачу реалізацію

`SandboxPool` контролер підтримує, наприклад, три готових Python workers. Усі вони:

- вже мають завантажений image;
- мають запущений runtime agent;
- не мають активної користувацької сесії;
- не мають доступу до MCP tools;
- не мають tenant credentials;
- перебувають у стані `Idle`.

Коли приходить запит:

1. Scheduler знаходить вільний worker.
2. Резервує його.
3. Призначає йому sandbox identity.
4. Конфігурує runtime через окремий control channel.
5. Видає короткоживучий credential.
6. Дозволяє доступ до відповідних tools.
7. Переводить allocation у `Active`.

Коли sandbox закінчує роботу:

1. Зупиняється виконання.
2. Видаляються тимчасові дані.
3. Відкликаються credentials.
4. Відновлюється чистий workspace.
5. Перевіряється стан worker-а.
6. Worker повертається в `Idle` або знищується.

### §6.2 Важливе обмеження Kubernetes

Pod не можна довільно перетворити на інший Pod, змінивши всі його поля після запуску. Тому warm worker повинен бути заздалегідь побудований як універсальне середовище для конкретного runtime та security profile.

Іншими словами: не змінюємо його image, container specification або security context під час allocation.

Так само не варто просто змінювати labels і вважати, що цього достатньо для безпечної передачі worker-а іншому tenant. Потрібна атомарна процедура передачі власності та перевірка, що попередній workspace і всі credentials очищені.

### §6.3 Pool management

Стани worker-а:

```
Creating → Initializing → Idle → Reserved → Active → Cleaning → Idle
```

Додаткові кінцеві стани: `Failed`, `Quarantined`, `Terminating`.

`Quarantined` дуже корисний: якщо worker не пройшов очищення після виконання коду, він не повинен повертатися до пулу.

### §6.4 Що потрібно протестувати

- Два запити на один worker одночасно.
- Оператор падає після allocation, але до оновлення статусу.
- Worker завершує роботу несподівано.
- Оператор перезапускається під час cleanup.
- Pool стає порожнім.
- Pool має більше worker-ів, ніж потрібно.
- Worker не вдається очистити.
- Tenant перевищує свою квоту.

**Важливо:** для початку я б НЕ реалізовував Warm Pool. Спочатку — коректна робота звичайного provisioning та lifecycle. Warm Pool додасть набагато більше проблем, коли базова система вже буде стабільною.

---

## §7. Security: найсерйозніша частина платформи

Оскільки ми виконуємо код, отриманий від зовнішніх LLM-агентів, security не може бути просто набором необов'язкових налаштувань Pod.

**Ми маємо припускати, що виконуваний код може бути зловмисним.**

### §7.1 Рівні ізоляції

Три профілі:

| Профіль        | Механізм                              | Призначення       |
| -------------- | ------------------------------------- | ----------------- |
| Standard       | Containers + restricted security context | Довірений код   |
| Hardened       | gVisor + restricted security context  | Недовірений код   |
| High Isolation | Kata Containers / microVM             | Посилена ізоляція |

Для першої реалізації вистачить стандартного профілю на локальному кластері, але архітектуру потрібно одразу зробити сумісною з `RuntimeClass`.

Не варто ототожнювати звичайний контейнер із повноцінною security sandbox: gVisor додає ізоляційний шар між програмами та host OS, а Kata використовує підхід із віртуалізацією.

### §7.2 Pod Security

Кожен worker повинен мати жорсткі security defaults:

| Налаштування             | Значення       |
| ------------------------ | -------------- |
| runAsNonRoot             | true           |
| allowPrivilegeEscalation | false          |
| privileged               | false          |
| capabilities             | Drop ALL       |
| seccompProfile           | RuntimeDefault |
| root filesystem          | Read-only      |
| service account token    | Disabled       |
| hostPath                 | Forbidden      |
| hostNetwork              | Forbidden      |
| hostPID                  | Forbidden      |

Це узгоджується з Restricted Pod Security Standard.

Додатково:

- обмежити `/tmp` окремим `emptyDir`;
- обмежити ephemeral storage;
- встановити process/resource limits;
- заборонити доступ до Kubernetes API;
- не монтувати Docker socket;
- не передавати host credentials.

### §7.3 Network Isolation

Модель default-deny:

```
                INTERNET
                   X (заблоковано)
                   |
              SANDBOX POD
                   |
         default deny egress
                   |
     +-------------+-------------+
     |                           |
     v                           v
 MCP Gateway                  DNS
     |
     +---- Allowed Tool A
     +---- Allowed Tool B
     +---- Allowed API
```

Важливий нюанс: стандартний Kubernetes NetworkPolicy не є повноцінним hostname-based firewall. Не можна просто написати `allow: api.openai.com, github.com` і отримати надійний контроль над FQDN.

Тому я б зробив так:

1. NetworkPolicy блокує весь вихідний трафік за замовчуванням.
2. Дозволяється зв'язок із DNS та контрольованим gateway.
3. Egress proxy перевіряє домен, порт, HTTP method та інші правила.
4. MCP Gateway перевіряє дозволені інструменти.
5. Усі звернення логуються.

NetworkPolicy забезпечує мережевий рівень ізоляції, але потребує CNI, який підтримує її реалізацію; застосування політик також може бути не миттєвим.

### §7.4 Credentials Management

Не потрібно передавати sandbox довготривалі API keys. Я б використовував короткоживучі credentials:

```
AgentSandbox created
        |
        v
Credential Broker
        |
        v
Generate scoped token
        |
        v
Store in Kubernetes Secret
        |
        v
Mount into sandbox
        |
        v
Revoke on termination
```

Тут можна реалізувати: автоматичне створення token; прив'язку до tenant і sandbox; обмеження scopes; expiry; rotation; revocation; audit trail.

Це хороший окремий інженерний модуль, особливо якщо зробити його незалежним від основного controller.

---

## §8. Multi-Tenancy: одна платформа для багатьох користувачів

Цей функціонал варто реалізувати раніше, ніж Warm Pool.

Уявімо три tenant:

| Tenant | Max sandboxes | CPU     | RAM   |
| ------ | ------------- | ------- | ----- |
| A      | 5             | 4 cores | 4 GiB |
| B      | 10            | 8 cores | 8 GiB |
| C      | 2             | 2 cores | 2 GiB |

Tenant не повинен:

- бачити Pod-и інших tenant;
- використовувати їхні credentials;
- перевищувати свою квоту;
- використовувати заборонені runtime;
- отримувати доступ до чужих artifact-ів.

### Модель ізоляції

Для першої серйозної версії: **один tenant = один namespace**.

```
sandbox-system/
  operator

sandbox-tenant-a/
  sandbox-a1
  sandbox-a2

sandbox-tenant-b/
  sandbox-b1
  sandbox-b2
  sandbox-b3
```

Кожен tenant namespace має:

- ResourceQuota;
- LimitRange;
- default-deny NetworkPolicy;
- відповідні RBAC правила;
- sandbox Pods;
- за потреби окремий pool.

Це дасть зрозумілу межу між tenant-ами.

Нюанс із Warm Pool: якщо пулові Pod-и живуть у namespace конкретного tenant, вони споживають його quota. Це треба враховувати в reservation accounting. Спільний пул між tenant-ами складніший і потребує окремої моделі ізоляції та передачі allocation.

**Дуже важливо:** Kubernetes namespace — це корисна логічна межа, але **не повна security boundary** для виконання довільного ворожого коду. Саме тому потрібні runtime isolation та мережеві обмеження.

---

## §9. Execution Runtime: що відбувається всередині Pod

Я б не запускав користувацький код безпосередньо як основний процес контейнера. Натомість кожен execution worker отримує невеликий власний компонент — **Sandbox Runtime Agent**.

Це легкий HTTP-сервер, який працює всередині Pod і керує execution sessions. Його функції:

- приймати команди на виконання коду;
- створювати окремі процеси;
- обмежувати час виконання;
- збирати stdout/stderr;
- повертати exit code;
- керувати workspace;
- завершувати процеси після timeout;
- передавати логи та метадані.

### Архітектура одного worker

```
+----------------------------------+
|           Sandbox Pod            |
|                                  |
|  +----------------------------+  |
|  |     Runtime Agent          |  |
|  |       HTTP :8080           |  |
|  +-------------+--------------+  |
|                |                 |
|       +--------+--------+        |
|       |                 |        |
|       v                 v        |
|  Python Process    Node Process  |
|       |                 |        |
|       +--------+--------+        |
|                |                 |
|                v                 |
|        Isolated Workspace        |
|           /workspace             |
+----------------------------------+
```

Runtime Agent керує запусками та контролем процесів, але не повинен отримувати привілеї Kubernetes API.

### §9.1 API Runtime Agent

| Endpoint                       | Призначення             |
| ------------------------------ | ----------------------- |
| `POST /execute`                | Запустити код           |
| `GET /executions/{id}`         | Отримати стан виконання |
| `POST /executions/{id}/cancel` | Скасувати виконання     |
| `GET /executions/{id}/logs`    | Отримати логи           |
| `GET /health`                  | Liveness                |
| `GET /ready`                   | Readiness               |
| `GET /workspace`               | Стан workspace          |

Приклад запиту:

```
POST /execute
Authorization: Bearer <short-lived-token>
Content-Type: application/json
```

```json
{
  "language": "python",
  "code": "print(2 + 2)",
  "timeout": "10s"
}
```

Відповідь:

```json
{
  "executionId": "exec-001",
  "status": "Succeeded",
  "exitCode": 0,
  "stdout": "4\n",
  "stderr": ""
}
```

### §9.2 Execution Limits

Кожне виконання повинно мати власні обмеження:

- максимальний час виконання;
- максимальний розмір stdout/stderr;
- максимальну кількість процесів;
- CPU та memory constraints;
- disk quota;
- максимальний розмір output;
- обмеження кількості одночасних execution sessions.

Особливо важливо правильно завершувати дочірні процеси. Не можна допустити, щоб після завершення HTTP request залишалися процеси, які продовжують використовувати ресурси.

### §9.3 Runtime Images

Три мінімальні образи:

| Image            | Вміст                   |
| ---------------- | ----------------------- |
| `sandbox-python` | Python + Runtime Agent  |
| `sandbox-node`   | Node.js + Runtime Agent |
| `sandbox-go`     | Go toolchain + Runtime Agent |

Не варто створювати один гігантський image із усіма runtime.

У майбутньому можна додати: custom templates; preinstalled packages; custom runtime versions; image caching; image vulnerability scanning; image digest pinning. Останні два пункти особливо корисні для демонстрації production-oriented thinking.

---

## §10. MCP Integration: зв'язок із AI-агентами

Я б не робив MCP центральним елементом оператора, але використав би його як реальний приклад застосування платформи.

Наше завдання: sandbox може користуватися MCP tools, не отримуючи необмежений доступ до всіх інструментів.

Приклад. LLM-агент створює такий ресурс:

```yaml
spec:
  runtime:
    type: python
    version: "3.13"
  tools:
    allowed:
      - file-storage
      - csv-reader
      - database-readonly
```

Після provisioning SandboxForge видає йому обмежений token. Запит до MCP Gateway:

```json
{
  "sandboxId": "python-analysis-001",
  "tool": "database-readonly",
  "method": "query",
  "arguments": {
    "query": "SELECT COUNT(*) FROM users"
  }
}
```

Gateway перевіряє:

- ідентичність sandbox;
- tenant;
- дозволені tools;
- scopes;
- параметри запиту;
- rate limits.

Далі він передає запит відповідному MCP server.

### Які фічі варто зробити

| Функціональність        | Складність |
| ----------------------- | ---------- |
| Tool allowlist          | Середня    |
| Short-lived credentials | Висока     |
| Per-tenant permissions  | Висока     |
| Per-tool rate limits    | Середня    |
| Audit logging           | Середня    |
| Credential revocation   | Висока     |
| MCP request tracing     | Середня    |

Я б почав із трьох демонстраційних tools:

- `csv-reader`;
- `file-storage`;
- `http-fetch` через контрольований proxy.

Це достатньо, щоб продемонструвати реальну інтеграцію.

---

## §11. Reliability Engineering: що відбувається, коли все ламається

Тут проєкт починає набувати справжньої інженерної глибини. Я хотів би свідомо реалізувати і протестувати ситуації, коли окремі компоненти системи перестають працювати.

### §11.1 Failure Scenarios

| Сценарій                   | Очікувана поведінка                                                 |
| -------------------------- | -------------------------------------------------------------------- |
| Operator crash             | Reconciliation продовжується після рестарту                            |
| Pod crash                  | Sandbox позначається несправним або створюється заміна               |
| Node failure               | Kubernetes reschedules workload, оператор перевіряє результат        |
| Kubernetes API unavailable | Retry без втрати desired state                                       |
| Pool allocation conflict   | Повторна спроба без подвійного резервування                           |
| MCP Gateway unavailable    | Execution залишається ізольованим, tool calls тимчасово недоступні   |
| Credential expiration      | Доступ блокується, credentials перевидаються лише за правилами       |
| Cleanup failure           | Finalizer залишається, повторюється cleanup                          |
| Tenant quota exceeded      | Sandbox не запускається, повертається зрозумілий статус              |

Важливо розрізняти два поняття:

- **Recovery:** повернення системи до працездатного стану.
- **Consistency:** гарантія, що відновлена система не містить подвійних allocations, зайвих Pod-ів або некоректного ownership.

Другий пункт набагато цікавіший для демонстрації distributed systems engineering.

### §11.2 Operator High Availability

Запускати декілька реплік оператора (`replicas: 2`) та реалізувати Leader Election через Kubernetes Lease.

Важливий момент: leader election не звільняє від необхідності захищатися від конкурентного доступу до ресурсів. Необхідно:

- правильно обробляти конфлікти Kubernetes API;
- використовувати atomic allocation;
- уникати shared mutable state між goroutines;
- робити reconciliation безпечним при повторному виконанні;
- використовувати context cancellation;
- коректно завершувати роботу під час shutdown.

### §11.3 Retry Strategy

Не всі помилки однакові:

| Помилка                      | Поведінка                            |
| ---------------------------- | ------------------------------------ |
| Temporary API error          | Retry з backoff                      |
| Resource conflict            | Повторити після актуалізації стану   |
| ImagePullBackOff             | Retry + відображення причини         |
| Invalid configuration        | Не retry нескінченно                 |
| Tenant quota exceeded        | Queue або terminal rejection         |
| Permanent security violation | Failed / Rejected                    |

Не варто робити нескінченний retry з фіксованим інтервалом. Я б використав exponential backoff із jitter для тимчасових зовнішніх операцій, а для відкладеного provisioning — керовані повторні reconciliation.

---

## §12. Observability: бачити, що відбувається всередині платформи

Це має бути повноцінною частиною проєкту, а не Grafana dashboard, який додається в останній день.

Чотири питання, навколо яких будується observability:

1. Скільки sandbox зараз працює?
2. Чому деякі sandbox запускаються повільно?
3. Де витрачаються ресурси?
4. Чому provisioning або cleanup завершується невдало?

### §12.1 Prometheus Metrics

| Metric                               | Тип       | Що вимірює             |
| ------------------------------------ | --------- | ---------------------- |
| `sandbox_active_total`               | Gauge     | Активні sandbox        |
| `sandbox_pending_total`              | Gauge     | Запити в очікуванні    |
| `sandbox_creation_duration_seconds`  | Histogram | Час створення          |
| `sandbox_execution_duration_seconds` | Histogram | Час виконання          |
| `sandbox_reconcile_duration_seconds` | Histogram | Час reconciliation     |
| `sandbox_reconcile_errors_total`     | Counter   | Помилки reconciliation |
| `sandbox_allocations_total`           | Counter   | Кількість allocation   |
| `sandbox_allocation_failures_total`  | Counter   | Невдалі allocation     |
| `sandbox_pool_idle_total`            | Gauge     | Вільні workers         |
| `sandbox_pool_capacity`              | Gauge     | Загальна ємність пулу  |
| `sandbox_resource_usage_bytes`       | Gauge     | Використання пам'яті   |
| `sandbox_expiration_total`           | Counter   | Завершення за TTL      |

Додатково можна експортувати власні metrics із Runtime Agent.

**Не варто** використовувати `sandboxId` або довільний tenant ID як labels для всіх metrics — це створить cardinality problem. Для детального аналізу конкретних виконань краще traces та структуровані logs.

### §12.2 Distributed Tracing

OpenTelemetry tracing. Один запит матиме такий trace:

```
CreateSandbox
    |
    +-- ValidateRequest
    +-- CheckTenantQuota
    +-- ScheduleWorker
    +-- ReserveAllocation
    +-- ProvisionPod
    +-- WaitForReadiness
    +-- IssueCredentials
    +-- MarkReady
```

Приклад trace одного запиту (ілюстративні значення):

| Крок               | Час    |
| ------------------ | ------ |
| Validate request   | 12 ms  |
| Check quota        | 18 ms  |
| Schedule worker    | 45 ms  |
| Create Pod         | 120 ms |
| Wait for readiness | 4.2 s  |
| Issue credentials  | 30 ms  |

Це дозволить обґрунтувати, чи дійсно Warm Pool покращує performance, і наскільки.

### §12.3 Grafana Dashboards

Чотири dashboard:

1. **Platform Overview** — кількість sandbox, загальна ємність, активні tenant, кількість помилок.
2. **Provisioning Performance** — p50/p95/p99 startup latency, reconciliation latency, queue waiting time.
3. **Pool Management** — idle/active/failed workers, utilization, recycling, allocation latency.
4. **Security and Reliability** — policy violations, failed cleanup, credential expiration, runtime crashes.

---

## §13. Testing Strategy

Тести повинні перевіряти не лише те, що Pod успішно створився, а поведінку системи під час відмов.

### Чотири рівні тестування

1. **Unit Tests** — алгоритми scheduler, TTL calculations, quota accounting, state transitions, retry policies. Go testing, Ginkgo, Gomega.
2. **Controller Integration Tests** — робота контролерів із Kubernetes API, CRD, Status updates, OwnerReferences та Finalizers. envtest.
3. **Kubernetes E2E Tests** — реальне створення Pod-ів, NetworkPolicy, RuntimeClass, scheduling, TTL, кілька реплік оператора. kind / k3d.
4. **Chaos & Load Tests** — node failure, controller restart, simultaneous allocation, API errors, worker crashes, high concurrency. k6 / Litmus або власний fault-injection harness.

Важливе обмеження: `envtest` не запускає повний Kubernetes cluster із scheduler, kubelet та мережевим плагіном. Поведінку Pod-ів, NetworkPolicy та runtime потрібно перевіряти в реальному тестовому кластері.

### Конкретні acceptance tests

| Тест                                    | Очікуваний результат                           |
| --------------------------------------- | ---------------------------------------------- |
| Створити 20 sandbox одночасно           | Немає дубльованих allocation                   |
| Перезапустити оператора                 | Усі sandbox відновлюють коректний стан          |
| Видалити sandbox під час provisioning   | Ресурси очищуються                             |
| Відключити Kubernetes API на певний час | Після відновлення reconciliation продовжується |
| Запросити більше ресурсів за квоту      | Запит відхиляється або очікує                  |
| Завершити TTL                           | Sandbox очищується без участі клієнта          |
| Вбити активний worker                   | Система фіксує відмову та обробляє її          |
| Вивести worker з pool                   | Він не може бути повторно виділений            |
| Спробувати заборонений MCP tool          | Gateway відхиляє запит                        |
| Спробувати заборонений network egress   | З'єднання блокується                           |

Для навантажувальних тестів вимірювати не тільки throughput, а й latency, error rate, queue depth та час відновлення після відмов.

---

## §14. Deployment у Kubernetes та SAP Kyma

Це окремий напрямок, який я б не залишав на завершення розробки. Потрібно не лише запускати оператора, а й правильно розгортати його як платформний компонент.

### §14.1 Deployment Architecture

Для локального середовища:

```
kind cluster
│
├── sandbox-system
│   ├── sandboxforge-operator
│   ├── sandboxforge-api
│   ├── mcp-gateway
│   └── observability
│
├── sandbox-tenant-a
│   ├── ResourceQuota
│   ├── NetworkPolicy
│   └── AgentSandbox Pods
│
└── sandbox-tenant-b
    ├── ResourceQuota
    ├── NetworkPolicy
    └── AgentSandbox Pods
```

Для першої версії оператор може працювати лише з виділеними tenant namespaces. Це спрощує RBAC та обмежує його область відповідальності.

### §14.2 RBAC

Важливо не дати оператору `cluster-admin`. Він повинен мати лише дозволи для:

- читання та оновлення власних CRD;
- створення та видалення відповідних Pod-ів;
- управління Services, ConfigMaps, Secrets;
- управління NetworkPolicies;
- роботи з відповідними Lease;
- оновлення Status і Finalizers.

Окреме питання — створення tenant namespaces та їхніх ResourceQuotas. Це можна винести в окремий privileged bootstrap процес, щоб основний контролер не отримував надмірних cluster-level permissions.

У Kyma є стандартні RBAC-механізми, і SAP рекомендує розділяти відповідальність операторів інфраструктури та розробників, які працюють у своїх namespace.

### §14.3 Helm

Helm chart:

```
charts/
  sandboxforge/
    Chart.yaml
    values.yaml
    templates/
      deployment.yaml
      service.yaml
      service-account.yaml
      cluster-role.yaml
      role-binding.yaml
      service-monitor.yaml
```

CRD зберігати та постачати через окремий контрольований механізм встановлення.

У `values.yaml` варто передбачити:

```yaml
operator:
  replicas: 2
  leaderElection:
    enabled: true
  resources:
    requests:
      cpu: 100m
      memory: 128Mi
    limits:
      cpu: 500m
      memory: 512Mi

sandbox:
  defaultRuntime: python
  defaultTTL: 30m
  warmPool:
    enabled: false

observability:
  metrics:
    enabled: true
  tracing:
    enabled: true
```

### §14.4 Kyma-specific validation

Коли локальна версія запрацює — окремий deployment profile для Kyma. Перевірити:

- чи є необхідні RBAC permissions;
- чи доступний потрібний CNI functionality;
- чи підтримується обраний RuntimeClass;
- чи можна створювати потрібні NetworkPolicies;
- чи доступне потрібне storage;
- чи можна збирати metrics та traces;
- чи не конфліктує оператор із політиками cluster administrator.

Особливо важливо: не варто припускати, що gVisor або Kata можна просто активувати в будь-якому managed Kubernetes runtime. Для них потрібна відповідна підтримка з боку node infrastructure та container runtime.

Два режими:

1. `LocalDevelopmentProfile` — kind із доступними локальними можливостями.
2. `KymaCompatibleProfile` — лише функції, які реально дозволені та підтримуються в конкретному Kyma runtime.

---

## §15. Структура GitHub Repository

Організація коду так, щоб було зрозуміло, де Kubernetes controller logic, де бізнес-логіка, а де runtime:

```
sandboxforge/
│
├── api/
│   └── v1alpha1/
│       ├── agentsandbox_types.go
│       ├── sandboxpool_types.go
│       ├── sandboxtenant_types.go
│       └── deepcopy_generated.go
│
├── cmd/
│   ├── main.go
│   └── runtime-agent/
│       └── main.go
│
├── internal/
│   ├── controller/
│   │   ├── agentsandbox_controller.go
│   │   ├── sandboxpool_controller.go
│   │   └── sandboxtenant_controller.go
│   ├── scheduler/
│   │   ├── scheduler.go
│   │   ├── allocation.go
│   │   ├── scoring.go
│   │   └── reservation.go
│   ├── pool/
│   │   ├── manager.go
│   │   ├── worker.go
│   │   └── recycling.go
│   ├── runtime/
│   │   ├── executor.go
│   │   ├── process.go
│   │   ├── workspace.go
│   │   └── limits.go
│   ├── security/
│   │   ├── policies.go
│   │   ├── credentials.go
│   │   └── isolation.go
│   ├── tenancy/
│   │   ├── quota.go
│   │   └── accounting.go
│   ├── lifecycle/
│   │   ├── ttl.go
│   │   ├── cleanup.go
│   │   └── finalizer.go
│   └── observability/
│       ├── metrics.go
│       ├── tracing.go
│       └── logging.go
│
├── config/
│   ├── crd/
│   ├── rbac/
│   ├── manager/
│   └── samples/
│
├── charts/
│   └── sandboxforge/
│
├── images/
│   ├── python/
│   ├── node/
│   └── go/
│
├── test/
│   ├── unit/
│   ├── integration/
│   ├── e2e/
│   └── chaos/
│
├── docs/
│   ├── architecture/
│   ├── decisions/
│   ├── security/
│   ├── operations/
│   └── benchmarks/
│
├── Makefile
├── Dockerfile
├── PROJECT
└── go.mod
```

Це не означає, що всі ці файли потрібно створити одразу. Це орієнтир кінцевої структури: створюємо лише ті каталоги, які наповнені.

---

## §16. Roadmap реалізації

Як реалізувати це, щоб не потонути в обсязі. П'ять великих етапів — орієнтир для регулярної роботи, а не жорсткі дедлайни.

### Phase 1 — Core Operator (Тижні 1–2)

- Kubebuilder project.
- AgentSandbox CRD.
- Basic reconciliation.
- Pod + Service.
- Status conditions.
- TTL та cleanup.
- Unit + envtest.

**Результат:** працюючий оператор, який створює та видаляє sandbox.

### Phase 2 — Security & Multi-Tenancy (Тижні 3–4)

- SecurityContext.
- NetworkPolicies.
- RuntimeClass support.
- Tenant namespaces.
- ResourceQuota / LimitRange.
- Credential management.
- Admission validation.

**Результат:** контрольоване ізольоване середовище для декількох користувачів.

### Phase 3 — Scheduling & Pool (Тижні 5–7)

- SandboxPool CRD.
- Worker lifecycle.
- Custom scheduler.
- Reservation mechanism.
- Queue management.
- Warm Pool.
- Worker recycling.

**Результат:** власна система розподілу та повторного використання execution workers.

### Phase 4 — Reliability & Observability (Тижні 8–9)

- Leader election.
- Concurrency handling.
- Recovery logic.
- OpenTelemetry.
- Prometheus.
- Grafana.
- Chaos tests.

**Результат:** система, що відновлюється після типових відмов і має вимірювані характеристики.

### Phase 5 — Platform Integration (Тижні 10–12)

- MCP Gateway.
- Runtime Agent hardening.
- Helm charts.
- CI/CD.
- Kyma deployment.
- Benchmarking.
- Architecture documentation.

**Результат:** завершений cloud-native platform engineering portfolio project.

Я б не переносив Warm Pool чи MCP integration на ранні етапи за рахунок надійності ядра. Набагато краще добре протестований оператор із п'ятьма функціями, ніж величезний проєкт із двадцятьма функціями, які некоректно працюють при рестартах.

---

## §17. Що зробить цей проєкт сильним для Kyma

Шість компетенцій, які варто продемонструвати:

| Компетенція            | Що потрібно продемонструвати                   |
| ---------------------- | ---------------------------------------------- |
| Kubernetes API         | CRD, watches, predicates, status, finalizers   |
| Operator architecture  | Reconciliation, idempotency, ownership         |
| Go engineering         | Concurrency, context, error handling, testing  |
| Distributed systems    | Coordination, reservations, failure recovery   |
| Platform engineering   | Scheduling, multi-tenancy, quotas, lifecycle   |
| Production engineering | Observability, CI/CD, Helm, security           |

Три додаткові завдання, особливо цінні:

**1. Design Decision Records (ADR).** Наприклад:

- чому Kubernetes API, а не PostgreSQL, є джерелом правди для allocation;
- чому один tenant = один namespace;
- чому Warm Pool має власний CRD;
- чому MCP Gateway відокремлений від operator;
- чому gVisor замість звичайних контейнерів для певного профілю.

**2. Benchmark без Warm Pool та з Warm Pool.** Порівняти p50/p95/p99 startup latency, resource utilization, throughput allocation та cost per active sandbox. Врахувати, що Warm Pool заощаджує час запуску, але постійно споживає ресурси.

**3. Failure demonstration.** Під час демонстрації:

- створюєш 10 sandbox;
- запускаєш кілька execution sessions;
- вбиваєш одну репліку оператора;
- запускаєш її знову;
- показуєш, що reconciliation відновився;
- імітуєш падіння worker;
- демонструєш правильний cleanup та коректне оновлення Status.

Це буде гарною демонстрацією розуміння Kubernetes, а не просто вміння написати controller.

---

## §18. Перша версія: MVP-обсяг

У попередніх розділах описана ціла платформа, але я не рекомендую одразу писати все. Конкретний scope першої робочої версії:

| Компонент      | Що реалізувати                        |
| -------------- | ------------------------------------- |
| `AgentSandbox` | Один CRD                              |
| Controller     | Повноцінний reconciliation loop       |
| Runtime        | Python 3.13                           |
| Execution      | Runtime Agent з HTTP API              |
| Kubernetes     | Pod, Service, ConfigMap               |
| Lifecycle      | Startup timeout, TTL, finalizer       |
| Security       | Non-root, seccomp, NetworkPolicy      |
| Resources      | CPU, RAM, ephemeral storage           |
| Status         | Conditions, phase, observedGeneration |
| Testing        | Unit, envtest, kind E2E               |
| Observability  | Базові Prometheus metrics             |

Першу версію можна вважати готовою, коли:

1. Користувач створює `AgentSandbox` через YAML.
2. Оператор самостійно створює необхідні ресурси.
3. Sandbox стає Ready.
4. Клієнт може виконати Python-код.
5. Оператор правильно обробляє невдалі запуски.
6. Після завершення TTL середовище видаляється.
7. Після рестарту оператора стан відновлюється без дублювання ресурсів.

**Це вже повноцінний Kubernetes Operator, а не tutorial project.**

### Що залишити за межами першої версії

- Kafka;
- власний distributed scheduler на окремому сервісі;
- усі три мови runtime;
- Warm Pool;
- складний MCP Gateway;
- microVM;
- autoscaling;
- повноцінну систему billing.

Вони з'являються, коли базова архітектура вже працює.

---

## §19. Пріоритети

**P0 — фундамент (Must have):** CRD, reconciliation, lifecycle, finalizers, status, runtime provisioning, testing.

**P1 — складна інженерія (High priority):** scheduling, reservations, multi-tenancy, security isolation, recovery, concurrency.

**P2 — advanced features:** Warm Pool, autoscaling, gVisor/Kata, credential broker, MCP Gateway.

**P3 — production maturity:** Kyma integration, Helm, CI/CD, SLOs, benchmarks, chaos testing, architecture documentation.

### Головний висновок

У результаті потрібно вміти відповісти на питання:

- Як Kubernetes Operator відновлює стан після власного crash?
- Як уникнути race conditions при allocation ресурсів?
- Як забезпечити idempotency під час повторної reconciliation?
- Як управляти залежностями між Kubernetes resources?
- Як реалізувати безпечне видалення ресурсів?
- Як спроєктувати multi-tenant scheduling?
- Як контролювати resource consumption?
- Як забезпечити ізоляцію недовіреного коду?
- Як виявляти bottlenecks у distributed control plane?
- Як перевірити поведінку системи за допомогою fault injection?

Якщо вміти не лише реалізувати це, а й пояснити архітектурні рішення, trade-offs та обмеження — вийде дуже сильний матеріал для розмови про перехід до Kyma.

### З чого починати

Три перші документи — `Architecture Overview` (§2), `AgentSandbox API Design` (§3) та `Reconciliation & Lifecycle Design` (§4) — вже включені сюди. З них варто переходити до Kubebuilder і Go-коду.

**Поточний план реалізації:** `docs/specs/` — Етап 1 (Foundation) та Етап 2 (Next) як атомарні специфікації; Phases 3–5 — backlog.
