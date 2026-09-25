# Domain skill: risk-manager (определение размера позиции)
_Для AI-агента. Обновлено: 2026-09-12 (по коду: граница risk_management, задел t-33 active-risk-manager)._

## Суть домена
`risk_management` — **граница определения размера позиции**, вынесенная из стратегии. Стратегия
публикует сигнал БЕЗ размера; решение «сколько открыть по сигналу» принимает `RiskManager` — зависимость
position-ядра (`PositionBook`). Это **единственный слой, который видит весь портфель** (книгу позиций),
поэтому граница живёт здесь, а не в стратегии.

Задача t-33 (active-risk-manager) — активные лимиты/управление риском; в коде пока только
placeholder-реализация, но интерфейс уже зафиксирован.

## Ключевые сущности (`internal/trading_robot/risk_management/risk.go`)

```go
type SizeRequest struct {
    RobotID   string
    Symbol    string
    Side      v1.Side
    Price     decimal.Decimal // действующая цена инструмента (источник решает сам)
    PriceStep decimal.Decimal
}

type RiskManager interface {
    ComputePositionSize(ctx context.Context, req *SizeRequest) (int64, error)
}
```
- `FixedAllocationRisk` — placeholder-реализация `RiskManager`: возвращает настроенный `Size`
  (по умолчанию `defaultSize = 1`). Поле `Size` вынесено для тестов/настройки.
- `NewFixedAllocationRisk()` — создаёт placeholder с размером по умолчанию.

## Контракт с ядром (важно)
- **`Size <= 0` → детерминированный отказ открытия** (ядро НЕ размещает заявку, AC-EDGE-RISK.1);
  отрицательное — инвариант-ошибка на стороне ядра.
- Поэтому `Size` НЕ подменяется дефолтом на ноль — `0` должен дойти до ядра как отказ.
- Вызывается ядром на **открытии** позиции и видит весь портфель.

## Где живёт код
- `internal/trading_robot/risk_management/risk.go` — интерфейс + `FixedAllocationRisk` + `SizeRequest`.
- Потребитель: `internal/trading_robot/position/book.go` (`NewPositionBook(..., riskManager, ...)`,
  вызов на открытии), тесты `internal/trading_robot/position/book_test.go`.

## Грабли
- Риск-менеджер — **единственный**, кому разрешено видеть весь портфель; не дублировать portfolio-вью в стратегии.
- `SizeRequest.Price/PriceStep` — действующие цены инструмента; откуда брать (свой Finam-клиент или hint
  из ядра) решает сам риск-менеджер (задел в `SizeRequest`).
- Пока placeholder — не закладывать в стратегию зависимость от «сайза из сигнала».

## Куда развивается (t-33)
Реальная формула (доля капитала, лимиты/риск-политика) подключится позже **без изменения интерфейса**
`RiskManager` — т.е. новый узел меняет только реализацию и её wiring, не ядро книги.

## Тестирование
- `position/book_test.go`: `newTestBookRisk`/`testRisk` (`FixedAllocationRisk`) — отказ при `Size<=0`
  (AC-EDGE-RISK.1) и нормальное открытие с заданным размером.
