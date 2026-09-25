# Верификация: Фикс фантомного перевода open|closing позиции в failed на рестарте (T-31)
Статус: **ГОТОВО К РЕАЛИЗАЦИИ**
Проблем: 0 блокеров, 0 важных, 0 минорных (2 минорных исправлены)

## Проблемы

## Чеклист

### Полнота
✓ Каждый AC имеет стратегию теста — AC-HAPPY.1-5, AC-EDGE.1-7, AC-ERR.1-3 сопоставлены с существующими
  и планируемыми unit-тестами пакета `position` (book_test.go / book_recovery_closing_test.go).
✓ Все ERR описаны — AC-ERR.1 (GetOrders), AC-ERR.2 (MarkFailed), AC-ERR.3 (персист draft).
✓ EDGE явны — AC-EDGE.1-7 покрывают рассинхрон, терминальную закрывающую/открывающую заявку, идемпотентность, side-сверку,
  draft-rollback.

### Согласованность
✓ requirements ↔ AC — требования 1-9 согласованы с AC-HAPPY.1-5/AC-EDGE.1-7/AC-ERR.1-3 (без противоречий).
✓ AC ↔ constraints — constraints «Специфика задачи» точно отражает AC (restoreKeptHeld→HAPPY.1/EDGE.1,
  failInconsistentClosing→EDGE.1/2/ERR.2, терминальная закрывающая заявка open→EDGE.3, терминальная открывающая→EDGE.4,
  сохранение FILLED/активных веток→HAPPY.2-5).
✓ constraints ↔ skills — соответствует code-style (pkg/errors Wrapf/Errorf, контекст первым параметром,
  интерфейсы у места использования) и skeleton (без новых точек входа/пакетов); НЕ дублирует базис.
  domain/store — поведение интерфейса positionStore без изменения схемы. ✅

### Реализуемость
✓ Ограничения конкретны — имена новых методов (`restoreKeptHeld`, `failInconsistentClosing`), файлы
  (book_recovery.go, book_recovery_closing_test.go, book_test.go, helpers_test.go) и target-строки указаны.
✓ Нет циклических зависимостей — новые методы — внутренние хелперы bookSegment, зависят только от
  существующих positionStore/readPosition/addOpen/removeFromHeld/logger.
✓ Нет выхода за сервис — фикс внутри `internal/trading_robot/position`; интерфейсы/DI/finam/store не трогаются;
  Trades-интеграция отклонена сознательно.
✓ Фейки гарантируют unit без БД — `newPositionsWith`, `brokerOrderSide`, `fakeOrders` (в т.ч. `failGet`,
  `fakePositions.failMarkFail`) подтверждены кодом.

### Тестируемость
✓ Каждый AC → минимум один тест (unit). Условия успеха/провала однозначны (статус в БД + held + наличие/
  отсутствие ошибки RestorePositions).
✓ Контраст open vs closing на одном пустом дневном срезе (AC-EDGE.1 vs AC-HAPPY.1) явно проговорён.
✓ Новый регресс-тест на сам баг (open + OpenOrderID + пустой дневной срез → остаётся open) добавлен в proposal.
✓ Идемпотентность повторного Restore (AC-EDGE.5) опирается на существующий `TestBook_RestoreTwice_Idempotent`.

## Замечание для планирования/реализации (окружение)
Рабочий каталог — worktree `session1`, в нём отсутствует код пакета `internal/trading_robot/position`
(код есть в главном чекауте). Перед этапом реализации необходимо решить: синхронизировать worktree с кодом
или вести реализацию в чекауте, где пакет присутствует. Это НЕ дефект спецификации.
