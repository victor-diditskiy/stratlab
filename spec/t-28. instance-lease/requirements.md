# Требования: instance-lease — защита от двух рантаймов на одних роботов (t-28)

## Резюме задачи
Защита per-robot от параллельной торговли двух процессов на одних роботах: владение живым run'ом
фиксируется в БД (lease/ttl на `robot_runs`), второй рантайм не поднимает чужого живого робота.
Смерть владельца (краш/SIGKILL) обнаруживается за конечное время по истечению lease — второй
рантайм зачищает мёртвый run и честно take-over'ит робота. Попутно закрывается stuck-sweep
(бэклог t-24, пункт 2): зачистка orphaned живых run'ов.

## Уточнения
[Q]: Какое допустимое окно простоя робота при take-over (определяет дефолт LeaseTTL)?
[A]: ≤120s → дефолт LeaseTTL = 120s (консервативно: надёжность против GC-пауз/VM-фризов важнее
     скорости подхвата; движок минутных свечей).

[Q]: Как классифицировать потерю lease живым владельцем (heartbeat-промах)?
[A]: Краш по ИТОГУ run'а (Finish(crashed, exit_reason=lease_lost)), но БЕЗ MarkError и БЕЗ
     расхода backoff-бюджета. Причина: MarkError от просроченного владельца переводит
     robots.status=error в общей БД → НОВЫЙ владелец увидит «не running» и остановит робота,
     которого только что забрал (кросс-рантайм-интерференция). Без MarkError робот остаётся
     desired running — новый владелец продолжает торговать, а бывший просто повторяет Acquire
     каждый тик (режим «запасной владелец», способность take-over сохраняется — errored-парковка
     не наступает). Отдельная ветка onTerm (ReasonLeaseLost), общий ReasonLost (потеря ценового
     стрима → MarkError+backoff) не трогается.

[Q]: Lease-режим в проде — всегда или через конфиг-флаг?
[A]: Всегда включён (InstanceID генерится во всех процессах робота). Выключенный режим
     (InstanceID="") существует только для юнит-тестов/бэктестов; конфиг-флага on/off нет.

## Финальные требования
1. **Не-дубль (G1).** Второй рантайм НЕ поднимает робота, чей живой run принадлежит живому
   первому рантайму. Гарантия жёсткая: частичный unique index на `robot_runs` — два живых run'а
   одного робота невозможны даже при гонке (вставка → unique_violation → `ErrLeaseHeld`).
2. **Take-over (G2).** Смерть владельца обнаруживается за ≤ LeaseTTL; второй рантайм зачищает
   мёртвый run (status=crashed, exit_reason=lease_expired) и перезапускает робота штатным путём
   (Restore книги из БД, fresh-старт). Окно простоя робота ≤ LeaseTTL + 1 тик реконсиляции.
3. **Stuck-sweep (G3).** Orphaned живые run'ы с истёкшим lease зачищаются: per-robot при
   Acquire + глобально раз в тик реконсиляции; зомби не копятся в `CountByStatus('running')`.
4. **Видимость владельца (G4).** `owner_instance` хранится в БД у живых run'ов и СОХРАНЯЕТСЯ
   в истории после финализации (не обнуляется) — «кто держит/держал робота» виден всегда.
5. **Единые часы БД.** Все решения об аренде — SQL-предикат `lease_until < now()`; рантайм
   никогда не сравнивает свои часы с lease. TTL ставится `make_interval` в SQL.
6. **Heartbeat.** Каждый тик реконсиляции — один UPDATE-продление lease всех своих активных
   run'ов с `RETURNING id`; непродлённые id → Stop(ReasonLeaseLost, ErrLeaseLost) → onTerm:
   Finish(crashed, lease_lost) + повтор Acquire на следующем тике, БЕЗ MarkError и БЕЗ
   расхода backoff-бюджета (см. уточнение 2 — защита нового владельца от stale-MarkError).
7. **Owner-guard на MarkRunning.** Перевод run'а в running проверяет владение (WHERE
   owner_instance); 0 строк → ErrLeaseLost (защита от воскресения зачищенного run'а).
8. **Конфликт владения — не ошибка робота.** `ErrLeaseHeld` при Acquire: робот не стартует,
   БЕЗ MarkError/backoff; rate-limited Warn (один лог в 30s на robotID). Метрики — вне скоупа.
9. **Режимы.** Lease всегда включён в проде; выключенный режим (InstanceID="") — только
   тесты/бэктесты: AcquireRun пишет (NULL, NULL), heartbeat/sweep не вызываются.
10. **Конфиг.** `LeaseTTL`, дефолт 120s (см. уточнение 1); YAML `supervisor.lease_ttl` +
    env `ROBOT_LEASE_TTL`; валидация `LeaseTTL >= 3*IntervalReconcile`.
11. **Безопасная миграция.** Pre-clean живых run'ов перед созданием unique index (защита от
    падения на дублях от старого бага); колонки nullable — откат безопасен.
12. **Вне скоупа.** Персистентность in-flight ордеров (t-27); метрики конфликта владения;
    process-level advisory lock (бэклог, гранулярность владения — уровень t-24 multi-robot);
    бесшовный take-over без окна простоя; SeedRobots-семантика саморегистрации (перевод робота
    в running при старте рантайма — существующее поведение t-24, не lease-логика).

## Известные корнер-кейсы (задокументированы, не меняют требований)
- **Флап при краше в гонке с соседом.** B может перехватить робота в окне между крашем run'а A
  и A's MarkError; затем B остановит робота (status=error), а A вернёт его по backoff. Сходится
  к исходному владельцу; несколько переключений принимаются.
- **Retry-каденс при ErrLeaseHeld.** Повтор Acquire каждый тик (~2s) — дешёвый SQL-поллинг
  с rate-limited Warn; backoff/errored для lease-конфликтов не применяются.
- **Lease-lost без другого рантайма** (DB-блаут > TTL у единственного): робот перезапускается
  сразу на следующем тике (без backoff-задержки) — быстрее прежнего crash-пути.

## Область изменений
- Домены этого сервиса:
  - store (`internal/store/robot_run_store.go`, миграции) — схема lease, AcquireRun/RenewLeases/
    SweepExpiredLeases/MarkRunRunningGuarded/FinishRun, удаление CreateRun/CloseStuckRuns;
  - trading_robot (`internal/trading_robot/run_manager.go`) — StartRun с ownerInstance/leaseTTL,
    guarded MarkRunning, sentinel-ошибки ErrLeaseHeld/ErrLeaseLost;
  - supervisor (`internal/trading_robot/supervisor/supervisor.go`) — heartbeat + глобальный sweep
    в reconcile, ветка ErrLeaseHeld в startRobot, lease-lost → Stop(ReasonLeaseLost) (НОВЫЙ
    reason, НЕ общий ReasonLost — он семантика потери ценового стрима);
  - di/config (`internal/di/robot_process.go`, `internal/config/supervisor.go`) — InstanceID,
    LeaseTTL (YAML/env/валидация).
- Зависимости от других сервисов: нет (только собственная PostgreSQL).
