# Core skill: Testing
_Для AI-агента. Обновлено: 2026-04-08_

## Тестовый фреймворк
- stretchr/testify (assert, require)
- Только интеграционные тесты с реальной БД

## Запуск тестов
```bash
# Требует переменной TEST_DATABASE_URL
export TEST_DATABASE_URL="postgresql://localhost:5432/shares_analyzer?sslmode=disable"
go test ./internal/store/... -v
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
- Нет моков для БД — только реальная БД
- Нет юнит-тестов без зависимостей