# Checkpoint Phase 4: Интеграция в консоль

## Прогресс фазы
- task-4.1: ✅ ГОТОВ (SMAScreen)
- task-4.2: ✅ ГОТОВ (Model + ScreenSMA)
- task-4.3: ✅ ГОТОВ (SMACalculator в main.go)

## Изменения
- Добавлен `ScreenSMA` в `internal/console/common/types.go`
- Создан `internal/console/matador/sma_screen.go`:
  - Экран с кнопками "Рассчитать SMA" и "Назад"
  - Запуск расчёта через SMACalculator
  - Отображение статистики (тикеры, SMA, время)
  - Обработка ошибок
- Интеграция в Model:
  - Добавлено поле SMACalculator и SMACalcResult
  - Добавлен SMAScreen
  - Обработка SMASelectedMsg -> ScreenSMA
- Интеграция в main.go:
  - Создание SMAStore
  - Создание SMACalculator
  - Передача в Model
- Создан доменный скилл `.claude/skills/domain/sma.md`

## Критерии checkpoint
- [x] Экран SMA отображается в консоли
- [x] Кнопка "Рассчитать SMA" запускает расчёт
- [x] После расчёта показывается статистика
- [x] Кнопка "Назад" возвращает в меню