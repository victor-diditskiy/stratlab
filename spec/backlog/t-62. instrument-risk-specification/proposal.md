# Proposal: Контракт identity инструмента и единиц количества (t-62)

Статус: COMPLETE; [итоговая проверка](final-verification.md) — ГОТОВО К ПРИЁМКЕ.
Приоритет: P0 — корректность сопоставления количества.

## Проблема и цель

Существующий `Security` и ticker-only helpers не предоставляют единый доказанный контракт identity,
единиц broker quantity и торговых параметров. Нельзя выводить quantity step из PriceStep или считать
quantity лотами только из-за наличия lot size. Это создаёт риск неверного сравнения количества T-73
и неверной денежной оценки/размера T-72.

Поставить типизированный контракт и рабочий provider для акций/фьючерсов: общие identity/provenance,
раздельная проверка достаточности для net и sizing. Unknown обязательные параметры приводят к отказу,
а не к догадке. Provider не вычисляет valuation/FX/margin и не решает, разрешено ли открытие.

## Принятый объём

2026-10-11 пользователь принял DEC-62-001–003 и поручил выбрать default TTL.
Действующее поведение и решения имеют единственного владельца в [requirements.md r7](requirements.md):

- рабочий provider, а не только DTO;
- явный настраиваемый instrument_spec_max_age с default 1h на границе конфигурации;
- раздельная полнота net/sizing; unknown units блокируют оба назначения.

T-62 не зависит от реализации T-53/T-72/T-73/T-36. Она поставляет вход для T-72/T-73;
production-подключение их торговых решений принимается в соответствующих задачах.
Глобальная миграция identity/history, изменение raw intake, торговые эффекты и стратегия вне задачи.

## Документы и источники

- [Требования](requirements.md) — поведение, scope, принятые решения и default TTL.
- [Критерии приёмки](acceptance_criteria.md) — нормативные AC-01–18 (ID первых 13 сохранены).
- [Ограничения](constraints.md) — владельцы, изоляция, совместимость и доказательства источников.
- [Ревью](proposal_review.md) — история двух циклов, source evidence и finding T62-R04.
- [Прогресс и handoff](status.md) — baseline, evidence и следующий этап.
- [T-72](../t-72.%20instrument-risk-valuation-evaluator/proposal.md) — valuation/sizing.
- [T-73](../t-73.%20net-position-reconciliation/proposal.md) — net/watermark.
- [Карта](../../contracts/README.md): владелец новой дельты reference-data;
  [методика](../../contracts/maintenance.md) и кандидат reference-data/r01 не доказывают готовность provider.

Кодовый baseline: b6cecce439f127894cab243e1c6f4942446ee539. Finam API закреплён как
`github.com/FinamWeb/finam-trade-api/go@v0.0.0-20260813094515-ac0abddcd07d`.
Подтверждённое и недоказанное не смешиваются: источник quantity step/minimum и некоторые class mappings
требуют проверки T62-R04, успешный runtime и завершённость T-62 не заявлены.

## История уточнения

До принятия решений proposal содержал рабочие R1–R5 и AC-01–13 двух циклов прямого review.
После входа в полный flow нормы распределены между requirements/AC/constraints; старые варианты
не являются вторым источником текущего поведения. Полный текст до принятия решений сохранён в
`/private/tmp/t62-review-20261011/before-accepted-decisions.zip`, более ранние снимки — в status/review.
Spec artifacts не удалялись. Никакой из документарных переходов не означает реализации или PASS тестов.

## Дельта r3
Добавить securities.step_price и подготовить атомарную на каждый контракт миграцию заполнения
отдельными запросами (REQ-013/014). Lot size и lot-aware sizing вынесены в T-83, P3;
фьючерсный sizing использует шаг котировки и его денежную стоимость без ContractSize.
