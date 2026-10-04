# Proposal: Разделение desired и observed state Supervisor (t-57)

Статус: BACKLOG / PROPOSAL.

## Что нужно сделать

Заменить неоднозначную политику «воскрешать `stopped/error` при старте» явной persistent-моделью:

- desired state отвечает на вопрос, должен ли робот работать по воле оператора/control plane;
- observed state описывает фактический runtime и последнюю ошибку;
- Supervisor на любом старте reconcile-ит observed к desired с lease/fencing и bounded retry t-37.

Автоматический запуск только по legacy `status=stopped/error` запрещён: текущая БД не позволяет отличить
ручной stop от последствия сбоя, а ошибка в этом выборе включает торговлю реальными деньгами.

## Актуальное состояние кода

- `robots.status` одновременно используется как команда и наблюдаемое состояние.
- `isStopStatus` исключает `stopped/error/pending_stop` из запуска; `terminated` восстанавливается.
- Reconcile-STOP останавливает runner, если статус не `running`; временная bootstrap-эвристика будет
  конфликтовать со следующим tick.
- t-37 владеет bounded startup retries, но не может безопасно определить намерение пользователя из
  `stopped/error`.
- Lease/run ownership уже существует и должно остаться единственным правом управлять runner.

## Требования

### R1. Persistent desired state

- Хранить минимум `desired_state = running|stopped`, `desired_generation`, `desired_updated_at`, source,
  actor/reason и optimistic version.
- Ручной stop записывает `desired=stopped` до остановки runner и переживает process restart.
- Start записывает `desired=running`; повтор той же команды идемпотентен.
- Ошибка запуска или runtime crash не меняет desired автоматически.
- Изменения конфигурации/seed сами по себе не переписывают существующий manual desired state.

### R2. Observed state

- Наблюдаемая state machine различает минимум `pending_start`, `running`, `pending_stop`, `stopped`,
  `error`, `terminated` и хранит observed generation/run ID/last error.
- Observed error означает неуспех попытки, а не приказ «никогда не запускать».
- Observed state обновляет только текущий владелец run/lease либо supervisor через fenced transition.
- API/read model возвращает desired и observed отдельно; агрегированное поле допускается только как view.

### R3. Reconcile

- `desired=running` и нет владельца: Supervisor пытается запустить через t-37.
- `desired=running`, observed error: retries выполняются в сохранённом бюджете; restart процесса не
  обнуляет бесконечно хроническую ошибку.
- `desired=stopped`: активный runner останавливается; после подтверждения observed становится stopped.
- Терминальный launch block `config_missing` из t-61 имеет приоритет над `desired=running`; desired
  сохраняется для аудита, но run не создаётся до явного снятия block по правилам t-61.
- Новая desired generation отменяет устаревшую операцию. Перед каждым side effect проверяются generation
  и lease/fencing token.
- `terminated` после штатного process shutdown восстанавливается только при `desired=running`.

### R4. Startup retry budget

- T-57 потребляет retry/backoff t-37, но сохраняет счётчик/окно так, чтобы process restart не давал новый
  безусловный бюджет.
- Стабильная работа может сбросить budget по документированному критерию t-37.
- `ErrLeaseHeld` не считается неудачным запуском и не создаёт гонку против текущего владельца.
- Исчерпание budget даёт observed error и alert; desired остаётся running до явного stop/change policy.

### R5. Миграция legacy status

- Миграция консервативна и повторяема: `running` и process-level `terminated` могут перейти в
  `desired=running`; `stopped`, `pending_stop` и `error` переходят в `desired=stopped`, если нет отдельного
  доказанного источника намерения.
- Неоднозначные строки не запускаются автоматически; для массового включения требуется явный plan/apply
  или операторская команда.
- Старое поле удаляется/превращается в compatibility view только после перевода всех readers/writers.
- Rollback не должен терять ручной stop или запускать неоднозначного робота.

### R6. Control plane, audit и наблюдаемость

- t-55 меняет desired через CAS/idempotency; t-56 меняет config package отдельно.
- Каждая desired transition хранит source/actor/reason; observed transition — run/lease/error evidence.
- Метрики показывают desired/observed divergence, reconcile latency, exhausted retry и stale ownership без
  robot ID в labels высокой кардинальности.
- Длительный `desired=running, observed=error` видим оператору и не маскируется как stopped.

## Проверки и критерий приёмки

- Manual stop переживает рестарт и не запускается seed/supervisor автоматически.
- Desired running + process restart восстанавливает robot через обычный lease path.
- Ошибка старта даёт observed error; desired остаётся running и использует bounded persistent budget.
- Повторные рестарты процесса не дают бесконечные N попыток хронически битому роботу.
- Оператор меняет desired на stopped во время старта: устаревшая generation не публикует running.
- Два supervisor не создают два runner; loser с `ErrLeaseHeld` не расходует retry budget.
- `terminated` при desired stopped не воскресает; при desired running восстанавливается.
- `config_missing` не запускается даже при desired running и не снимается обычным seed/reconcile.
- Apply t-56 меняет config, но не снимает ручной stop.
- Миграция legacy stopped/error не включает торговлю без явного решения.

## Зависимости и границы

- t-37 предоставляет механику bounded startup retries/backoff; t-57 задаёт, когда она применяется.
- t-55 — API-команды desired state; t-56 — независимый config plan/apply.
- t-61 определяет отдельный терминальный launch block отсутствующей конфигурации, который reconcile обязан
  проверять перед созданием run/lease/runner.
- Требуется [account identity t-63](../../t-63.%20account-identity-scoping/proposal.md) для account-scoped reconcile и аудита.
- Не входят торговые retry, broker reconnection, auto-close позиций и автоматическое удаление роботов.

## Сложность

Средняя–высокая: нужна миграция центральной state machine и всех writers без окна, в котором manual stop
может быть потерян или два владельца одновременно управляют runner.
