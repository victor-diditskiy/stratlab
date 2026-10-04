# Внедрение account identity: D1, D4 и DEC-009

Runbook задаёт maintenance-переход t-63 для `robots`, `finam_positions`, `finam_orders` и
`finam_trades`. Он не является разрешением выполнить production deployment: оператор подставляет
утверждённые окружением команды backup/restore, наблюдает фактические writers и сохраняет evidence.
Rolling old/new writers запрещены.

**Статус t-63:** [независимая проверка r4](<../../spec/t-63. account-identity-scoping/final-verification.md>) —
«ТРЕБУЕТ ДОРАБОТКИ». Описанные ниже требования к identity/replay/completeness задают обязательный
контракт; их полное выполнение текущей реализацией ещё не подтверждено. Ход исправлений и проверок
отражён в [журнале corrections и текущем status](<../../spec/t-63. account-identity-scoping/fixes-and-updates.md>).

Runbook не является доказательством готовности реализации к внедрению. Порядок D1/D4 ниже сохраняется.

## D1: обязательный порядок

1. **Остановить всех writers и autorestart.** Остановить старые экземпляры торгового процесса,
   supervisor jobs и внешние механизмы автоматического рестарта. Записать версии и время остановки.
2. **Подтвердить остановку.** Отдельно проверить отсутствие процессов, активных lease/heartbeat и новых
   записей во всех четырёх таблицах. Сам факт начала backup не доказывает остановку writers.
3. **Сделать backup и проверить restore.** Использовать совместимый с сервером `pg_dump`; восстановить
   backup в чистую изолированную БД/namespace и независимым reader сравнить counts, UUID, raw O/E,
   position/order refs и orphan history. Непроверенный backup не открывает gate.
4. **Выполнить D1 migration** `20261001000001_t63_account_identity.sql`. До следующего шага runtime
   остаётся остановлен. Проверить `account_id NOT NULL` на четырёх таблицах, backfill `1993176`, scoped
   uniqueness/FK/immutability/delete guards и отсутствие потери строк/сирот. D1 до снятия legacy-FK
   сверяет владельца каждого существующего order/trade с его robot, position и run; отсутствующий
   parent сам по себе допустим. Любое противоречие должно откатить всю migration и сохранить facts.
5. **Выполнить preflight D3.** Найти противоречащие доказанные O/E pairs, неизвестные raw rows и
   несогласованных owners внутри каждой группы `account_id + source_exec_id`. Сохранить counts и UUID.
   Один первичный payload выбирается отдельно от объединения доказанных aliases: повтор `(O,E)+(E,E)`
   сохраняет typed O и E независимо от временного порядка, а source rows остаются нетронутыми.
   Противоречивые O/E или владельцы группы закрывают start gate; raw unknown остаётся unresolved без
   эвристического назначения типа.
6. **Выполнить D3 migration** `20261001000002_t63_broker_identity.sql`. Проверить canonical identity,
   typed O/E aliases, `source_order_id`/`source_exec_id`, primary payload refs, unresolved markers,
   trade/position identity refs и сохранность исходной истории. Отдельно проверить
   `finam_orders.legacy_identity_unresolved BOOLEAN NOT NULL DEFAULT false`: true только у исходных
   строк без доказанного непустого E, включая raw/NULL/empty. Проверить partial B-tree indexes
   `(account_id,source_order_id)` и `(account_id,position_id)` с predicate `legacy_identity_unresolved`,
   trigger запрета runtime INSERT true/изменения marker и UPDATE/DELETE unknown source. Identity marker
   сам по себе не доказывает наличие per-source guard. До start выполнить negative controls на
   изолированной копии; отсутствие любого guard закрывает gate.
7. **Установить новые YAML.** Каждый выбранный config обязан содержать строковый `account_id`; полный
   snapshot проходит validation до apply. Старые YAML без поля не допускаются.
8. **Проверить совместимую версию binary.** Версия обязана поддерживать обе миграции, scoped API,
   `OrderRef`/`KnownOrder` и отказ unresolved legacy. Старый binary после D1/D3 запускать нельзя.
9. **Выполнить after-check и только затем разрешить start.** Повторить conservation/preflight checks,
   убедиться, что start gate открыт явным решением оператора, затем запустить новый runtime. Проверить
   `db_up`, scoped gauges и diagnostics до разрешения торговли.

## Действия при отказе

| Отказ | Действие | Start gate |
|---|---|---|
| writers/autorestart не подтверждены остановленными | завершить остановку и повторить наблюдение стабильности таблиц | закрыт |
| backup не создан или restore не совпал | устранить причину, создать новый backup и заново проверить чистое восстановление | закрыт |
| D1 migration/preflight/D3/after-check не прошли | не запускать старый или новый runtime; сохранить error/evidence и выбрать restore исходного backup либо forward-fix | закрыт |
| YAML или binary несовместимы | установить согласованный комплект и повторить validation | закрыт |
| обнаружен unresolved legacy активной позиции | применить процедуру DEC-009 ниже; не угадывать mapping | закрыт для затронутой позиции |

