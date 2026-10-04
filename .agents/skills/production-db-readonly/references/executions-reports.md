# Поиск executions и reports через psql

Проверено по исходному коду и небольшой выборке основной БД `shares_analyzer` 2026-10-02 после явного
апрува в треде. Подключение `localhost:5432`, `current_database()=shares_analyzer`,
`transaction_read_only=on`; пакеты чтения завершены ROLLBACK. Это evidence проверки, не апрув для будущих тредов.
Все SELECT ниже выполняются внутри `BEGIN READ ONLY` / `ROLLBACK` с session read-only и ограничениями
из [SKILL.md](../SKILL.md). Общие примеры иллюстративные; реальные наблюдения отмечены отдельным разделом.

## Источники и таблицы

- `internal/store/report_store.go`: `FindGeneralByV2`, `GetReportsByExecutionID`, `GetGeneralReport`.
- `internal/store/report.go`: `GeneralReportFiltersV2`, `FilterByMetrics`, `ValueFilter`, `ReportType`.
- `internal/store/execution_store.go`: `FindBy`, `GetExecutionByID`, `GetExecutionByIdempotencyKey`.
- `internal/store/report_test.go`: `TestStore_FindGeneralByV2` проверяет одиночное значение,
  несколько значений одного ключа и AND между ключами; fixture хранит `window` строкой `"20"`.

| Таблица | Назначение и связь |
|---|---|
| `trading_system_executions e` | UUID `id`, `ts_name`, `idempotency_key`, `from_date`, `to_date`, `created_at`, `total_deals`, `profit_rel`, JSONB `parameters` |
| `reports_general r` | Числовые метрики; `r.execution_id = e.id`, уникальный execution_id по миграции. `r.id` — UUID отчёта, не UUID прогона |
| `reports r` | `execution_id`, `report_type`, JSONB `data`, `created_at`; типы в коде: `general`, `capital`, `deal_list`, `div_dispersion` |

`FindGeneralByV2` читает именно `reports_general INNER JOIN trading_system_executions`.
Прогон без general report в выдачу не попадает. Нельзя предполагать, что general report обязательно
продублирован как `reports.report_type='general'`: `SaveGeneralReport` пишет отдельную таблицу.
`ExecutionStore.FindBy` делает LEFT JOIN к general report и возвращает также прогоны без отчёта;
его COALESCE подменяет отсутствующие метрики нулями. При диагностике выбирай `r.id AS general_report_id`
и сохраняй NULL метрик, чтобы различать отсутствие отчёта и настоящий нулевой результат.

## Точные условия FindGeneralByV2

Все заданные фильтры объединяются через AND; отсутствующий фильтр не ограничивает выборку.

| Вход | SQL / поведение |
|---|---|
| `ExecutionID` | `r.execution_id = ...`; невалидный UUID даёт пустой результат ещё до SQL |
| `TSName` | Точное равенство `e.ts_name = ...`, не LIKE |
| `IDs` | `r.id IN (...)` — IDs general reports |
| `Parameters` | Условия ниже по `e.parameters`; разные ключи соединяются AND |
| `FromDate` | `e.from_date >= ...` |
| `ToDate` | `e.to_date <= ...` |
| `Cursor` | `r.created_at < cursor` |
| `ByMetrics` | Для каждого заданного LTE/GTE: `r.metric <= value` / `>= value` |
| `BatchSize`, `Limit` | Положительный BatchSize имеет приоритет над Limit; при итоговом 0 используется 1000; SQL читает batchSize+1 |
| Сортировка | `r.created_at DESC` |

Даты — границы периода бектеста: обе границы выбирают прогоны, целиком лежащие внутри окна.
Это не фильтр даты создания. Для пересечения периодов в ручном SQL используй
`e.from_date <= requested_to AND e.to_date >= requested_from` (включительные границы DATE).
Для точного периода — равенства обеих дат; для времени создания — отдельный `e.created_at` или `r.created_at`.

Поддерживаемые метрики: `profit_percent`, `annual_return`, `avg_profit_percent`, `deal_count`,
`profit_factor`, `recovery_factor`, `max_drawdown_percent`, `fixed_max_drawdown_percent`,
`max_drawdown_period_days`. `ValueFilter.Equal` объявлен, но V2 его не использует;
равенство задавай одинаковыми GTE/LTE либо `=` в ручном SQL. Единицы/знак процентов проверяй по расчёту,
не считай `profit_rel` execution эквивалентом `profit_percent` отчёта без проверки.

