# Stage Changelog — t-41 strategy-warmup

Статусы этапов по `.claude/promts/task_flow.md`. Останавливаемся после каждого этапа до явного подтверждения.

## Шаг 2 — Формирование документации
- [x] 00 proposal → requirements.md (**requirements.md создан**; вопросы уточнены: brokerTime в WarmUp, частичный прогрев, край OpenDeal принят)
- [x] 01 requirements → acceptance_criteria.md (**acceptance_criteria.md создан**: AC-HAPPY.1-4, AC-EDGE.1-7, AC-ERR.1-2 + skills)
- [x] 02 architect → constraints.md (**constraints.md создан**: специфика дельты — 6 файлов, частичный прогрев, day-фильтр, горизонт to=now, не трогаем провайдер/store/HandleCandle)
- [x] Доревью постановки (додумки): реальная механика = частичный прогрев (полное предвычисление koef почти недостижимо, `open=end+1`); мёртвая зона [Start, Start+лат); кламп-валидация `to=now`; нормализация дат UTC; AC-ERR.2 переформулирован; ticker из отфильтрованного слайса. Внесено в proposal/requirements/AC/constraints.

## Шаг 3 — Верификация
- [x] 03 verification (**verification.md создан**: статус «ГОТОВО К РЕАЛИЗАЦИИ (с уточнениями)»; 0 блокеров, 4 минорных)
- [x] Дорешение пользователя: `securities` — ОБЯЗАТЕЛЬНАЯ зависимость (`NewFuturesUniversalClassic` падает при nil, сигнатура с `error`); ветка nil-стора у `setSecurityBy`/WarmUp удалена. Внесено в requirements (Уточнения/4.3), AC-EDGE.3, constraints (компоненты/тесты/радиус: runner_wiring.go + cmd main.go), verification.md (ВАЖНАЯ → решена)

## Шаг 4 — План
- [x] 04 task-list (**plan.yaml создан**: 4 фазы, 7 задач; интерфейс/конструктор → движок → бизнес-логика WarmUp → интеграционные тесты и регрессия)

## Шаг 5 — Реализация
- [x] 05 task-execution (**ВЫПОЛНЕНО**: 4 фазы / 7 задач; чекпойнты checkpoint_phase-1..4; scope-пакеты engine/strategies/supervisor зелёные в -race; интеграция движок+реальная стратегия для AC-HAPPY.1 / AC-EDGE.5; дедуп AC-EDGE.4 и кламп AC-EDGE.9)

## Шаг 6 — Финальная верификация
- [x] 06 final-verification (**final-verification.md создан**: ГОТОВО; все требования/AC-1-9/ERR/constraints закрыты; scope-пакеты зелёные в -race; отмечены предсуществующие фейлы position/risk вне зоны)

## Шаг 7 — Доработки
- [ ] 07 fixes-and-updates
