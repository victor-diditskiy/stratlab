# Checkpoint Phase 1: Инфраструктура

## Прогресс фазы
- task-1.1: ✅ ГОТОВ (миграция sma)
- task-1.2: ✅ ГОТОВ (Period, Sma в struct.go)

## Изменения
- Создана миграция `migrations/20260426090809_sma_table.sql`
- Добавлен тип `Period` (type Period string) в internal/store/struct.go
- Добавлена структура `Sma` в internal/store/struct.go

## Критерии checkpoint
- [x] Таблица sma существует в БД (миграция создана)
- [x] Тип Period определен в struct.go