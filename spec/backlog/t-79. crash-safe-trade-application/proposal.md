# Proposal: Crash-safe применение брокерских сделок (t-79)

Статус: BACKLOG / PROPOSAL; требуется подтверждение постановки перед этапом 00.

## Проблема

T-53 выбрала простую атомарную сериализацию concurrent resolver в account/trade scope. Она устраняет
гонку выбора attribution, но не делает durable attribution и эффект T-34 в PositionBook одной
атомарной операцией. При падении между этими шагами сохранённое решение может не получить эффект;
при обратном порядке сбой до фиксации результата может привести к повторному эффекту. Логи помогают
расследовать только обнаружимые исходы и не гарантируют recovery.

## Сравнение вариантов

### Простой вариант, выбранный для T-53

- Атомарно сериализует resolver по account/trade identity; проигравший перечитывает результат.
- Несовместимые evidence переводятся в conflict до robot apply.
- Преимущества: локальный объём, меньше состояний и связей с T-34; быстрее закрывает concurrent
  resolver race и позволяет отдельно выпустить lossless intake.
- Минусы: не закрывает crash window между durable attribution и PositionBook apply. Structured logs
  показывают известные partial/unknown outcomes, но сами не восстанавливают потерянный эффект.

### Полноценный crash-safe вариант — предмет этой задачи

Исследовать и зафиксировать, затем реализовать durable apply-intent/receipt и recovery протокол, который
не теряет эффект и не применяет его повторно при сбое между store и T-34. Предпочтителен durable intent
с идемпотентным T-34 apply и reconciliation незавершённых intent. Если общей транзакции нет, границы
подтверждения и повторов должны быть явными и проверяемыми.

Преимущество — закрытие потери/дублирования robot effect после restart. Цена — новые durable states,
контракт между T-53 и T-34, recovery path, SQL/DI изменения и проверки отказа на каждом переходе.
Текущие интерфейсы T-34 нужно исследовать до выбора механизма; возможность общей транзакции не
предполагается заранее.

## Предлагаемый результат

Для каждого account/trade fact attribution и robot apply имеют durable, идемпотентный и восстанавливаемый
протокол. После restart система сходится к одному применённому эффекту либо к видимому оператору
terminal conflict/error, не объявляя unknown outcome успешным. Исходный факт, attribution evidence и
история попыток остаются аудируемыми.

## Проверки и границы

- Сбой после записи intent, до T-34 apply.
- T-34 применил эффект, но подтверждение не сохранилось; recovery не дублирует его.
- Повтор live/catch-up/replay и конкурентный resolver остаются идемпотентными.
- Противоречивый resolver/operator evidence не переносит уже применённый факт между позициями.
- Account/trade isolation и T-34 ownership проверяются на test DB/fake boundaries без production broker
  и shares_analyzer.

## Зависимости

- T-53 предоставляет raw inbox, attribution arbitration и логи остаточных partial/unknown outcomes.
- T-34 владеет canonical robot fills, VWAP, gross PnL и PositionBook apply; текущая idempotency/recovery
  граница проверяется до выбора протокола.
- T-63 предоставляет account-scoped identity/store guards.

T-79 не блокирует ранний lossless intake и простой resolver arbitration T-53; строгая crash-safe гарантия
остаётся отдельным результатом этой задачи.
