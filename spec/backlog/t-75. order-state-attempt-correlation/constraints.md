# Архитектурные ограничения: Корреляция order-state с попыткой (t-75)
Статус: ГОТОВО К ВЕРИФИКАЦИИ
Ревизия: 1
Входы: requirements.md r1; acceptance_criteria.md r1

## CON-001 — Единственный владелец attempt identity и evidence

T-69 остаётся единственным владельцем генерации/persistence attempt ID и client token, их соответствия broker comment, durable attempt lifecycle/evidence и связи attempt с account-scoped canonical `OrderRef`. T-75 использует read/consumer contract T-69 и не создаёт собственный ID, alias, journal или альтернативную запись attempt evidence. Если требуемая связь недоступна в финальном контракте T-69, интеграция T-75 блокируется; эвристический fallback запрещён.
Связи: REQ-001..004; AC-HAPPY-001, AC-COMP-002.

## CON-002 — Граница order-state consumer

T-75 ограничен live order-state без `OrderId`. При наличии `OrderId` остаётся действующий OrderId-first путь. При отсутствии ID разрешение выполняется по точному attempt token, account и watermark с проверкой, что attempt ещё current/eligible и ref остаётся текущим; все owner/side checks выполняются до передачи события в общий `PositionBook` apply path. T-75 не классифицирует broker status заново и не создаёт второго автора terminal position state.
Связи: REQ-001..005; AC-HAPPY-001, AC-COMP-001.

## CON-003 — Fail-closed и порядок эффектов

Неоднозначная/отсутствующая связь не вызывает `RecordEvidence`, fill write-through, order/position mutation или создание aliases. Успешная корреляция адресует сохранённый canonical `OrderId`; status/fill применяются существующими idempotent writers с ordering t-65. Ошибка корреляции или применения возвращается вызывающему stream owner с исходным типом/контекстом; частичный durable outcome обрабатывается по контракту t-69, а не маскируется как успешная атрибуция.
Связи: REQ-002..005; AC-EDGE-001/002, AC-ERR-001/002.

## Совместимость и внешние зависимости

- T-69 является блокирующей зависимостью для implementation/final acceptance T-75: необходимы финальные API и гарантии account-scoped attempt-token → canonical `OrderRef` lookup, включая source comment round-trip.
- T-65 задаёт сериализацию и монотонность применения состояния позиции; T-75 не заменяет его lock/order contract.
- T-74 потребляет результат для fallback и диагностики, но не блокирует остальные части T-74.
- Legacy comments остаются допустимы для прежних consumers, но не доказывают attempt identity для order-state без `OrderId`.
- `ExecId` остаётся source/operation-scoped; он не является attempt ID, order alias либо fallback identity.
