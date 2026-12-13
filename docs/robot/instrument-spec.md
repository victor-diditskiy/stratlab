# Справочные параметры инструмента

T-62 предоставляет `internal/instruments.Provider`: раздельные результаты для net и sizing.
Production-сборка — `Container.InstrumentSpecProvider(policyYAML)`; автономная и тестовая —
`di.BuildInstrumentSpecProvider(asset, securities, policyYAML)`. Владелец вызывает `Stop()`.
Подключение вместо фиксированного размера 4 выполняется в T-72/T-36, net-сверка — в T-73.

## Поддерживаемые профили

- Фьючерсы из локального справочника, MIC `RTSX`: quantity в контрактах, minimum/шаг количества 1.
- Акции из локального справочника, MIC `MISX`: identity/net в штуках; lot-aware sizing — T-83.
- RUB — принятое ограничение текущей поставки. Явная другая валюта даёт отказ.
- Полный broker symbol, source ID и board сохраняются. Другой MIC, несовпадающий ответ,
  неоднозначный локальный ticker или конфликт класса отвергаются.
- Expiration — локальная известная дата, а не разрешение торговли. Архивная identity не удаляется.

`price_step` — существующий шаг котировки (float8). `step_price` — денежная стоимость шага
(nullable NUMERIC), читается точно как decimal. Legacy float8 преобразуется через кратчайшее
round-trip decimal без изменения колонки. Для CRU6: `12.521 × 1 / 0.001 = 12521 RUB` на контракт.
Денежная формула — контрактная fixture; evaluator реализуется T-72.

## Freshness и ошибки

`instrument_spec_max_age: 1h` разрешается на границе конфигурации. Отсутствующая настройка — 1h,
явные invalid/нулевые/отрицательные значения — ошибка. Provider не задаёт собственный fallback.
Каждый lookup читает актуальный локальный справочник и выполняет bounded адресный RPC; внутреннего
metadata cache и фоновых goroutines нет. Таймаут автономной сборки — 5s.

Потребитель может удерживать Snapshot и обязан проверять `Validate(purpose, now, maxAge)` перед
зависимым действием. Срок свежести не продлевается при чтении snapshot. Отказ refresh возвращается
вызывающему; старый snapshot может использоваться только после независимой проверки его пригодности.
Каждая обновляемая обязательная часть имеет собственное подтверждение; граница TTL — stale.
Статические RUB/minimum/quantity-step — версия профиля без TTL. Local class/trade_code обязательны
также для net. Content hash не включает timestamps; повтор после restart воспроизводит версию.

Ошибки источников сохраняют cause через `Refusal.Unwrap`; `Refusal.Code` — машинная причина.
Отмена/Stop/заменённая попытка не возвращают usable-result. Разные account и purpose изолированы.
Новый read-provider не пишет history/orders/trades и не является admission gate.

## Миграции и порядок развёртывания

До развёртывания читателей новой колонки оператор применяет:
1. `20261012000001_instrument_step_price.sql` — nullable NUMERIC без default.
2. `20261012000002_fill_instrument_step_price.sql` — 160 адресных UPDATE по manifest.

Группы instrument_type упорядочены лексикографически независимо от locale сервера; внутри даты ASC,
NULL в конце, tie-break id ASC. SQL воспроизводится офлайн скриптом
`scripts/generate_instrument_step_price.py` из `futures-step-price-manifest.csv` в каталоге T-62.
Генератор только выводит SQL, не подключается к БД.

Data migration использует goose `NO TRANSACTION`: каждый CTE UPDATE с проверкой cardinality является
отдельной атомарной транзакцией. Guard включает пару trade_code + last_day_of_appeal, supertype и прежнее NULL/1.
Дата сравнивается как timestamptz (один момент времени при разных часовых поясах);
NULL совпадает только с NULL. Локальный id не участвует в выборе строки.
Конфликт/отсутствующий контракт вызывает SQL-ошибку и откатывает текущий UPDATE; ранее завершённые
сохраняются. Повтор `up` идемпотентен. Не оборачивать файл внешней общей транзакцией.
Для запуска оператор задаёт connection/statement/lock timeouts. Автоматический DOWN заполнения
запрещён; исправления выполняются отдельной явно подготовленной forward migration.

Агент не исполняет миграции на основной БД. Integration tests используют `testdb.URL(t)`, только
`*_test` БД и отдельные временные схемы; goose получает statement/lock timeout в connection options.


### CNY seed и Goose 3.10

В `20251108205057_add_futures_to_securities.sql` завершающая `;` после INSERT обязательна:
Goose 3.10 обрезает StatementBegin-блок после последней `;`, иначе оставляет только DDL.
Уже отмеченная applied версия автоматически не повторяется после исправления файла.
Для отдельного явно порученного восстановления отсутствующих CNY подготовлен
`scripts/sql/add_missing_cny_futures.sql` вне каталога миграций: 20 INSERT в одной транзакции,
явный expected_database и отказ при существующих CNY/совпадении ticker.
Это разовый repair, не автоматический startup/backfill. Он не запускает Goose и не меняет
историю миграций; строки получают price_step=0.001 и step_price=1 по действующим правилам.
Факт исполнения 2026-11-05 и независимое read-only подтверждение — в status T-62, CNY-REPAIR-01.
