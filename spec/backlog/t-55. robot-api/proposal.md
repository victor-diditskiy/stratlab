# Proposal: Account-scoped API управления роботами (t-55)

Статус: BACKLOG / PROPOSAL.

## Что нужно сделать

Добавить control-plane API для просмотра роботов и изменения их желаемого состояния в пределах
авторизованного брокерского счёта. API записывает desired state и возвращает отдельно observed runtime
state; фактический запуск/остановку выполняет Supervisor через обычный reconcile.

API не вызывает `Runner`, `Executor`, `PositionBook` или broker order methods напрямую.

## Предпосылки в текущей архитектуре

- `RobotService`/`RobotStore` и Supervisor уже образуют control plane, но поле `status` смешивает команду
  оператора и наблюдаемый результат.
- t-63 добавляет обязательный `account_id` в `robots` и account-scoped store/supervisor операции.
- t-57 разделяет desired/observed state и определяет безопасный restart/recovery contract.
- t-56 формирует конфигурацию пакета, но manifest не является командой немедленного запуска.

## API первой версии

- список роботов счёта с фильтрами по desired/observed state;
- получение робота, эффективной конфигурации и последнего run summary;
- команды `start`, `stop`, `restart` как идемпотентные изменения desired generation;
- чтение статуса reconcile: desired generation, observed generation/state, last transition/error;
- health/readiness остаются отдельными process endpoints и не подменяют состояние робота.

Точный HTTP/gRPC transport фиксируется в requirements после инвентаризации существующего приложения;
доменный service contract не зависит от transport DTO.

## Требования

### R1. Account scope и авторизация

- Account берётся из проверенного auth/context, а не только из path/body.
- Любые list/get/mutate store queries включают `account_id`; существование робота другого счёта не
  раскрывается.
- `robot.name` является стабильной identity в scope проекта и должен соответствовать сохранённому
  `robots.account_id`; перенос между счетами этой API запрещён.
- До появления полноценной auth-модели API не публикуется наружу небезопасным образом; допустим
  internal-only transport с явно ограниченной сетью.

### R2. Desired/observed semantics

- `start` устанавливает `desired=running`; `stop` — `desired=stopped`; ошибка запуска изменяет observed,
  но не стирает команду пользователя.
- `restart` создаёт новую desired generation/operation и проходит через контролируемый stop→start, не
  порождая второй runner параллельно.
- Ответ команды означает «намерение принято», а не «робот уже запущен». Для синхронного ожидания
  используется bounded wait по observed generation либо отдельный status read.
- Supervisor остаётся единственным владельцем runtime lifecycle и lease.

### R3. Идемпотентность и конкуренция

- Mutating request имеет idempotency key; повтор возвращает тот же operation result.
- Используется optimistic concurrency (`expected_version`/ETag) либо эквивалентный CAS, чтобы два
  оператора не перезаписали команды молча.
- Повтор `start` при desired running и `stop` при desired stopped — детерминированный no-op.
- Timeout клиента после commit не приводит к другой команде при повторе.

### R4. Валидация и безопасность

- Start разрешён только при валидной materialized config и совпадающем account; отсутствие конфигурации
  или terminal block `config_missing` из t-61 возвращает стабильный reason code. Обычный `start` не
  совмещается со снятием этого block.
- API не обходит risk/reconciliation gates и не предоставляет «force trade».
- Stop управляет lifecycle runner, но не удаляет робота, позиции, заявки или историю.
- Политика закрытия открытой позиции при stop должна быть явно выбрана отдельно; API не считает stop
  доказательством закрытой broker position.

### R5. Аудит и наблюдаемость

- Каждая команда сохраняет actor, account, robot, idempotency key, expected/result version, reason и time.
- Ответы содержат machine-readable conflict/not-found/invalid-state reason.
- Метрики используют account/result/action, без operation/request ID labels.

## Проверки и критерий приёмки

- Пользователь счёта A не видит и не изменяет робота счёта B.
- Два одинаковых `start` с одним idempotency key создают одну desired operation.
- Ответ `202/accepted` не выдаёт observed running до фактического reconcile.
- Ошибка запуска видна как observed error при сохранённом desired running согласно t-57.
- Ручной stop переживает рестарт процесса и не превращается в автозапуск.
- Конкурирующие start/stop с одной expected version дают один commit и один conflict.
- Restart не создаёт два runner и соблюдает lease/fencing.
- Ни один endpoint не вызывает размещение заявки напрямую.

## Зависимости и границы

- Сначала нужна [t-63 — account identity/scoping](../../t-63.%20account-identity-scoping/proposal.md).
- t-57 предоставляет desired/observed модель; t-55 является её control-plane клиентом.
- t-56 может предоставлять plan/apply конфигурации, но не меняет desired state неявно.
- t-61 задаёт отдельную явную операцию повторного включения после `config_missing`; она не маскируется
  обычным `start`.
- Не входят UI, публичная аутентификация всей платформы, редактирование risk-policy, ручные торговые
  заявки и удаление истории.

## Сложность

Средняя: transport прост, но корректность определяется account isolation, CAS/idempotency и строгим
разделением control plane от runtime/trading path.
