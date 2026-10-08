# Финальная проверка: корректность и воспроизводимость метрик отчётов ТС (t-67)

Статус: ГОТОВО К ПРИЁМКЕ
Проверка: исполнителем
Область: baseline реализации из `status.md`, текущая дельта и актуальные REQ/AC/CON

## Findings

Нет. Закрыт выявленный ранее gap task-6.2: единый synthetic fixture теперь проходит через publisher,
миграционный disposable store, API serialization и frontend hooks/normalizers/реальные компоненты.

## Доказательства

- `T67-P6-003`, snapshot проверенных cross-surface inputs: `/private/tmp/t67-final-crosssurface-20261008/`;
  расширяет контекст исходной финальной проверки `/private/tmp/t67-phase6-cross-surface-20261008/`.
  Shared fixture — `testdata/t67_report_contract.json`; Go integration публикует его значения через
  `report.NewPublisher` в отдельную временную `*_test` БД и читает через реальный `/api/v2/reports/general`.
  Проверены `profit_percent=0.5`, `annual_return=0.5`, `payoff_ratio=null`, `avg_bars=1.5`, версия,
  ставка, calendar source и canonical provenance. Frontend E2E загружает тот же JSON через настоящие
  hooks/normalizers и отображает его в `ExecutionsPage` и `GeneralReportModal`; отдельные проверки
  alias precedence, explicit NULL и zero сохранены.
- `TEST_DATABASE_URL=postgresql://localhost:5432/shares_analyzer_test?sslmode=disable GOCACHE=/private/tmp/t67-gocache GOFLAGS=-mod=mod go test ./internal/api -count=1` — PASS;
  `go test ./internal/trading_system/report ./internal/trading_system/statistic -count=1` — PASS;
  store migration/identity scope из `status.md` — PASS. Все DB cases использовали временные `*_test`
  базы через test helpers; основная БД не использовалась.
- На Node v26.5.0: frontend contract suites — 15 suites / 146 tests PASS; `npm run build` — PASS.
  Vite сообщает о крупном JS chunk (~1.96 MB), сборка успешна.
- Прежние `T67-P6-001` и `T67-P6-002` остаются актуальны для документации/schema parsing,
  acceptance mapping (50/50), testdb guard и ранее проверенных package scopes; новый fixture закрывает
  недостающую cross-surface часть task-6.2. Итоговый охват AC собран из этих evidence и task-level
  evidence, перечисленных в `status.md`; требования и oracle после тех проверок не менялись.
- `git diff --check` по новой дельте и `gofmt -d internal/api/metric_contract_fixture_test.go` — без замечаний.

Непроверенное: race-вариант нового fixture test отдельно не запускался; он не подменяет уже имеющиеся
race evidence для publisher/API/store. Production БД, live broker/robot, deployment и генераторы не
использовались.