Между D1 и D3 production runtime не запускается. Провал проверки не разрешает «временно» вернуть старый
binary на изменённую схему.

## Rollback и forward-fix

D3 down намеренно отказывает **до изменения данных**, потому что старая схема не может lossless выразить
typed namespaces, source history и unresolved marker. После появления новых scoped/typed facts rollback
не удаляет, не переименовывает и не переатрибутирует историю ради старых UNIQUE constraints.

Допустимые пути:

- до появления новых facts и только в исходном maintenance window — восстановить проверенный backup в
  согласованную целевую БД и повторить все проверки;
- после появления новых facts — оставить writers остановленными и выпустить forward-fix, сохраняющий
  account, UUID, source и refs.

Запуск старого runtime не является rollback-процедурой.

## D4: ручная смена account A → B

T-63 не переносит историю между account и не реализует handover barrier.

1. Остановить runtime A и его autorestart.
2. Независимо подтвердить отсутствие процесса/lease/restart и зафиксировать состояние заявок, позиций и
   внешних broker obligations A. Удаление или изменение config-файла не гарантирует немедленный stop.
3. Сохранить авторитетный полный config set A. До реализации t-61 отсутствие файла не является
   terminal `config_missing` и не заменяет явную остановку.
4. Создать/проверить config B с новым `account_id`; не менять owner существующих строк A.
5. Запустить B только после подтверждения шагов 1–4. Сам успешный старт B не является evidence остановки A.

A и B получают независимые robot UUID, runs, positions, order identities и историю. Cross-account
reassignment/deletion отсутствуют.

## DEC-009/RISK-008: unknown legacy

Перед торговлей проверить source UUID/position refs и различать raw history от typed identity. Raw строка
без доказанного типа O/E остаётся unresolved даже при единственном кандидате или совпадающем comment.

- Восстановление затронутой позиции отказывает; open и close для неё блокируются до внешнего решения.
- Независимые позиции без unresolved evidence продолжают работу.
- Оператор отдельно сверяет broker obligations: активные заявки, fills и необходимость ручного действия.
- В t-63 нет automatic repair API. Запрещены guessed mapping, удаление history, принудительный ready,
  повтор `Place` и снятие immutable marker обычным runtime writer.

DEC-008 фиксирует принятое evidence текущего интеграционного поведения, но не является публичной
гарантией Finam API. Дополнительное доказательство/repair проектируется отдельно.

## Offline evidence

Production deployment и broker RPC в tests не выполняются. Обязательные проверки:

- `TestT63_AC_COMP_001_Offline`: временные БД `*_test`, legacy fixture, настоящий `pg_dump`, restore в
  чистую БД, D1+D3, conservation UUID/source/refs/orphan, затем настоящий offline builder/loader/seed,
  чтение восстановленной identity через runtime stores и stop/join; тот же сценарий —
  `TestT63R11ProcessLifecycle/AC_COMP_001`;
- `TestT63_AC_COMP_002_Component`: failure каждого preflight/migration/after-check сохраняет writers
  остановленными и не выдаёт start permission;
- `TestT63_AC_COMP_003_Store`: D3 down реально отказывает в транзакции, а независимое чтение подтверждает
  неизменность facts и canonical identity.

Исторический r4 оставлял AC-COMP-001/003 частичными. Task-9.5 добавила полный A/B snapshot
при отказе Down; task-9.7 заменила формальный `fake start` реальной сборкой после restore.
Текущие команды и результаты находятся в [status](<../../spec/t-63. account-identity-scoping/status.md>).
Это implementation evidence; итоговая готовность определяется обязательным этапом 06.

DSN поступает только через `internal/testdb.URL(t)` и обязан указывать на БД с суффиксом `*_test`.


## Проверка исправленной невыпущенной D3

Изменённый SQL проверяется от historical schema на новой disposable `*_test` через `internal/testdb.URL(t)`.
Уже мигрированная общая тестовая БД не является доказательством новой D3: goose не повторяет применённую
версию. Не выполнять её Down, repair или пересоздание ради теста.

`TestT63D3SourceMarker` воспроизводит writer до exec_id и nullable переход, обе истории raw/NULL и
raw/empty, typed positive controls и независимую сохранность источников/refs/facts.
`TestT63D3SourceMarkerGuards` проверяет marker/history запреты и indexes;
`TestT63SourceMarkerRefusal` — source marker отдельно от identity flag, ref без source parent,
concurrent refusal и независимые account/position controls.

`TestSourceMarkerRegressionSuite` создаёт свою БД существующим fixture helper, применяет полную
migration chain и запускает store/position/executor suites с её TEST_DATABASE_URL в environment.
DSN не выводится; cleanup удаляет только созданную этим тестом БД. Это offline validation,
не production deployment. После реального выпуска исходные SQL не переписываются: сохраняется
forward-fix policy выше.