`ExecutionStore.FindBy`: `ExecutionIDs` фильтрует `e.id = ANY(...)`, TSName и IdempotencyKey — точные
равенства, Parameters — похожая логика ниже, сортировка `e.created_at DESC`.
Limit применяется только при `>0`; иначе выборка не ограничена. Всегда задавай положительный LIMIT
в ручном SQL. У FindBy нет полей фильтра дат, метрик и cursor; такие SQL — расширение ручной диагностики.

## JSONB parameters: типы и семантика

| `Parameters[key]` в V2 | Реальное условие |
|---|---|
| `[]` | `e.parameters ? 'key'` — ключ присутствует, включая JSON null. `??` в Go — escape Squirrel, в psql нужен один `?` |
| `["SBER"]` | `e.parameters @> '{"ticker":"SBER"}'::jsonb` для key=ticker |
| `[20]` | `e.parameters @> '{"window":20}'::jsonb` — JSON number |
| `["20"]` | `e.parameters @> '{"window":"20"}'::jsonb` — JSON string, другое условие |
| `[nil]` или `["null"]` | В FindGeneralByV2 ищется JSON null: `@> '{"key":null}'`, не отсутствие ключа и не строка `"null"` |
| `["SBER","GAZP"]` | `e.parameters ->> 'ticker' IN ('SBER','GAZP')` — OR между текстовыми значениями |

`->>` возвращает текст: число 20 и строка `"20"` теряют различие. Для нескольких значений лучше
передавать текстовые значения при воспроизведении IN: числовые bind arguments могут вызвать ошибку
сравнения text и numeric. JSON null и отсутствующий ключ при `->>` оба дают SQL NULL.
В `ExecutionStore.FindBy` отсутствует специальная обработка одиночного Go nil, которая есть в V2:
не считай nil-фильтр этого метода надёжным; в ручном SQL задавай JSON null явно.

Комментарий «проверяем и строку, и массив» не соответствует реализации: она строит один `@>`
со скаляром. `{"ticker":["SBER"]}` не совпадает с объектом `{"ticker":"SBER"}`.
Для массива нужен `@> '{"ticker":["SBER"]}'::jsonb`; для обоих представлений — явный OR.
Массив из двух элементов в containment требует наличия обоих элементов, а не любого из них.
Многозначный `->> IN` также не ищет элементы внутри JSON-массива.

```sql
-- AND между ключами, тип window здесь STRING, как в fixture теста.
e.parameters @> '{"ticker":"SBER","window":"20"}'::jsonb

-- Типизированный OR, потенциально использующий GIN: подходит для scalar ticker.
(e.parameters @> '{"ticker":"SBER"}'::jsonb
 OR e.parameters @> '{"ticker":"GAZP"}'::jsonb)

-- Отсутствует ключ / JSON null / буквальная строка "null" — разные условия.
NOT (e.parameters ? 'window')
e.parameters @> '{"window":null}'::jsonb
e.parameters @> '{"window":"null"}'::jsonb
```

Это фрагменты WHERE, не самостоятельные запросы. Для SQL NULL всего столбца используй
`e.parameters IS NULL`; `NOT (parameters ? key)` такую строку не включает.
При неизвестной структуре сначала прочитай `parameters` у нескольких конкретных executions и
`jsonb_typeof(parameters -> 'window')`. Вложенный путь читается через `#>> '{parent,key}'`;
ключ с точкой в V2 остаётся буквальным верхнеуровневым ключом, не вложенным путём.

Не копируй небезопасную сборку `fmt.Sprintf` из Go в новый SQL: имя JSON-ключа и значения там
интерполируются. Используй bind parameters, а в psql — `:'variable'` для SQL-литералов
и валидный JSON в `:'params'::jsonb`; не подставляй пользовательский текст сырым SQL.
Для диапазона чисел приводи тип только после проверки, например:
`CASE WHEN jsonb_typeof(e.parameters->'window')='number'
THEN (e.parameters->>'window')::numeric END >= 20`.
Это расширенный ручной поиск; V2 диапазоны parameters не реализует.

## Реальные параметры и проверенный поиск

В выборке найден execution `a30ac91f-4360-43dd-9e06-532a26ce6b45`, `ts_name=FuturesSimple`,
период `2025-01-01` — `2026-07-31`. Существенные поля его parameters:

