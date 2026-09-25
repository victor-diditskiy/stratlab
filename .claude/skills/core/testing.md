# Core skill: Testing
_Для AI-агента. Обновлено: 2026-09-12_

## Тестовый фреймворк
- stretchr/testify (assert, require)
- **gomock** (mockgen) для генерации моков — `make mock` / `make generate` (см. `Makefile`); моки лежат в `<package>/mocks/` (напр. `internal/store/mocks`, `internal/dividend/planner/mocks`, `internal/momentum/mocks`, `internal/price/gluer/mocks`, `internal/price/provider/mock`, `internal/trading_system/mocks`).
- **Два уровня тестов:**
  - *Юнит-тесты на фейках/моках* (основной стиль торгового робота): `async_bus_test`, `position/book_test`, `position/facade_test`, `engine_test`, `executor_test`, `supervisor_test`, provider-тесты — без БД, на инъектируемых интерфейсах.
  - *Интеграционные тесты с реальной БД* — только store-слой (по конвенции чек-аута): за `TEST_DATABASE_URL`.

## Запуск тестов

> ⚠️ **КРИТИЧНЫЙ ЗАПРЕТ: НЕ выполняй интеграционные тесты на `shares_analyzer`.**
> `shares_analyzer` — рабочая БД бектестов/данных (deals, reports, position_events, цены): интеграционные
> store-тесты пишут и удаляют реальные строки (cleanup делает `DELETE FROM robots` по всем строкам, каскадом
> снося runs/positions/orders). Запускать их там = уничтожение данных.
> Единственная допустимая БД для интеграционных тестов — **`shares_analyzer_test`** (или иная явно выделенная
> тестовая БД). Перед любым запуском подтверди, что `TEST_DATABASE_URL` указывает на тестовую БД, а не на
> `shares_analyzer`.
>
> **В коде это enforced**: получай DSN в интеграционном хелпере ТОЛЬКО через `internal/testdb.URL(t)` — он
> скипает при пустой переменной и делает `t.Fatal` (до любого подключения), если БД `shares_analyzer` или не
> `*_test`, ещё до первого `INSERT`/`DELETE`. Не используй `os.Getenv("TEST_DATABASE_URL")` напрямую.

```bash
# Интеграционные (store) — требует переменной TEST_DATABASE_URL (ТОЛЬКО тестовая БД!)
export TEST_DATABASE_URL="postgresql://localhost:5432/shares_analyzer_test?sslmode=disable"
go test ./internal/store/... -v

# Юнит-тесты торгового пути (без БД, с фейками)
go test ./internal/trading_robot/... ./internal/events/... ./internal/price/provider/...

# С гонками (важно для async/мульти-робот)
go test -race ./internal/trading_robot/... ./internal/events/...
```

## Паттерн теста store
```go
func setupTestDB(t *testing.T) (*sql.DB, func()) {
    dsn := os.Getenv("TEST_DATABASE_URL")
    if dsn == "" {
        t.Fatal("TEST_DATABASE_URL environment variable is not set")
    }
    db, err := sql.Open("postgres", dsn)
    // Подготовка тестовых данных
    cleanup := func() {
        // Удаление в правильном порядке (FK)
        db.Exec("DELETE FROM price_candles")
        db.Exec("DELETE FROM securities")
        db.Close()
    }
    return db, cleanup
}

func TestAddOne(t *testing.T) {
    db, cleanup := setupTestDB(t)
    defer cleanup()
    store := NewPriceCandleStore(db)
    ctx := context.Background()
    // Тест
}
```

## Тестовые данные
- Fixtures определяются как глобальные переменные в файле теста
- Insert с `ON CONFLICT DO NOTHING` для idempotency

## Антипаттерны
- Держать `setupTestDB` в юнит-тестах робота — там реальная БД не нужна, используй фейки/моки
- Хардкодить connstring юнит-теста (только store — через `TEST_DATABASE_URL`)
- Мокать собственные узкие интерфейсы вручную, если есть `go:generate` + mockgen