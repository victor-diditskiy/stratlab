# Проверка спецификации t-70
verification_id: SPEC-001
Статус: ГОТОВО К ПЛАНИРОВАНИЮ
Входы: requirements/acceptance_criteria/constraints r1; delta COR-001 относительно циклов 1–2 proposal_review.md.
Проверяющий контекст: независимый; session3 не является автором REQ/AC/CON r1.

## Findings

Блокирующих замечаний нет. T70-R3/R4 корректно отражены в REQ-001, CON-002 и AC-EDGE-002.
T70-R2 остаётся вне COR-001; REQ-004 однозначно исключает новые reminders/metrics.

## Проверенные связи и ограничения

- `Runner.converge` → `ReconcileSymbol` → `RestorePositions` → `reconcileOpenClosing` → `restoreOpenActiveWarn`: подавление WARN возможно после существующих чтения и обновления held, без изменения торговых решений и reconciled gate.
- `brokerOrderFilledQuantity` нормализует fill как max(decimal, integer); decimal.String даёт сравнимое точное значение без потери дробной части. AC-EDGE-002 требует проверить изменение fill при прежнем статусе и исключение ExecId из ключа.
- `orderRefForPosition` использует OrderId-only lookup/evidence; source-scoped ExecId остаётся в `recoveryOrderError` и WARN. Контракт совместим с t-74 на HEAD 8980ccf.
- Владелец памяти — существующий segment; restart робота не создаёт новый segment. Успешный выход из ветки и подтверждённое отсутствие позиции завершают эпизод; ошибки не имитируют выход. CON-003 допускает очистку отсутствующей позиции по успешному held snapshot независимо от последующей ошибки другой операции.
- Live path t-65, классификация, выбор заявки, scheduler и транзакционные границы не меняются. SQL/RPC не нужны под memory lock; новых внешних зависимостей нет.
- AC покрывают требования; реализация требует дополнить evidence дробных значений, полей логов и persistence failure. Это работы этапа 05, а не пробел постановки.

Статический review кода и смежных контрактов; тесты на этом этапе не запускались. Исторический разбор T70-R1/R2 принят из proposal_review.md, новые продуктовые решения не вводились.