```json
{
  "label": "my-strategies",
  "instrument_type": "CNY",
  "version": 1,
  "start_window_time": 605,
  "end_window_time": 870,
  "open_deal_time": 871,
  "close_deal_time": 630,
  "long_threshold": 0.004,
  "short_threshold": -0.002,
  "close_before_weekend": true,
  "stop_loss": null,
  "take_profit": null,
  "start_capital": 100000,
  "allocation_per_position": 0.5,
  "absolute_commission": 0.45
}
```

Это сокращённая проекция реальной записи. `date_from/date_to` в JSON — строки вида
`2025-01-01 00:00:00 +0000 UTC`; для фильтра периода предпочитай типизированные столбцы
`e.from_date/e.to_date`, а не лексикографическое сравнение этих строк.
Время — число минут от 00:00 по `internal/trading_system/ts_config.go`: 871 = 14:31,
630 = 10:30. Не ищи их как `"871"`, `"14:31"` или 1431. Реальные thresholds — JSON numbers;
`stop_loss:null` означает присутствующий ключ с null, а не отсутствующий ключ.
Имя системы — `FuturesSimple`; `instrument_type` — `CNY`, не обязательно биржевой тикер контракта.
Набор ключей зависит от системы: не переноси fixture `ticker/window` на FuturesSimple автоматически.

Следующий запрос реально выполнен в READ ONLY и на момент проверки вернул указанный execution:

```sql
SELECT e.id, e.ts_name
FROM trading_system_executions e
WHERE e.ts_name = 'FuturesSimple'
  AND e.parameters @> '{"instrument_type":"CNY","open_deal_time":871,"close_deal_time":630,"label":"my-strategies"}'::jsonb
  AND e.from_date = DATE '2025-01-01'
  AND e.to_date = DATE '2026-07-31'
ORDER BY e.created_at DESC, e.id DESC
LIMIT 5;
```

У этого execution найден general report `78043363-c239-4013-a08f-a43799c0ceb8`,
`deal_count=250`, `profit_percent=0.1413`, `profit_factor=1.5508` (значения как сохранены в БД,
без пересчёта единиц). В `reports` обнаружен `capital` с объектом `data`, ключ `capital_curve`.
Сначала ищи report по execution_id, потом извлекай нужную часть payload; не выводи всю кривую без нужды.

Соседний execution `d1aaf9e4-3d2a-45b3-b054-ff0885d73345` имеет те же систему и период,
но `start_window_time=630`, `close_deal_time=605`, `long_threshold=0.002`, `short_threshold=-0.001`.
Это пример, почему одного instrument_type недостаточно для поиска конкретной конфигурации.
Containment с `version:1`, `close_before_weekend:true`, `stop_loss:null` подтверждён для обеих записей;
`jsonb_typeof(parameters->'open_deal_time')` вернул `number`.

Найден также `MultiStrategy`, execution `c7950772-84db-4653-be76-a9613b767661`:
`parameters={}`, обе даты `0001-01-01`, при этом general report существует (`deal_count=1971`).
Это наблюдение одной записи, не универсальное правило MultiStrategy. При пустом результате поиска
проверь execution адресно: отсутствие параметров или служебные даты могут объяснять исключение
по фильтру. Не интерпретируй пустой результат фильтра как отсутствие всех прогонов системы.

## Практические запросы

Переменные psql `execution_id`, `ts_name`, `idempotency_key`, `params`, `from_date`, `to_date`
задать из запроса пользователя через `-v name=value` с shell quoting либо `\set`.
UUID передавай как `:'execution_id'::uuid`. Примеры запускаются внутри read-only транзакции.

