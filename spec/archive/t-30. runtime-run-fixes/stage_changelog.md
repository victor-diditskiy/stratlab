# stage_changelog — t-30. runtime-run-fixes

Статус по этапам флоу разработки (`task_flow.md`).

| Этап | Prompt | Статус | Примечание |
|------|--------|--------|-----------|
| 1. Определение этапа | task_flow шаг 1 | done | Задача выбрана: t-30 runtime-run-fixes |
| 2.1 Proposal → Requirements | 00-proposal-to-requirements.md | done | requirements.md готов |
| 2.2 Requirements → Acceptance criteria | 01-requirements-to-acceptance-criteria.md | done | acceptance_criteria.md готов |
| 2.3 Architect constraints | 02-architect-constraints.md | done | constraints.md готов |
| 2.2 Requirements → Acceptance criteria | 01-requirements-to-acceptance-criteria.md | pending | |
| 2.3 Architect constraints | 02-architect-constraints.md | pending | |
| 3. Верификация | 03-verification.md | ✅ | verification.md создан, статус «ГОТОВО К РЕАЛИЗАЦИИ». Добавлен AC-EDGE.11 (ErrLeaseHeld на пути старта, треб. 11); исправлена опечатка AC-ERR.1. В план (04) перенесены: точная семантика счётчика retry GetOrders и выбор подхода EDGE.9/ERR.4 (рекоменд. — подтверждать владение до движка). |
| 4. Построение плана | 04-task-list.md | ✅ | plan.yaml создан по ТОЧКАМ ИЗМЕНЕНИЙ: 5 фаз (1-слой хранения AmIOwner → 2-supervisor.go все owner-guard'ы → 3-position retry GetOrders → 4-cmd fail-fast порт → 5-интеграция мульти-рантайм). Подход EDGE.9/ERR.4 — владение подтверждается до движка; retry MaxAttempts=4 (1+3), Backoff=[200,400,800]. |
| 5. Реализация | 05-task-execution.md | 🔄 | phase-1..4 ✅. phase-5 ✅ (интеграция мульти-рантайм: RunManager_MultiInstance_OwnershipOnSharedDB + ссылки на существующие store-интеграции; checkpoint_phase-5.yaml; short-mode зелёные, рантайм-прогон на реальной БД — на хосте с TEST_DATABASE_URL). |
| 6. Финальная верификация | 06-final-verification.md | ✅ | final-verification.md «ПРОЙДЕНО»: 23 AC (HAPPY 7 + EDGE 11 + ERR 5) все ✅, требования 1–12 ✅, constraints ✅, кодстайл ✅, связанные файлы обновлены; open-пункты не блокеры (рантайм-прогон интеграций на БД, ручной smoke порта). |
| 7. Доработки | 07-fixes-and-updates.md | ✅ (N/A) | fixes-and-updates.md отсутствует (нет входных задач); финальная верификация (шаг 6) не выявила проблем — все 23 AC ✅. По флоу шаг 7 блокирован отсутствием входного файла; задача закрыта по решению пользователя «если доработок нет — завершай задачу». Открытые пункты (не блокеры): рантайм-прогон интеграций на БД (TEST_DATABASE_URL) и ручной smoke fail-fast порта при развёртывании. |
| Итог | — | ✅ | t-30 завершена: 5 фаз реализованы (план по точкам изменений), checkpoint_phase-1..5.yaml, final-verification.md «ПРОЙДЕНО» (23 AC). Готово к коммиту. |

## Заметки
- Три слоя решения: L1 (fail-fast инстанс-лок), L2 (owner-guard AmIOwner), L3 (retry GetOrders).
- В коде ни один слой не реализован (проверено: `AmIOwner`, `pg_advisory_lock`, retry на `GetOrders` отсутствуют).
- В proposal.md / draft_plan.yaml указан `t-29` в полях `task_id`/заголовке — расхождение с именем каталога **t-30**; уточнить при формировании документации.

## Решение заказчика (Step 2.1, важно)
- **Глобальный инстанс-лок (L1 как в proposal) ОТМЕНЁН.** Множественные рантаймы на одной БД — штатный сценарий (запуск пакетами), запрещать нельзя.
- Гарантия «два рантайма не владеют одним роботом» обеспечивается: уникальный партиальный индекс `robot_runs(robot_id)` при live-статусах (уже есть, T-28) + **owner-guard (L2)** на финализации/teardown.
- Конфликт метрического порта `:9090` → **fail-fast (exit 1)**, не глобальный лок.
- L3 (retry `GetOrders`) — сохраняется как снижение ложных CRITICAL.
- **Дополнено (треб. 11/12):** ограничение на пути старта — рантайм НЕ запускает робота, которым владеет другой рантайм (движок только после успешного `AcquireRun`; `ErrLeaseHeld` → не стартовать/не писать статус/не в active). Take-over не трогает живого владельца; lease-off только для одноинстансных прогонов.

