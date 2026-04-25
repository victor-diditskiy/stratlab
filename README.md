# finam-downloader

Консольное приложение для загрузки исторических цен акций с MOEX через Finam Export API.

## Возможности

- Интерактивный TUI-интерфейс (BubbleTea)
- Выбор тикеров для загрузки
- Гибкий выбор диапазона дат
- Параллельная загрузка нескольких тикеров
- Отображение прогресса в реальном времени
- Сохранение данных в PostgreSQL
- Расчёт свечей для разных таймфреймов (1m, 5m, 15m, 1h, 1d)

## Установка

```bash
go build -o price_loader ./cmd/app/price_loader
```

## Запуск

```bash
# Без переменных окружения
./price_loader

# С включённым режимом отладки
ENABLE_DEBUG=true ./price_loader
```

## Использование

### Навигация

| Клавиша | Действие |
|---------|----------|
| ↑/↓ или k/j | Перемещение по списку |
| Enter | Подтверждение выбора |
| B/Q | Назад |
| X/S | Выбрать/снять выбор |
| Escape | Выход |

### Экраны

1. **Выбор тикеров** — выберите "Все тикеры" или "Выбрать вручную"
2. **Выбор диапазона дат**:
   - С последней загрузки
   - За текущий год
   - За 2 года
   - За 5 лет
   - Ручной диапазон
3. **Подтверждение** — подтвердите запуск загрузки
4. **Прогресс** — наблюдайте за ходом загрузки
5. **Результат** — просмотрите итоги

## Конфигурация

### Переменные окружения

| Переменная | Описание | Значение по умолчанию |
|------------|----------|----------------------|
| `ENABLE_DEBUG` | Включить режим отладки | `false` |

### База данных

Приложение использует PostgreSQL. Настройка подключения в коде:

```go
host=localhost port=5432 user=vdiditskiy database=shares_analyzer sslmode=disable
```

## Команды Makefile

```bash
make migrate-up        # Нанести миграции
make migrate-down      # Откатить миграции

# Тестовая БД
make test-db-create        # Создать тестовую БД
make test-db-drop          # Удалить тестовую БД
make test-db-migrate-up    # Нанести миграции на тестовую БД
make test-db-migrate-down  # Откатить миграции на тестовой БД
make test-db-reset         # Пересоздать тестовую БД
```

## Структура проекта

```
cmd/app/price_loader/     # Точка входа
internal/
├── console/price_loader/ # TUI-интерфейс
│   ├── model.go          # Модель состояния
│   ├── tickers.go        # Экран выбора тикеров
│   ├── dates.go          # Экран выбора дат
│   ├── confirm.go        # Экран подтверждения
│   ├── progress.go       # Экран прогресса
│   └── result.go         # Экран результата
├── price/
│   ├── loader/           # Загрузчик цен
│   │   └── loader.go
│   └── provider/         # Провайдер данных (MOEX)
├── store/                # Работа с БД
└── trading_dates/        # Расчёт торговых дат
```

## Архитектура

Приложение построено на BubbleTea — библиотеке для создания TUI на Go.

### Screen-driven навигация

Модель содержит текущий экран и переключает обработчики:

```go
switch m.Screen {
case ScreenTickers:
    return m.TickerScreen.Update(msg)
case ScreenDates:
    return m.DatesScreen.Update(msg)
// ...
}
```

### Паттерн экрана

Каждый экран реализует интерфейс:
- `Update(msg tea.Msg) (tea.Model, tea.Cmd)` — обработка событий
- `View() string` — рендеринг

### Прогресс

Loader отправляет обновления через канал. Model мониторит его через `watchProgress()`:

```go
func (m *Model) watchProgress() tea.Cmd {
    return func() tea.Msg {
        progress, ok := <-m.Loader.Progress()
        if !ok {
            return nil
        }
        return progress
    }
}
```

## Лицензия

MIT