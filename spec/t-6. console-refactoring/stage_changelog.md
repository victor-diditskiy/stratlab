# Stage Changelog — t-6. console-refactoring

| Этап | Статус | Дата |
|------|--------|------|
| Proposal | ✅ done | 2026-04-25 |
| Requirements | ✅ done | 2026-04-25 |
| Acceptance Criteria | ✅ done | 2026-04-25 |
| Architect Constraints | ✅ done | 2026-04-25 |
| Verification | ✅ done | 2026-04-25 |
| Plan | ✅ done | 2026-04-25 |
| Execution | ✅ done | 2026-04-25 |
| Fixes & Updates | ✅ done | 2026-04-25 |

---

## t-6.2: Разделение Model на части

| Этап | Статус | Дата |
|------|--------|------|
| Requirements | ✅ done | 2026-04-26 |
| Acceptance Criteria | ✅ done | 2026-04-26 |
| Architect Constraints | ✅ done | 2026-04-26 |
| Verification | ✅ done | 2026-04-26 |

### Progress
- [x] Phase 1: Создать State-структуры (PriceState, TradingDatesState) — ✅ done
- [x] Phase 2: Определить StateAccessor интерфейс — ✅ done
- [x] Phase 3: Обновить экраны для использования интерфейса
  - [x] tickers.go — добавлен accessor
  - [x] manual_tickers.go — добавлен accessor
  - [x] dates.go — добавлен accessor
  - [x] manual_dates.go — добавлен accessor
  - [x] trading_dates.go — добавлен accessor
  - [x] confirm.go — добавлен accessor
  - [x] Обновлены конструкторы в model.go
- [x] Phase 4: Проверить отсутствие циклических зависимостей — ✅ done (go build ./internal/console/... passed)

### t-6.3: Вынос экранов в отдельные пакеты

| Этап | Статус | Дата |
|------|--------|------|
| Requirements | ✅ done | 2026-04-26 |
| Execution | ✅ done | 2026-04-26 |

**Созданные пакеты:**
- `internal/console/price_loader/` — экраны для загрузки цен
  - tickers.go — выбор тикеров
  - manual_tickers.go — ручной выбор тикеров
  - dates.go — выбор диапазона дат
  - manual_dates.go — ручной ввод дат
  - confirm.go — подтверждение запуска
  - progress.go — экран прогресса
  - result.go — экран результатов
- `internal/console/trading_dates/`
  - screen.go — экран расчёта торговых дат
  - state.go — состояние

**Паттерн:** экраны используют интерфейсы зависимостей (Deps) для доступа к Model

### t-6.4: Вынос экранов откачен

| Этап | Статус | Дата |
|------|--------|------|
| Execution | ⚠️ rolled back | 2026-04-26 |

**Примечание:** Вынос экранов в отдельные пакеты был откачен. Экраны остались в пакете matador.