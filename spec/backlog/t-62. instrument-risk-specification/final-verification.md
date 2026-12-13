# Финальная проверка T-62

Статус: ГОТОВО К ПРИЁМКЕ. Проверка: исполнителем, 2026-10-12.
Область: REQ r7 / AC r6 / CON r5, source-contract.md, plan r2 / SPEC-003.
Baseline и итоговый снимок, команды и validation evidence: [status.md](status.md).

## Findings

Открытых замечаний в согласованной области нет.

## Проверенная дельта

Прослежены источники AssetService и securities → provider → immutable snapshot → проверки
net/sizing → автономное DI wiring. Поддержаны futures RTSX и shares MISX; другой MIC,
неоднозначная локальная identity, несовпадение broker identity и неполные обязательные данные
дают отказ. Архивная identity/Expiration не разрешают торговлю. Свежесть обоих обязательных
источников проверяется отдельно; повторное подтверждение не меняет content version.
Отмена, замещение, Stop и раздельные account/purpose проверены управляемыми конкурентными тестами.

Schema/store сохраняют NULL и точный step_price; legacy price_step преобразуется явно.
Реальный goose подтверждает отдельные транзакции, guards, продолжение после ошибки и повтор.
160 запросов literal 1 соответствуют manifest и требуемой группировке/сортировке.
Посторонние строки и price_step не меняются.

Сохранённые обязанности: reference-data владеет новым read contract; identity, order-management
и account-reconciliation сохраняют broker quantities и историю. Admission/valuation/net gate
остаются у T-36/T-72/T-73. Непокрытые опубликованной редакцией нормы остаются в task-local
REQ/AC/CON; новые постоянные редакции и включение в master здесь не заявляются.
Перенос report fixtures выделен отдельным EVD-REPORT, чужой spec WIP исключён из дельты.

## Доказательства и пределы

VAL-SOURCE/MIGRATION/CONTRACT/PROVIDER/WIRING/INTEGRATION/FINAL — PASS:
[актуальные evidence](status.md#актуальные-доказательства).
Финальные race tests и make lint относятся к последнему коду; после них изменены только документы.
Ранее выполненные build/report/generator checks сохраняют актуальность: их входы не изменились.
AC-01–18 подтверждены совокупностью source evidence, unit/component и изолированной БД.

Live broker, рабочая БД, полный store suite и будущие production consumers не проверялись
и не объявляются PASS. Перед запуском изменённого store оператору нужна schema migration;
порядок и ограничения описаны в [инструкции](../../../docs/robot/instrument-spec.md).
Миграции на основной БД агентом не выполнялись.

Knowledge: справочная ссылка на instrument metadata добавлена в store skill.
Backlog: T-62 DONE, исходящие зависимости сохранены и отмечены выполненными.

## Подтверждение при восстановлении — 2026-10-12

Текущие runtime/build/lint/generator/report результаты повторены на worktree 689f:
EVD-RESUME-GO/FINAL/GENERATOR/REPORT в status.md. Недоступный старый итоговый архив
заменён новым снимком проверенных входов; исторические записи не выдаются за новый запуск.
Вердикт ГОТОВО К ПРИЁМКЕ сохранён. Включение кода в master не выполнялось.


## Итог коррекции FIX-002 / task-1.2.2 — 2026-11-05

Статус дельты: ГОТОВО К ПРИЁМКЕ. Проверка исполнителем; независимость не заявляется.
Область: SQL заполнения step_price, generator, его unit/integration tests и описание устойчивого ключа.
Baseline, проверенный WIP и ограничения: [status](status.md#коррекция-устойчивого-ключа-миграции--2026-11-05).

Перенесён исправляющий commit Robotarium dfa0d90: локальный surrogate id не выбирает целевую строку.
REQ-014/AC-18 сохраняются: состав manifest, literal 1, порядок, отдельная атомарная операция,
возобновление, идемпотентность и отказ без перезаписи чужого инструмента.
Документированы точные timezone/NULL правила identity; runtime provider/история торгов не затронуты.
Дополнительно тест доказывает сохранность строки, занявшей прежний manifest id.

T62-ID-PY-01 и T62-ID-DB-01 PASS без SKIP; T62-ID-LINT-01 — 0 issues;
T62-ID-DIFF-01 PASS. T62-ID-GOPLS-01 остаётся ERROR workspace load, не подменяется PASS.
Блокирующих findings в текущем исправлении нет. COR-001 CLOSED, FIX-002 VERIFIED;
FIX-001 отменён как заменённый этим способом, исторический incomplete run не объявляется успешным.
Отдельный тестовый PostgreSQL остановлен. Основная БД не использовалась; миграция на ней не исполнялась.
Изменения пока не закоммичены.


## COR-002 / FIX-003 — CNY seed, 2026-11-05

Статус дельты: ГОТОВО К ПРИЁМКЕ. Task-1.2.3 COMPLETE; проверка исполнителем.
CNY-SEED-PY-01/PARSER-01 подтверждают устранение пропущенного INSERT для новой БД.
CNY-REPAIR-01 фиксирует отдельное порученное действие в shares_analyzer, а не тест:
20 INSERT закоммичены; независимое read-only чтение подтвердило 20 CNY и 160 futures,
правильные price_step/step_price. Миграции и их история не исполнялись/не переписывались агентом.
Database/absence/completeness guards исключают случайную повторную вставку;
повтор repair на заполненной БД намеренно отказывает до изменений.
Проверенные SQL/receipt и конкретные команды — в status.md. Блокирующих findings этой дельты нет.
Go-код не менялся. Код и SQL перенесены в рабочий master, без Git-коммита.
