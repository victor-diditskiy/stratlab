# Доработки: account-streaming — трекинг размера счёта (t-35)

Этап доработок по итогам независимой сверки реализации с документацией (proposal / requirements /
acceptance_criteria / constraints). Статус: ✅ завершено.

## Задача: A — трекинг полей активной ветки portfolio (важное)
**Где:** proposal §1/§4, constraints «Пороги точности»; код `internal/account_stream/state.go`.
**Проблема:** документация требует отслеживать не только факт смены ветки `portfolio`, но и **поля
активной ветки**: `MC{AvailableCash, InitialMargin, MaintenanceMargin}` / `FORTS{AvailableCash,
MoneyReserved}` (сравнение по `PriceTolerance`). Реализация хранила/сравнивала только `PortfolioBranch`
(enum) — изменение `AvailableCash` в MC-ветке без изменения прочих полей не записывалось бы как событие.
**Решение:**
- добавлены доменные типы `PortfolioMCValues` / `PortfolioFORTSValues`; `AccountState` обзавёлся
  `PortfolioMC`/`PortfolioFORTS` (неактивная ветка — nil, активная всегда не-nil с нормализованными → 0);
- `FromProtoResponse` извлекает поля активной ветки (`portfolioFieldsOf`);
- `Serialize`/`Deserialize` несут/восстанавливают поля ветки (`portfolio_mc`/`portfolio_forts` в payload);
- `Changed` сравнивает поля активной ветки по `PriceTolerance` (`portfolioFieldsChanged`);
- добавлены тесты: порог MC-ветки (в пределах/сверх), смена поля FORTS, round-trip с полями ветки,
  `baseState` дополнен MC-веткой.
**Статус:** ✅ исправлено, тесты PASS.

## Задача: B — пагинация `ListEvents` по limit (среднее)
**Где:** AC-HAPPY.6, proposal §6; код `internal/store/account_event_store.go`.
**Проблема:** сигнатура принимала `limit`, но параметр не использовался в SQL — `LIMIT` не применялся,
постраничный реплей не работал; тест это не покрывал.
**Решение:** при `limit >= 0` запрос дополняется `LIMIT $3` (`limit < 0` — без LIMIT, «всё»); в store-тест
добавлена проверка `limit=1` → одна запись и `limit=-1` → всё.
**Статус:** ✅ исправлено, тесты PASS.

## Задача: C — материализованные equity/unrealized_profit: `NUMERIC` вместо `DECIMAL(20,6)` (минорное отклонение)
**Где:** proposal §3 (модель данных) vs миграция `20260926000002_create_account_snapshots.sql`.
**Проблема:** proposal заявлял `DECIMAL(20,6)` (с документированной погрешностью ≤1e-6 для чтения текущего
капитала). Реализация — `NUMERIC` без ограничения шкалы.
**Решение:** принято как осознанное отклонение в лучшую сторону: `NUMERIC` сохраняет полную брокерскую
точность (как `payload`), устраняя документированную в proposal погрешность; канон по-прежнему `payload`,
требования (require 12) тип колонки не детализируют. Правка в proposal намеренно НЕ вносится — зафиксировано
здесь как согласованная трактовка.
**Статус:** ✅ согласовано (отклонение от proposal задокументировано), код не меняется.

## Итог
- A и B — правки кода + тесты (green: account_stream, store, events, monitoring, di, cmd/trading_robot).
- C — согласованное отклонение, задокументировано.
- Предсуществующие вне скоупа t-35 (экспериментальные пакеты, `report.go` vet, `TestOrLoadFromYAML`) —
  не затронуты.