```sql
-- Быстрый адресный поиск прогона, включая параметры для дальнейших фильтров.
SELECT e.id, e.ts_name, e.from_date, e.to_date, e.created_at, e.parameters
FROM trading_system_executions e
WHERE e.id = :'execution_id'::uuid;

-- Если UUID неизвестен, но известен полный idempotency key.
SELECT e.id, e.created_at, e.from_date, e.to_date
FROM trading_system_executions e
WHERE e.ts_name = :'ts_name' AND e.idempotency_key = :'idempotency_key'
ORDER BY e.created_at DESC, e.id DESC
LIMIT 20;

-- Поиск executions по параметрам, даже если report ещё отсутствует.
-- params, например: {"ticker":"SBER","window":"20"}.
SELECT e.id, e.ts_name, e.from_date, e.to_date, e.created_at,
       r.id AS general_report_id, r.deal_count, r.profit_percent
FROM trading_system_executions e
LEFT JOIN reports_general r ON r.execution_id = e.id
WHERE e.ts_name = :'ts_name'
  AND e.parameters @> :'params'::jsonb
  AND e.from_date >= :'from_date'::date
  AND e.to_date <= :'to_date'::date
ORDER BY e.created_at DESC, e.id DESC
LIMIT 50;

-- Поиск готовых general reports по условиям V2; пороги — пример.
SELECT r.id AS report_id, e.id AS execution_id, e.ts_name, r.created_at,
       r.deal_count, r.profit_percent, r.annual_return, r.profit_factor
FROM reports_general r
JOIN trading_system_executions e ON e.id = r.execution_id
WHERE e.ts_name = :'ts_name'
  AND e.parameters @> :'params'::jsonb
  AND e.from_date >= :'from_date'::date
  AND e.to_date <= :'to_date'::date
  AND r.deal_count >= 30 AND r.profit_factor >= 1.2
ORDER BY r.created_at DESC, r.id DESC
LIMIT 50;

-- Сначала перечень JSON-отчётов конкретного execution без большого payload.
SELECT r.id, r.report_type, r.created_at
FROM reports r
WHERE r.execution_id = :'execution_id'::uuid
ORDER BY r.created_at DESC, r.id DESC
LIMIT 50;

-- Затем адресное чтение нужного payload; LIMIT ограничивает строки, но не размер data.
SELECT r.id, r.report_type, r.data
FROM reports r
WHERE r.execution_id = :'execution_id'::uuid AND r.id = :'report_id'::uuid
LIMIT 1;
```

Если нужны только конкретные поля `data`, выбери их JSON-путями после проверки структуры по коду.
Если нужен general report по execution, достаточно `reports_general WHERE execution_id=...` без JOIN.
Для поиска executions без общего отчёта добавь `r.id IS NULL` к LEFT JOIN запросу.

## Производительность и пагинация

- По миграциям предусмотрены PK по UUID, индекс по ts_name, составной unique индекс
  `(ts_name, idempotency_key)`, GIN `idx_executions_parameters` на parameters, индексы execution_id
  отчётов и report_type у reports. Источники: миграции `20260529120000`, `20260531120000`,
  `20260703000000`, `20260709000000`, `20260812101729`. Наличие миграции не доказывает её применение:
  после апрува проверяй нужные индексы через `pg_indexes`, планы — EXPLAIN без ANALYZE.
  На момент проверки перечисленные индексы подтверждены; дополнительно существует
  `idx_executions_ts_name_created (ts_name, created_at DESC)`. Поэтому поиск свежих прогонов конкретной
  системы выгоднее начинать с точного ts_name. Индекса по одному created_at в просмотренных таблицах
  не было; глобальный поиск последних прогонов может потребовать сканирования и сортировки.
- Предпочитай UUID, точные ключи и `@>`/`?`, которые может использовать GIN. Обычный GIN по parameters
  не ускоряет автоматически выражение `parameters ->> key IN (...)`; OR нескольких `@>` — вариант
  для типизированных скаляров, но не безусловно эквивалентная замена текстового IN.
- Не начинай с `parameters::text ILIKE '%...%'`, глобальных DISTINCT/COUNT или большого OFFSET.
  LIMIT не гарантирует дешёвое сканирование/сортировку; сохраняй timeout. Индексы самостоятельно не создавай.
- Текущая V2 pagination небезопасна для полного обхода: `lastCreatedAt` берётся с лишней строки
  batchSize+1, затем эта строка удаляется и следующий `< cursor` её пропускает. Одинаковые created_at
  тоже могут пропускаться. Не заявляй полноту выгрузки через этот cursor.
- Для ручного обхода используй `(r.created_at, r.id) < (:'last_created_at'::timestamptz, :'last_id'::uuid)`
  вместе с `ORDER BY r.created_at DESC, r.id DESC LIMIT 50`; курсор берётся из последней ВЫДАННОЙ строки.
  Для executions аналогично по `(e.created_at,e.id)`. На первой странице cursor-условия нет.
  Между страницами сохраняй остальные фильтры. Это устойчивый порядок при одинаковых timestamp,
  но не гарантия неизменного snapshot при конкурентной записи: `SaveGeneralReport` обновляет created_at
  при upsert. При требовании согласованного снимка используй короткую ограниченную
  `BEGIN ISOLATION LEVEL REPEATABLE READ READ ONLY` транзакцию и укажи границы снимка в отчёте.
