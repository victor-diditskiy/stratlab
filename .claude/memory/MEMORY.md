# Память

- [production-db-readonly-approval](production-db-readonly-approval.md) — shares_analyzer: только чтение после явного апрува один раз на тред; запись, схема и миграции запрещены
- [do-not-run-tests-on-shares-analyzer](do-not-run-tests-on-shares-analyzer.md) — ЗАПРЕЩЕНО интеграционные тесты на shares_analyzer; только shares_analyzer_test
- [always-read-relevant-skills](always-read-relevant-skills.md) — Читать релевантные скилы перед работой с доменом
- [feedback_fixes-and-updates-stops](feedback_fixes-and-updates-stops.md) — указатель на правила correction flow
- [dont-do-make-generate.md](dont-do-make-generate.md) — ЗАПРЕЩЕНО выполнять make generate
- [task-execution-phases](task-execution-phases.md) — указатель на правила выполнения фаз
- [task-flow-stop-after-each-stage](task-flow-stop-after-each-stage.md) — актуальные gates и сессии задаёт выбранный flow
- [assess-feature-impl-by-flow-inventory](assess-feature-impl-by-flow-inventory.md) — оценивая реализованность фичи: инвентаризация потока, различать уровни (order/fill vs net vs PnL), не судить по узкому grep

- [Постоянные контракты](../../spec/contracts/README.md) — карта владельцев/покрытия;
  [методика](../../spec/contracts/maintenance.md) применяется выбранным flow, включая неполное покрытие.
