# stage_changelog.md

## t-13: Компонент формирования отчетов по сделкам

| Этап | Статус | Дата |
|------|--------|------|
| 1. Определение текущего этапа | ✅ done | 2026-05-06 |
| 2.1 Формирование документации: proposal | ✅ done | 2026-05-06 |
| 2.2 requirements | ✅ done | 2026-05-06 |
| 2.3 acceptance criteria | ✅ done | 2026-05-06 |
| 2.4 architect constraints | ✅ done | 2026-05-06 |
| 3. Верификация | ✅ done | 2026-05-06 |
| 4. Построение плана | ✅ done | 2026-05-06 |
| 5.1 phase-1: Базовые структуры | ✅ done | 2026-05-06 |
| 5.2 phase-2: Базовые показатели | ✅ done | 2026-05-06 |
| 5.3 phase-3: Equity curve, Шарп, Сортино | ✅ done | 2026-05-06 |
| 5.4 phase-4: Генератор CSV | ✅ done | 2026-05-06 |
| 5.5 phase-5: Доменный скилл | ✅ done | 2026-05-06 |
| 6. Доработки | ⚠️ pending | - |

## Прогресс

- ✅ proposal.md: структура отчетов, таблицы показателей, источники данных
- ✅ Добавлен RiskFreeRate в TradingConfig
- ✅ Phase-1: создан internal/trading_system/report/, структуры ReportConfig, ReportGenerator
- ✅ Phase-2: функции расчёта базовых показателей (SumProfit, AvgProfit, FilterWins, FilterLosses, MaxConsecutive)
- ✅ Phase-3: equity curve, просадки, коэф. Шарпа и Сортино
- ✅ Phase-4: генерация general_*.csv и capital_*.csv
- ✅ Phase-5: создан .claude/skills/domain/reports.md
- ✅ Все тесты проходят (40 тестов)