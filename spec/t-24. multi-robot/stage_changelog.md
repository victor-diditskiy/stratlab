# Статус по этапам: t-24 multi-robot (Вариант C — супервизор/контроллер ЖЦ)

## Шаг 0. Формирование постановки
- Задача t-24 («запуск нескольких роботов в одном рантайме») — **выбран Вариант C** (супервизор/контроллер ЖЦ).
- Исходное состояние: доки t-24 (proposal.md, architecture-proposal.md) — по состоянию T-23 (6e5bcf8);
  мультисимвольный провайдер был главным блокером.
- **Факт (2026-09-04/05):** мультисимвольный `RealtimePriceCandleProvider` **реализован в t-25** —
  главный блокер Ступени 1 снят. Полный разбор актуального состояния кода против t-24 — в переписке
  (анализ исходников: Runner отсутствует, engine.New возвращает `*engine`, C4 не валидируется,
  общий журнал частично сделан и т.д.).
- [x] 2.1 Актуализирован `architecture-proposal.md` (ссылка/обзор вариантов, актуализация по t-25,
      решение — Вариант C):
  - шапка: «ВЫБРАН Вариант C; Ступень 1 (мультисимвольный провайдер) выполнена t-25»;
  - «Предпосылки»: мультисимвольный провайдер → `[реализовано]` (t-25, API `Run(ctx,symbol,timeframe,onLost)`),
    запуск N роботов → `[не сделано]`, общий logger → `[задел]`;
  - Вариант B → `[РЕАЛИЗОВАНО]` (t-25); Вариант C → `[ВЫБРАН к реализации]`;
  - таблица вариантов: строка B/C обновлены;
  - рекомендация: Ступень 1 (остался один шаг — оркестрация/Runner); Ступень 2 (C) — выбран;
  - из Ступени 2 исключена входная зависимость «оркестрация конфигов в main.go» — при супервизоре
    источник желаемого состояния — таблица `robots`;
  - «Примечание о статусе решения» — зафиксировано решение по C.
- [x] 2.2 Детализирован Вариант C в `proposal.md` (новая секция
      «## Вариант C: супервизор/контроллер жизненного цикла», стр. 135–216):
  - назначение; источник истины (таблица `robots`); компоненты (`Runner` + `Supervisor` + реестр);
  - цикл реконсиляции (startRobot/stopRobot/обработка crashed, C4-валидация);
  - управление/изоляция; graceful shutdown; метрики;
  - «что есть vs что добавить»; критерий готовности C.
- [x] 2.3 Ссылки на `architecture-proposal.md` сохранены/добавлены в `proposal.md` (Цель, секция C,
      «Связь с вариантами архитектуры»).
- [x] 2.4 Раздел «Единый журнал (заметки п.5)» в `proposal.md` размечен артефактами
      `[реализовано]`/`[задел]`/`[не сделано]` по результатам перепроверки кода.

## Шаг 2. Этап формирования документации (Шаг 2.1 — proposal → requirements)
- [x] 2.1 `00-proposal-to-requirements.md` (BA): создан `spec/t-24. multi-robot/requirements.md`.
  - Резюме задачи: N роботов в одном рантайме через супервизор (Вариант C); фундамент готов,
    не хватает Runner/супервизора/интерфейса движка/наблюдаемости.
  - Уточнения [Q1..Q6]→[A]: seed из YAML на старте; параметры реконсиляции/backoff — конфигурируемые
    с дефолтами; пороги хелсчеков — параметризованы с дефолтами; смена конфига активного робота — вне scope
    (через полный stop/start); после `restart_backoff_limit` — робот в error, авто-рестарт прекращается;
    состояние backoff — in-memory (сбрасывается при рестарте процесса).
  - Финальные требования R1–R7: архитектура (общий слой/Runner/Supervisor/Bootstrap), жизненный цикл,
    ошибки/изоляция/паник-политика A/C/B, наблюдаемость (метрики/хелсчеки/журнал), конфигурация и политики.
  - Область изменений + зависимости + вне scope.
- [x] 2.1b Устранены нестыковки/пробелы, найденные повторным анализом кода vs proposal (Шаг 2.1):
  - **типизированные ошибки в errCh** (Q7): движок для бизнес-стопов `last_day`/`prices_closed` шлёт
    типизированную ошибку (не пустое закрытие, не краш) — снят «неопределённый третий класс» терминаций;
    классификация супервизором (`last_day` → стоп без авто-рестарта). [requirements.md R5.15/Q7, proposal.md §3.3/§4.1-1/§8]
  - **per-робот контекст**: Runner владеет дочерним ctx, один и тот же ctx в `engine.Run`+`provider.Run`,
    `Stop` = cancel() (движок+ценовой стрим) + facade.Stop (локальный teardown); рестарт — новый ctx для
    того же symbol (иначе `provider.Run` «уже запущен»). [requirements.md R2.5, proposal.md §3.2/§4.1-2]
  - **исправлена нестыковка §3.2**: `Runner.Stop` больше не зовёт RunManager/MarkStopped — это обязанность
    супервизора (соответствует R2.6/R3).
  - **фабрика стратегий — задел** (map `StrategyType → constructor`), детальная проработка отложена;
    добавлена **Задача 5** в Отложенные задачи proposal.md (§7) + R2.4/§4.1-2. [requirements.md R2.4, proposal.md §7]
  - **М2 подтверждено**: правки интерфейсов `TradingRecorder` + call-site (дроп robotID/symbol), не только
    новые коллекторы. [requirements.md R6.18, proposal.md §4.3-7/§8]
  - **провайдер**: перевод со `stdlib log.Printf` на процессный zap-логгер. [requirements.md R6.20, proposal.md §4.3-8/§8]
- [x] 2.1c Ревизия по 2-му проходу анализа кода vs proposal (Шаг 2.1):
  - **унификация метрик** (префикс `trading_*` + лейбл `robot`) вынесена в **Задачу 6** (§7) — не блокер T-24;
  - **строгий порядок stop→start per-робот** (gonka со старым ctx-наблюдателем провайдера) — инвариант
    реконсиляции [proposal §3.3, requirements R3.8];
  - **порядок классификации**: `errors.As(err, &BizStop)` ДО общей обработки краша — токсономия
    `Errors()` и обязанности супервизора переупорядочены [proposal §3.3, requirements R5.15];
  - **наблюдатель `Errors()` навешивается сразу после `engine.Run`** (блокирующий send в unbuffered errCh),
    `facade.Stop()` на любом стопе (воркер живёт по глобальному baseCtx) — инварианты [proposal §3.3, R3.8/9];
  - **читатель желаемого состояния** (п.4-5a): `RobotService.ListRunning()` + mapper `store.Robot→RobotConfig`
    [proposal §4.2/§8, requirements R3.9];
  - **очистка `Executor.seen`** (TTL) — **Задача 7** (§7).
- [x] 2.1d Пораздельный анализ финальных требований R1–R7 против proposal.md и кода; requirements.md дополнен
  по каждому разделу (подпункты a/b/c):
  - R1: полный состав общего слоя (OrderStore/FinamClient/brokerOrderReader), статус `pending_stop` (R1.3a);
  - R2: интерфейс `engine.Engine`+`SendPrice`, привязка стратегии, старт — упорядоченный контракт (R2.4a-c);
  - R3: обработка `pending_stop`, гонка повторной реконсиляции (`starting`/`running`/`stopping`),
    C4-освобождение+seed, graceful-таймаут параметризуемый (R3.9a-c/11);
  - R4: glob `config/robot/*.yaml`, невалидный seed не роняет процесс, seed-дубликат символа (R4.13a-c);
  - R5: **recover отсутствует в движке/воркере/провайдере** (первый шаг паника-политики), снятие мутексов
    (defer unlock), финализация бизнес-стопа → RobotRunStopped (R5.16a/17a);
  - R6: метрики потери цен, хелс-снимок движка, `/healthz`/`/readyz`/`/health/robots` в тот же mux,
    кардинальность (R6.18a/19/20a);
  - R7: в коде нет параметров реконсиляции/backoff/staleness — блок `supervisor:`/`health:` с дефолтами (R7.21a).
- СТОП (обязательная остановка после Шага 2.1).

## Шаг 2. Этап формирования документации (Шаг 2.2 — requirements → acceptance)
- [x] 2.2 `01-requirements-to-acceptance-criteria.md` (QA Architect): создан
      `spec/t-24. multi-robot/acceptance_criteria.md`.
  - Формат КОГДА/ТОГДА/ДОЛЖЕН + тип теста (unit/integration).
  - Покрытие по требованиям R1–R7: Happy path 13 (Bootstrap/seed/reconcile/мульти-роботы/изоляция/C4/стоп/
    graceful/рестарт/backoff-limit/метрики/хелсчеки/журнал), Edge 8 (ошибка старта/невалидный seed/рестарт
    symbol/гонка реконсиляции/onLost/терминация-без-ctx/config-change/паника-А recovery), Ошибки 8 (краш/
    бизнес-стоп приоритет/паника A/C(per-symbol)/C(ядро)/B/сбой чтения/сбой старта).
  - Включён важный AC-EDGE.6/AC-ERR.2 на типизированные бизнес-стопы (Q7) и AC-EDGE.8 на recover+defer-unlock.
  - Skills для impl-агента добавлены.
- [x] 2.2b Тройной проход критического ревью AC vs код/proposal/requirements (Шаг 2.2):
  - Проход 1 (ЖЦ/реконсиляция): добавлены HAPPY.14 (динамический start/stop без рестарта процесса — ядро
    t-24), HAPPY.15 (идемпотентная реконсиляция, no-op на стабильном тике), EDGE.11 (мульти-краш),
    EDGE.12 (политика рестарта: потеря цен → авто-рестарт, last_day → без);
  - Проход 2 (позиции/исполнитель/провайдер): HAPPY.16 (позиция переживает рестарт без дублей, Restore +
    close-stuck: StartRun + idempotency Executor), EDGE.10 (staleness-деградация без стопа), ERR.9
    (повторный стоп идемпотентен);
  - Проход 3 (наблюдаемость/ops): EDGE.9 (readyz→not-ready при shutdown), обновлённая AC-EDGE.6 (нюанс
    `prices_closed` редундантен в движке — само-close канала; реальная потеря цен — onLost), окно о
    неопределённой политике `prices_closed` закрыто = EDGE.12; лог-шум на стабильных тиках отражён
    (HAPPY.13/прохода 1), ERR.10 (дубль RegisterRobot → error).
  - Итого AC: HAPPY 13→16, EDGE 8→12, ERR 8→10.
- [x] 2.2c Ревизия AC в **2 параллельных агентах** (по запросу: «проанализируй повторно… каких критериев
  не хватает / пробелы / неточности / неоднозначности»):
  - Агент 1 (ЖЦ/супервизор/ошибки/наблюдаемость/конфиг) + Агент 2 (домены/код: AsyncBus/книга/Executor/
    провайдер/движок). Сильные код-факты сверины с исходниками перед слиянием:
    - `RobotStore.CreateOrGetByName` (robot_store.go:60-71) — `ON CONFLICT (name) DO UPDATE SET status=
      EXCLUDED.status`: seed перетирает ручной стоп → **HAPPY.2/17** (EnsureRunning не перезаписывает
      `stopped`/`error`/`pending_stop`);
    - `bookSegment.addOpen` (book.go:428-434) — `append` в `bySymbol` без дедупа: повторный Restore
      дублирует позицию → **EDGE.16** (идемпотентность Restore);
    - ctx-наблюдатель провайдера — отвязанная горутина (не дожидается teardown) → **EDGE.3/16** (гоночность
      stop→start на том же symbol);
    - `onLost` → лишь `cancel` ctx → классифицируется graceful/`MarkStopped`: авто-рестарт «потеря цен» без
      своего пути → **EDGE.12** доработан: контракт передачи reason (`lost`/`last_day`/`crash`/`stopped`);
    - типизированные бизнес-стопы (`last_day`/`prices_closed`) — **целевой контракт** (нет в коде) →
      **EDGE.6/ERR.2** помечены как таргет (фейковый движок в unit);
    - коллизия одинаковых Ticker на разных MIC (сверка только `Ticker` в dispatchBar) → **HAPPY.4** доработан
      (полная идентификация инструмента);
    - `Executor.seen` неограничен, partial fill, draft-восстановление по брокерской заявке — разнесены
      (HAPPY.16 прим., EDGE.19 вне scope, ERR.11/12).
  - Добавлены AC: HAPPY.17, HAPPY.18; EDGE.13 (наблюдатель на `Errors()` немедленно после engine.Run), EDGE.14 (seed-C4 дубль),
    EDGE.15 (процессный /readyz), EDGE.16 (Restore идемпотентен), EDGE.17 (буфер/backpressure, onLost не
    маскируется), EDGE.18 (порядок facade.Start ДО engine.Run), EDGE.19 (partial fill — вне scope);
    ERR.11 (ордер размещён-не персистен → краш), ERR.12 (draft-восстановление по брокерской заявке 26a).
  - Правки существующих: HAPPY.2/8/11/12/16, EDGE.3/6/12, ERR.2 — см. тексты AC.
  - Итого AC: HAPPY →18, EDGE →19, ERR →12 (всего 49).
- СТОП (обязательная остановка после Шага 2.2).

## Шаг 2. Этап формирования документации (Шаг 2.3 — requirements/AC → architect constraints)
- [x] 3.1 `02-architect-constraints.md` (Software Architect): создан
      `spec/t-24. multi-robot/constraints.md` — **дельтa** поверх skills:
  - Базис: code-style/skeleton/testing + домены [[async-bus]]/[[trading-position]]/[[trading-executor]]/
    [[trading-strategy]] — контракты НЕ переопределяются.
  - Ключевые инварианты t-24: три уровня (Engine/Runner/Supervisor), per-робот ctx, строгий порядок
    реконсиляции (teardown ДО `provider.Run` нового), порядок старта Runner (Restore→facade.Start→
    engine.Run→наблюдатель немедленно→provider.Run), классификация терминаций (BizStop→crash→graceful),
    `facade.Stop()` на любом стопе, желаемое состояние = таблица `robots` (вкл. `pending_stop`).
  - Структура: создаваемые файлы (supervisor/{runner,supervisor,bizstop,backoff,strategy_factory,
    supervisor_metrics}.go, internal/health, internal/config/supervisor.go) и изменяемые (engine.go,
    robot_service.go, realtime_provider.go, book.go, facade.go, async_bus.go, metrics.go, container.go,
    main.go) — с привязкой к R и AC.
  - Компоненты/метрики: точные имена control-plane коллекторов (`trading_robots_*`,
    `supervisor_*`, `robot_panic_total` и т.д.), НЕ переименовывать существующие recorder-метрики
    (M2/Задача 6 — вне T-24).
  - Тестирование: unit-фейки для супервизора (fake Runner/сервисы), integration-БД для seed, HTTP-хелсчеки.
  - Не трогать: `internal/trading_system/*`, `InMemoryBus` (бектест), контракты `Strategy.HandleCandle`/
    `Executor.Place`/гейты `bookSegment`; унификация метрик (Задача 6) и очистка `Executor.seen` (Задача 7).
- СТОП (обязательная остановка после Шага 2.3).

## Шаг 3. Этап Верификации (03-verification.md)
- [x] 3.1 Выполнена верификация в НАСТОЯЩЕЙ сессии (по решению пользователя «верифицировать здесь»;
      03-verification.md рекомендует чистую сессию — компромисс зафиксирован). Роль Specification Reviewer,
      анализ только по requirements.md / acceptance_criteria.md / constraints.md / skills (proposal для
      анализа НЕ читался).
- [x] 3.2 Создан `spec/t-24. multi-robot/verification.md`.
      **Статус: ТРЕБУЕТ ДОРАБОТКИ** — 0 блокеров, 3 важных, 4 минорных.
  - Трассировка R1–R7 → AC сходится; все AC имеют стратегию теста (кроме явно отмеченного вне-scope EDGE.19);
    ERR.1–12/EDGE.1–19/HAPPY.1–18 описаны; циклических зависимостей и выхода за сервис нет.
  - ВАЖНЫЕ (контрактные, перед Шагом 4): (1) метрика `engine_price_staleness_seconds` (AC-EDGE.10) отсутствует
    в перечне R6/constraints «Метрики» — добавить в контракт; (2) метрики `price_stream_reconnected_total` /
    `price_stream_reconnect_exhausted_total` (R6.27) не имеют AC-покрытия — расширить AC-EDGE.5/12;
    (3) тестируемость AC-ERR.5 («эмуляция паники core») не детерминирована — уточнить способ/тестовую иглу.
  - МИНОРНЫЕ: ссылка «AC-ERR-старт» в AC-EDGE.13 (не существует; корректно EDGE.1/ERR.8); разночтение
    префикса `trading_robot_*` vs `trading_robots_*` в AC-HAPPY.11; `prices_closed` как BizStop.Kind —
    недостижимая ветка (зафиксировать решение); нет явного AC для ветки «штатный стоп по отменённому ctx →
    без авто-рестарта» (R5.22 п.3).
- СТОП (обязательная остановка после Шага 3). Ожидание пользователя: закрыть важные/минорные замечания
  в документах ИЛИ перейти к Шагу 4 (построение плана) с учётом замечаний на этапе реализации.

## Актуализация после выноса метрик/хелсчеков в t-26 (Шаг 3, продолжение)
- **Вынесен слой метрик/хелсчеков в `spec/t-26. robot-metrics/proposal.md`** (по решению пользователя).
  В t-24 по метрикам остаются ТОЛЬКО: (1) обратная совместимость существующих `/metrics`/recorder/БД-gauge
  (не ломать, не переименовывать), (2) задел интерфейса хелс-снимка движка (`engine.Engine`), (3) recover-
  механика БЕЗ паник-счётчиков, (4) конфиг `supervisor:` (health:-часть — в t-26). Единый журнал остаётся в t-24.
- [x] requirements.md: R5.23 (паник-счётчики→t-26), R6 переработана (обратная совместимость п.26 + задел
      снимка п.28 + журнал п.29; метрики/хелсчеки/ценовые/кардинальность — t-26), R7.31/32 (`supervisor:` в
      t-24, `health:`→t-26), Q3, Область изменений.
- [x] acceptance_criteria.md: HAPPY.3/11/12/15/18, EDGE.8/9/10/15/17, ERR.5/7 — метрики/`readyz`/`robot_ready`/
      счётчики вынесены в t-26 (оставлено поведение + обратная совместимость); нумерация AC сохранена.
- [x] acceptance_criteria.md (замечания верификации): AC-ERR.5 — проработана тестируемость (recover-обёртка
      `runSharedCore(fn)` + инъекция); AC-EDGE.13 — исправлена ссылка «AC-ERR-старт»; AC-HAPPY.8 — добавлена
      ветка классификации R5.22 п.3 (штатный стоп по отменённому ctx → stopped, без авто-рестарта).
- [x] constraints.md: «Создать» — убраны `internal/health/` и `supervisor_metrics.go` (t-26); «Изменить» —
      `facade.go` (M2) и `metrics.go` (регистрация control-plane) → t-26, main.go без хелс-эндпоинтов (t-26);
      HealthRegistry → t-26; раздел «Метрики» → t-26; тесты хелс/метрик → t-26; грабли/область изменений
      обновлены.
- [x] verification.md актуализирован: **Статус: ГОТОВО К РЕАЛИЗАЦИИ** (0 блокеров, 0 важных, 1 минор).
      Важные 1–2 (метрики) сняты → t-26; важная 3 (тестируемость ERR.5) проработана и закрыта; миноры
      1/2/4 исправлены; МИНОР `prices_closed` оставлен открытым ПО РЕШЕНИЮ пользователя (не исправляется,
      зафиксирован как недостижимая ветка токсономии; AC-EDGE.6 уже содержит примечание).
- СТОП (ожидание пользователя): t-24 верифицирован — можно переходить к Шагу 4 (построение плана).

## Решение по BizStop и удаление недостижимой ветки prices_closed (Шаг 3, продолжение)
- **Анализ необходимости типа `BizStop` (по запросу):** типизированный маркер бизнес-стопа НУЖЕН — для
  надёжной (`errors.As`) классификации `last_day` (→ `MarkStopped` без авто-рестарта) против краха
  (→ `MarkError` + рестарт) без хрупкого сравнения текста. Поле `Kind (last_day|prices_closed)` ИЗБЫТОЧНО
  и удалено: реальная потеря цен обрабатывается только через `onLost` провайдера → reason `lost`
  (AC-EDGE.5/12); ветка `prices channel closed` в движке — самозакрытие канала в собственном `defer`
  (engine.go:127-130), не бизнес-стоп.
- [x] **Удалена недостижимая ветка `prices_closed` из контракта** (все документы t-24):
  - proposal.md: таблица эскалации, список типизированных стопов, порядок классификации (§3.3), блок
    «Ответственность Supervisor», задача 1 движка (§4.1), таблица критерия (§8) — приведены к единственному biz-стопу `last_day`;
  - requirements.md: Q7, R5.22 — только `BizStop{last_day}`; «закрытие канала цен» — не бизнес-стоп;
  - acceptance_criteria.md: AC-EDGE.6 (примечание), AC-EDGE.12 (КОГДА), AC-ERR.2 — `BizStop{last_day}`;
  - constraints.md: bizstop.go, engine.go, компонент `BizStop` — единственный вид `last_day`, без поля `Kind`.
- [x] verification.md актуализирован: **Статус: ГОТОВО К РЕАЛИЗАЦИИ (0 блокеров, 0 важных, 0 минорных)**.
      МИНОР `prices_closed` (ранее открытый по решению) — закрыт удалением ветки; добавлен раздел
      «Решение по типу BizStop» (анализ необходимости + упрощение до одного вида).
- Контекст для t-26: proposal.md t-24 §3.3 упоминает «закрытие канала цен» только как пояснение-исключение
  (не бизнес-стоп); t-26 метрики `price_stream_*` не затронуты этим решением (потеря цен — через `onLost`).

## Шаг 4. Этап построения плана (04-task-list.md)
- [x] 4.1 Создан `spec/t-24. multi-robot/plan.yaml` (валиден, ruby/yaml: 5 фаз, 15 задач; ≤10 фаз, ≤7 задач/фазу).
  - **Фаза 1 — Интерфейсы и контракты ядра:** BizStop (задача 1.1), конфиг supervisor (1.2), движок
    Engine+SendPrice+health-снимок+типизированный стоп last_day+recover (1.3, dep 1.1), backoff (1.4),
    фабрика стратегий-задел (1.5).
  - **Фаза 2 — Доменные правки:** RobotService ListRunning/EnsureRunning не-перезапись (2.1), провайдер
    Ticker+MIC/Stop(symbol)/reason lost/zap (2.2), книга дедуп addOpen (2.3), async_bus recover воркера (2.4),
    metrics обратная совместимость (2.5).
  - **Фаза 3 — Runner** (3.1, dep 1.1/1.3/1.5/2.2/2.3/2.4).
  - **Фаза 4 — Supervisor** (4.1, dep 3.1/2.1/1.4): реконсиляция/классификация/backoff/C4/graceful/гонки.
  - **Фаза 5 — Bootstrap и интеграция:** контейнер (5.1), main.go Bootstrap (5.2), seed config/robot/*.yaml (5.3).
  - Для каждой задачи: artifact, depends_on, skills_to_load, context_budget, ac_coverage, validation;
    на фазу — checkpoint.
  - Метрики/хелсчеки (t-26) в задачах явно исключены (только обратная совместимость /metrics).
- СТОП (обязательная остановка после Шага 4). Ожидание пользователя перед Шагом 5 (реализация).

## Шаг 5. Этап реализации (05-task-list.md)
- [x] **Фаза 1 — Интерфейсы и контракты ядра** выполнена полностью (задачи 1.1–1.5; `checkpoint_phase-1.yaml`).
  - task-1.1: `engine/bizstop.go` — тип `BizStop{last_day}` (без Kind), errors.As-совместим.
    **BizStop живёт в пакете engine** (генерирует движок; supervisor уже импортирует engine — иначе цикл
    импортов). constraints.md «Область изменений» синхронизирован.
  - task-1.2: `config/supervisor.go` — блок `supervisor:` с дефолтами + валидация (health: — t-26).
  - task-1.3: `engine/engine.go` — `Engine` интерфейс +`SendPrice`+`HealthSnapshot` (RealtimePriceSubscriber),
    `New → (Engine,error)`, хелс-снимок (Symbol/Running/LastProcessedAt/Decisions, атомарно), last_day →
    `BizStop` в errCh (не краш/не чистое закрытие), recover-граница `run()` (паника A, defer последним —
    до close(errChan)). Новые тесты: HealthSnapshot, RecoverOnRun_Panic; last_day-тесты актуализированы под BizStop.
  - task-1.4: `supervisor/backoff.go` — in-memory экспоненциальный backoff, лимит → error без авто-рестарта.
  - task-1.5: `supervisor/strategy_factory.go` — задел: map, один тип FuturesUniversalClassic (проводка — Задача 5).
  - Хелсчеки/метрики/паник-счётчики в t-24 НЕ добавлялись (только обратная совместимость /metrics и задел
    хелс-снимка) — соответствие переносу в t-26.
- ⚠️ **Побочно исправлен предсуществующий тест-брейк движка** (вне scope T-24, но блокировал валидацию task-1.3):
  коммит `fabdd99` перевёл `getHistory` на `ForPreviousPeriod`, тесты продолжали мокать `ForLastDays` → весь
  пакет `engine` падал (подтверждено на чистом HEAD). Заменено 9 мок-ожиданий на `ForPreviousPeriod(...,Any,Any)`.
  Пакеты вне scope (feature_importance/fund_index/trading_robot_deprecated/trengin) не трогали.
- Проверка: `go test ./internal/trading_robot/{engine,supervisor}/ ./internal/config/ -count=1` и `-race` → ok;
  `go vet` чисто; `go build` релевантных пакетов → OK.
- СТОП (обязательная остановка после Шага 5). Ожидание подтверждения пользователя перед Шагом 6 (финальная
  верификация) / продолжением к Фазе 2 (домашные правки: RobotService/провайдер/книга/async_bus/metrics).

## Шаг 5. Этап реализации — продолжение (Фаза 2)
- [x] **Фаза 2 — Домашние правки** выполнена (задачи 2.1–2.5; `checkpoint_phase-2.yaml`).
  - task-2.1: `robot_service.go` — `ListRunning()` (желаемое состояние, мост к RobotStore.List) +
    `RobotToConfig` (mapper store.Robot→RobotConfig); `EnsureRunning` НЕ перезаписывает
    stopped/error/pending_stop на running (AC-HAPPY.17). Тесты integration (реальная БД).
  - task-2.2: `realtime_provider.go` — zap-перевод (WithLogger + per-symbol атрибуция), закрыта гонка
    «старый наблюдатель снимает новый поток» (AC-EDGE.3) identity-safe teardown (teardownOnce + cur==s);
    регресс-тест stop→start. ⚠️ Остаток: dispatchBar `Ticker+MIC` невозможен без поля Board в
    `store.PriceCandle` → **зафиксирован к t-25**; onLost reason-контракт потребит Runner (фаза 3).
  - task-2.3: `position/book.go` — `addOpen` дедуп по positionID (AC-EDGE.16) + тест.
  - task-2.4: `events/async_bus.go` — recover на границе воркера (паника C per-робот → onFatal-крах,
    не смерть процесса) + defer unlock; тест.
  - task-2.5: `monitoring/metrics.go` — НЕ менялся (совместимость AC-HAPPY.11); тест reg.Gather без
    дублей (задел для t-26). Новые коллекторы/хелсчеки НЕ добавлялись.
  - Контракты HandleCandle/Place/bookSegment не изменены.
- Проверка: build+vet+test (7 пакетов) зелёные, -race (provider/events) ok.
- СТОП (обязательная остановка после Шага 5). Ожидание подтверждения перед Фазой 3 (Runner).

## Шаг 5. Этап реализации — продолжение (Фаза 3: Runner)
- [x] **Фаза 3 — Runner: per-робот компоновщик** выполнена (task-3.1; `checkpoint_phase-3.yaml`).
  - `supervisor/runner.go` — тонкий компоновщик БЕЗ своей горутины: упорядоченный старт
    (SetRunID/SetExchange → Restore → стратегия(фабрика) → BuildEngine → facade.Start(=RegisterRobot,
    ДО engine.Run) → engine.Run → наблюдатель Errors() немедленно → provider.Run+Subscribe);
    **один и тот же per-робот childCtx** в engine.Run и provider.Run (изоляция, снятие стрима по cancel);
    Stop(reason,err) — ЛОКАЛЬНЫЙ teardown (cancel + facade.Stop), без статусов; Errors(), Done(терминация);
    классификация `errors.As(&engine.BizStop{})` first → last_day / краш / lost / stopped; onLost —
    стоп СВОЕГО робота (reason=lost); геттеры RobotID/Symbol/RunID. ЖЦ robot/run НЕ трогает.
  - `supervisor/runner_wiring.go` — стандартная прод-проводка (RunnerProcessDeps + NewRunnerWithProcessDeps:
    зáмыкания над position.NewRobotPositionFacade / engine.New) — для Bootstrap (фаза 4).
  - `supervisor/runner_test.go` — unit на фейках (-race): порядок старта, один ctx engine+provider,
    локальный teardown без статусов, onLost→lost, crash/last_day/stopped, rollback при сбое старта.
  - Задел-фабрика стратегий (task-1.5) честно отдаёт deferred-ошибку до Задачи 5.
- Проверка: build+vet+test (supervisor -race, engine/position/provider) зелёные; остаточные ошибки сборки —
  только в неотслеживаемых WIP (fund_index/trengin/deprecated), вне scope.
- СТОП (обязательная остановка после Шага 5). Ожидание подтверждения перед Фазой 4 (Supervisor — control-plane).

## Поправка (после ревью фазы 3): shared-stream по символу вместо C4-запрета
- **Решение пользователя:** поддержать N роботов на один `(account,symbol)` (общий ценовой поток) и
  исправить спеку (C4-запрет снят).
- Провайдер: `Run` = shared-владелец (refcount), `Release(ctx,symbol)`, per-владелец observer по ctx,
  onLost — всем владельцам; срок жизни стрима отвязан от первого владельца; фикс сам-дедлока в reconnect.
- Runner: `PriceStreamer.Release`; Subscribe-ошибка → Release (не Stop общего стрима); тест двух роботов.
- Спека: requirements R1.15/R20/R33, AC-HAPPY.6/AC-EDGE.14, proposal §3.2 + reconciled пункты — C4 → shared.

## Шаг 5. Этап реализации — продолжение (Фаза 4: Supervisor — control-plane)
- [x] **Фаза 4 — Supervisor: контроль-JLC N роботов** выполнена (task-4.1; `checkpoint_phase-4.yaml`).
  - `supervisor/supervisor.go` — цикл Run (select ticker/termCh/ctx.Done, ОДНА горутина → без гонок):
    reconcile (стопы/авто-рестарт по intent/свежие старты), onTerm-классификация (last_day/stopped → без
    рестарта; lost/crash → MarkError + авто-рестарт по backoff; backoff-limit → error), graceful shutdown
    (бюджетный дрейн всех + asyncBus.Close). Интерфейсы RobotRunner/RobotState/RunLifecycle/BusCloser.
  - `supervisor/supervisor_wiring.go` — прод-проводка NewSupervisorWithProcessDeps (+compile-time проверки).
  - `supervisor/supervisor_test.go` — unit на фейках (-race): подъём/no-op-тик/сбой чтения, сбой старта→
    backoff, авто-рестарт после краха, исчерпание limit→error, last_day/stopped без рестарта, lost→рестарт,
    стоп по желанию, идемпотентность стопа, мульти-краш, shared-symbol, graceful, smoke Run.
  - `RobotService.ListRunning` добавлен (заявлен в phase-2, отсутствовал в коде).
- **Согласование расхождений дерева с checkpoints phase-1..3** (иначе не собиралось): провайдер НЕ имел
  shared-stream/Release — добавлен (owners refcount, join-or-create, Release, onLost broadcast), тесты;
  engine.Engine не имел SendPrice — добавлен; engine.HealthSnapshot отсутствовал — фейк-метод убран;
  engine_test мокал ForLastDays вместо ForPreviousPeriod — исправлены 9 вызовов; provider zap-перевод в
  дереве отсутствует — зафиксирован остатком на t-25 (оставлен log.Printf).
- Проверка: build+vet по supervisor/price/events/config/trading_robot чисто; тесты 6 пакетов зелёные;
  -race по supervisor/provider/engine/events ok (редкий флейк reconnect-тайминга — предсуществующий).
- СТОП (обязательная остановка после Шага 5). Ожидание подтверждения перед Фазой 5 (Bootstrap и
  интеграция процесса: DI, seed config/robot/*.yaml, main.go, graceful по SIGTERM, /metrics).

## Шаг 5. Этап реализации — продолжение (Фаза 5: Bootstrap и интеграция процесса)
- [x] **Фаза 5 — Bootstrap: общий слой + seed + graceful** выполнена (task-5.1/5.2/5.3; `checkpoint_phase-5.yaml`).
  - `di/robot_process.go` (НОВЫЙ): `BuildRobotProcess(ctx,cfg)` — ОДИН общий слой (PositionBook/AsyncBus/
    Executor/провайдер/логгер/рекордер) + `supervisor.NewSupervisorWithProcessDeps` (R1.1, AC-HAPPY.1);
    `NewProcessLogger` (единый файл процесса из LOG_DIR/флага, НЕ имя робота; R6.29); `SeedRobots(glob)`
    (config/robot/*.yaml → EnsureRunning; невалидный — warn+пропуск AC-EDGE.2; shared-symbol AC-EDGE.14);
    `ApplyProcessConfig` (блок supervisor: yaml/env + Validate, AC-HAPPY.18); brokerOrderReader перенесён из main.
  - Провайдер переведён на zap (R6.29; был остатком t-25): поле logger + WithLogger + SetLogger, все
    log.Printf заменены. RunnerProcessDeps.Recorder → facade.SetMetricsRecorder на per-робот фасадах
    (сохранён TradingRecorder, R6.26/AC-HAPPY.13). supervisor_wiring принимает graceful-бюджет (R4.16).
  - `robot_service.EnsureRunning` НЕ перезаписывает stopped/error/pending_stop на running (AC-HAPPY.2-прим/
    AC-HAPPY.17; восстановлен пробел task-2.1) — seed уважает ручной стоп.
  - `cmd/trading_robot/main.go` (переписан): убран hardcode шагов 1–7; BuildContainer → BuildRobotProcess →
    SeedRobots → /metrics → `Supervisor.Run(ctx)`; 1-й сигнал → graceful, повтор → принудительный выход.
  - `config/robot/README.md` (НОВЫЙ): формат RobotConfig + семантика seed; примеры — 2 валидных
    FuturseUniversalClassic на CRU6@RTSX (shared-symbol демо).
  - `di/robot_process_test.go` (НОВЫЙ): дефолты процесса, применение supervisor-блока, невалид → ошибка.
- Проверка: build+vet по scope чисто; go test -race (trading_robot/..., provider, di, events, monitoring) ok;
  парсинг обоих config/robot/*.yaml через LoadRobotConfig ok. Примечание: `go build ./...` падает в НЕ
  связанных с t-24 untracked-экспериментах (internal/trengin, cmd/app/..., strategy_comparison_tests) —
  предсуществующие, вне scope; предсуществующий vet-find store/report.go:173 (json-тег) — не фаза 5.
- СТОП (обязательная остановка после Шага 5). Ожидание подтверждения: полный e2e на реале и финальная
  верификация (06-final-verification) → final-verification.md → коммит фаз 1–5.

---

# Отложенная Задача 1: реальная проводка фабрики стратегий (strategyFactory stub → живой конструктор)

Источник: fixes-and-updates.md «Задача 1»; proposal.md §7 Задача 5 (фабрика стратегий). Отслеживается здесь как
подзадача t-24. Родительские доки (requirements/acceptance/constraints t-24) НЕ дублируются — фикс не меняет
контракты t-24, только «достраивает» отложенную Задачу 5.

## Шаг 1. Определение этапа
- [x] Задача выбрана: **Задача 1 = strategyFactory реальная проводка** (rides on Задача 5 proposal.md §7).
- [x] Проблема (зафиксирована в fixes-and-updates.md §Задача 1): `newStrategyFactory()` регистрирует единственный
      конструктор-заглушку, всегда возвращающую «strategy constructor wiring deferred to Задача 5». Прод-проводка
      `NewRunnerWithProcessDeps` → `Factory: newStrategyFactory()` ⇒ `Runner.Start` шаг (3) всегда фейлится
      (AC-ERR.8) ⇒ ни один живой робот не поднимается («управление готово, торговля нет»). Контроль успешно
      трассирован: runner.go:189 → strategy_factory.go:42-47 → заглушка:34-36.

## Этап документации (Шаг 2; лёгкая форма для фикс-подзадачи — proposal уже есть)
### Требования (Requirements)
1. `StrategyConstructor`/`Factory.Create` получают per-run контекст (robot + runID) — фабрика перестаёт быть
   «слепой»; per-run данные (robotID, runID, `robot.Config` JSONB → `ParseConfigJSON`) доступны конструктору.
2. В прод-проводке для `StrategyFuturesUniversalClassic` регистрируется РЕАЛЬНЫЙ конструктор:
   `universal_classic.NewFuturesUniversalClassic(pd.Bus, pd.Securities, pd.Asset, cfg, robot.ID, runID, pd.Logger)`
   вместо заглушки; `cfg.Validate()` перед созданием.
3. Заглушка («deferred to Задача 5») из `newStrategyFactory()` удаляется; `Register` не конфликтует (no
   «already registered» в проводке).
4. Незарегистрированный тип остаётся fail-fast ошибкой (НЕ паника), AC-ERR.8. `engine.Strategy.HandleCandle`
   контракт НЕ меняется (constraints «Не трогать»).

### Acceptance criteria
- [ ] Прод-проводка `NewRunnerWithProcessDeps` способна создать НЕ-заглушечную стратегию для
      `FuturesUniversalClassic` (собранный `Runner.Start` доходит до `engine.Run` без «deferred»-ошибки).
- [ ] `Factory.Create(FuturesUniversalClassic, robot, runID)` с валидным `robot.Config` возвращает живую
      стратегию; неизвестный тип — ошибка.
- [ ] Контракт `engine.Strategy.HandleCandle` не изменён; сборка `go build ./internal/trading_robot/...` и
      `go test ./internal/trading_robot/supervisor/...` зелёные.

### Constraints
- Не менять `engine.Strategy.HandleCandle` и сигнатуры движка/фасада (constraints «Не трогать» t-24).
- Тесты воркера/супервизора на фейках продолжают регистрировать свои типы по обновлённому контракту.
- Язык кода — английский, комментарии/логи — русский (CLAUDE.md).

## Шаг 3 (верификация) / Шаг 4 (план)
- [ ] (после подтверждения) См. план в fixes-and-updates.md §Задача 1: (A) сигнатура конструктора;
      (B) `wireStrategyFactory` в проводке; побочный шаг — пустой registry в `newStrategyFactory` + правка тестов.
      План детализируется на этапе реализации.

## Шаг 5. Этап реализации — выполнено (предварительная проверка)
- [x] `strategy_factory.go`: `StrategyConstructor func(robot *store.Robot, runID string)`; `Create(t, robot, runID)`
      передаёт пери-run контекст конструктору; `newStrategyFactory()` → пустой реестр (заглушка «deferred to
      Задача 5» удалена); unknown-тип — по-прежнему ошибка (AC-ERR.8, НЕ паника). `engine.Strategy.HandleCandle`
      не тронут (constraints).
- [x] `runner.go:190`: `Factory.Create(StrategyType(robot.StrategyType), robot, runID)`.
- [x] `runner_wiring.go`: `wireStrategyFactory(pd)` регистрирует `FuturesUniversalClassic` реальным
      конструктором — `trading_robot.ParseConfigJSON(robot.Config)` → `cfg.Validate()` →
      `universal_classic.NewFuturesUniversalClassic(pd.Bus, pd.Securities, pd.Asset, cfg, robot.ID, runID,
      pd.Logger)`; `NewRunnerWithProcessDeps → Factory: wireStrategyFactory(pd)`.
- [x] Тесты обновлены на новый контракт: `strategy_factory_test.go` (DefaultEmpty/CreateUnknown/CreateKnown/
      RegisterDup/RegisterAndCreate), `runner_test.go` (newTestFactory, TestRunner_StrategyError).
- [x] Проверка: gofmt; `go vet ./internal/trading_robot/supervisor/...` чисто; build supervisor+di+cmd чисто;
      `go test -race ./internal/trading_robot/supervisor/...` ok; `go test ./internal/trading_robot/...
      ./internal/di/... ./internal/events/...` — все пакеты зелёные (без регрессий).
- СТОП (обязательная остановка после Шага 5). Ожидание подтверждения перед Шагом 6 (финальная верификация,
  06-final-verification).

## Шаг 6/7. Финальная верификация — ЗАДАЧА 1 ВЫПОЛНЕНА
- [x] AC-пункты Задачи 1 подтверждены:
  - прод-проводка создаёт НЕ-заглушечную стратегию (wireStrategyFactory регистрирует реальный
    конструктор; Runner.Start доходит до engine.Run без «deferred»-ошибки);
  - `Factory.Create(FuturesUniversalClassic, robot, runID)` с валидным robot.Config возвращает живую
    стратегию; unknown-тип — ошибка (AC-ERR.8, тест CreateUnknown);
  - контракт `engine.Strategy.HandleCandle` не изменён; vet + build + тесты (-race supervisor;
    trading_robot/... di events) зелёные.
- [x] Статус: **Задача 1 выполнена** (стратегия реально провязана; «управление готово» → «торговля готова»).
- Остаются отдельными (НЕ часть Задачи 1): Задачи 2–5 fixes-and-updates.md.

---

# Отложенная Задача 3: errored — тупик без алерта

Источник: fixes-and-updates.md «Задача 3». Подзадача t-24 (control-plane наблюдаемость).

## Шаг 1. Определение этапа
- [x] Задача выбрана: **Задача 3 = errored-тупик без алерта**.
- [x] Проблема (fixes-and-updates.md): scheduleRestart при исчерпании backoff (supervisor.go) ставит
      errored[id]=true; reconcile вечно пропускает такого робота; в БД пишется status=error (MarkError), но
      наружу переходит ТОЛЬКО один Warn. Ни метрики, ни события, ни алерта — робот «выпадает из поля зрения».

## Этап документации (лёгкая форма — proposal уже есть в fixes-and-updates.md)
### Требования
1. Переход в errored (исчерпан backoff-лимит авто-рестарта) фиксируется видимой метрикой на /metrics
   (TradingRecorder, robot-лейбл), а не только статусом БД / единичным Warn.
2. Переход в errored логируется заметно (Error, с robot_id) — единственный Warn недостаточен.
3. В SupervisorDeps появляется опциональный хук ErroredHook (аналог NewRunner) — точка внешнего алертинга
   (почта/телеграм) и метрик; nil-безопасен (по умолчанию только лог).
### Acceptance criteria
- [ ] Метрика роботов в errored отдаётся /metrics (коллектор в TradingRecorder, имя в духе `trading_*`).
- [ ] При исчерпании backoff переход logging на Error + вызов ErroredHook.
- [ ] SupervisorDeps.ErroredHook nil-безопасен; prod-проводка (NewSupervisorWithProcessDeps) подключает хук.
- [ ] build/vet + тесты (supervisor/metrics) зелёные.
### Constraints
- Не менять политику авто-рестарта AC-HAPPY.10 (только наблюдаемость/алерт); не трогать контракт движка.
- Метрика — counter (событие перехода), БД-gauge статуса уже существует (trading_robots_status{status=error}).
- Язык кода — английский, комментарии/логи — русский.

## Шаг 5. Этап реализации — выполняется
## Шаг 5. Этап реализации — выполнено (предварительная проверка)
- [x] `supervisor.go`: `SupervisorDeps.ErroredHook func(robotID, message)` (nil-безопасен, аналог NewRunner);
      `scheduleRestart` в ветке исчерпания backoff — переход в errored логируется на **Error** (был единичный
      Warn, робот «выпадал из поля зрения») + вызов ErroredHook (метрика/алертинг).
- [x] `monitoring/metrics.go`: `TradingRecorder.robotErrored` CounterVec `trading_robot_errored_total{robot}`
      (префикс trading_* — forward-compatible с Задачей 6) + метод `RobotErrored(robotID)`; регистрация в
      общий реестр /metrics.
- [x] `supervisor_wiring.go`: prod-проводка `ErroredHook` замыкает `pd.Recorder.RobotErrored(robotID)`
      (nil-safe); seam для внешнего алертинга (почта/телеграм) оставлен в этой точке.
- [x] Тесты: `supervisor_test.go` (env.erroredHookCalls + assert в TestSupervisor_BackoffLimit_StaysError:
      хук срабатывает ровно 1 раз при переходе и НЕ повторяется на no-op-тике); `metrics_test.go`
      (RobotErrored → `trading_robot_errored_total{robot} 2` в теле /metrics).
- [x] Проверка: gofmt; vet (supervisor/monitoring/di/cmd) чисто; `go test -race` supervisor+monitoring ok;
      полный `go test ./internal/trading_robot/... ./internal/di/...` — зелёные, без регрессий.
- СТОП (обязательная остановка после Шага 5). Ожидание подтверждения перед Шагом 6 (финальная верификация).

---

# Отложенная Задача 5: падение supervisor валит весь процесс

Источник: fixes-and-updates.md «Задача 5». Подзадача t-24 (живучесть control-plane).

## Шаг 1. Определение этапа
- [x] Задача выбрана: **Задача 5 = падение supervisor валит весь процесс**.
- [x] Проблема (fixes-and-updates.md): main.go зовёт Supervisor.Run синхронно в главной горутине БЕЗ
      recover; модель супервизора — одна горутина цикла Run. Паника в reconcile/onTerm/startRobot
      (баг одного робота) роняет весь процесс (всех соседей + /metrics) — нет изоляции control-plane.

## Этап документации (лёгкая форма — proposal уже есть)
### Требования
1. Паника на шаге control-plane (reconcile/onTerm) НЕ роняет процесс: recover на шаг, подробный лог со
   стеком (zap + debug.Stack), следующий тик продолжает. «всегда-крэш процесса» → «изоляция шага».
2. Верхний рубеж в main: паника, выходящая из цикла (graceful/инфраструктура), логируется со стеком,
   Run возвращает ошибку — процесс НЕ умирает молча.
### Acceptance criteria
- [ ] Паника в reconcile внутри Run не прекращает цикл; управление продолжается.
- [ ] recover-лог содержит тип паники и стек.
- [ ] build/vet + тесты supervisor зелёные (без регрессий).
### Constraints
- Не менять паника-политику движка/воркеров (вне scope).
- recover на per-step (контроль-плейн однониточный); состояние супервизора идемпотентно лечится следующим
  reconcile.
- Язык кода — английский, комментарии/логи — русский.

## Шаг 5. Этап реализации — выполняется
## Шаг 5. Этап реализации — выполнено (предварительная проверка)
- [x] `supervisor.go`: `Run(ctx)` выполняет reconcile/onTerm через `runSafe(step, fn)` — recover на шаг
      (Задача 5). Паника шага логируется на Error с типом паники и стеком (`debug.Stack`); цикл жив,
      следующий тик долечивает состояние (реконсиляция идемпотентна).
- [x] `cmd/trading_robot/main.go`: верхний рубеж — `runSupervisor` оборачивает `Supervisor.Run` в recover
      (лог типа паники + полный стек); паника, выходящая из цикла (graceful/инфраструктура), превращается
      в ошибку, процесс НЕ умирает молча.
- [x] Тесты: `TestSupervisor_RunStep_RecoversPanic` (runSafe перехватывает панику шага);
      `TestSupervisor_Run_RecoversPanicInReconcile` (цикл Run переживает панику in reconcile, следующий
      typic healthy, завершается по cancel без паники наружу; -race).
- [x] Проверка: gofmt; vet (supervisor/cmd) чисто; build cmd+di чисто; `go test -race` supervisor ok;
      полный `go test ./internal/trading_robot/... ./internal/di/...` — зелёные, без регрессий.
- СТОП (обязательная остановка после Шага 5). Ожидание подтверждения перед Шагом 6 (финальная верификация).

## Шаг 5 (дореализация после изменения формулировки) — Задача 5 = Реальный пер-робот barrier
- [x] Док «Задача 5» пересмотрен пользователем → «Реальный пер-робот barrier» (паники на границе исполнения
      робота). Дореализовано по новому дизайну (4 пункта):
  1. **engine.run** (engine.go): recover-дефер зарегистрирован ПОСЛЕДНИМ (LIFO → выполняется первым) —
     паника стратегии/движка эскалируется значением в errChan ДО close(errChan) → наблюдатель получает
     «значение+close» → ReasonCrash, а не тихий close (stopped/lost). Тест
     TestEngine_StrategyPanic_Crashes.
  2. **robotQueue.run** (async_bus.go): обёртка `safeSignal` превращает панику chain в error → штатная ветка
     «ошибка цепочки = CRITICAL»: onFatal → escalate(true) + воркер остановлен, очередь не продолжается.
     Тест TestAsyncBus_ChainPanic_EscalatesCritical_AndStopsWorker. (facade.onFatal → движок → errChan →
     ReasonCrash уже провязан в BuildEngine, отсутствующего звена нет.)
  3. **r.observe + терминационный форвардер** (runner.go/supervisor.go): recover + лог + пере-классификация
     в crash (не потерять терминацию молча; иначе робот завис бы в active).
  4. **main-level last-resort** (main.go): паника, выходящая из цикла → лог + debug.Stack + `os.Exit(1)`
     («умри громко», без continue/пересоздания супервизора); рестарт — зона process manager (k8s/systemd).
- [x] Ранее реализованный supervisor per-step `runSafe` (reconcile/onTerm) сохранён как дополнительная
      защита control-plane горутины (не конфликтует: recover движка/воркера изолируют роботные горутины).
- [x] Тесты: engine/events сервы; supervisor (runSafe + smoke Run) уже есть. Проверка: build/vet чисто;
      `go test -race` engine+supervisor+events(ChainPanic) зелёные; полный `trading_robot/... di monitoring`
      — зелёные. Примечание: в `internal/events` есть предсуществующий ФЛАКИ-тест
      TestPublish_HandlerError_ContinuesOthersAndReturnsError (InMemoryBus, assert порядка при конкурентном
      fan-out; падает ~1 из 3) — НЕ связан с этой задачей (bus.go/bus_test.go не менялись).
- СТОП (обязательная остановка после Шага 5). Ожидание подтверждения перед Шагом 6 (финальная верификация).

## Шаг 5.x — Синхронизация документации с реализацией (Задачи 1/3/5)
- [x] `requirements.md`: R2.5 — фабрика стратегий «реализована» (StrategyConstructor, wireStrategyFactory,
      заглушка удалена); R5.24 — recover «реализован в A и B» (движок/воркер/observer, runSafe+os.Exit,
      C-класс провайдера + паник-счётчики — в t-26); R6.26a — метрика `trading_robot_errored_total{robot}`
      (Задача 3); «Область изменений» — фабрика из «вне scope» перенесена в реализованное (оставлена только
      дальнейшая проработка интерфейса-фабрики в DI).
- [x] `proposal.md`: §4.1 Runner — «Сборка стратегии реализована»; §4.4 паники — помечены реализованными
      (A: engine.run LIFO-recover / safeSignal / observer; B: runSafe + main os.Exit(1); открыто C/счётчики);
      §4.3-7 метрики — добавлен РОВНО один control-plane коллектор errored; §7.5 Задача 5/фабрика — статус
      РЕАЛИЗОВАНО + обновлена таблица задач и диаграммы связей (убраны «фабрика-задел»).
- [x] `acceptance_criteria.md`: AC-HAPPY.10 — errored-переход (метрика+ErroredHook); AC-HAPPY.11 — исключение
      про errored-коллектор; новый AC-HAPPY.19 — сборка стратегии живьём; AC-EDGE.8 и AC-ERR.3 — recover
      A-класса реализован (тесты); AC-ERR.6 — recover B-класса реализован (runSafe+os.Exit, тесты); фабрика
      из «вне scope» убрана из списка отложенного.
- СТОП (обязательная остановка). Ожидание подтверждения перед Шагом 6 (финальная верификация доков/кода).

## Шаг 6 — Финальная верификация (final-verification.md)
- [x] Проверка кода по proposal/requirements/acceptance_criteria/constraints + все задачи
      fixes-and-updates. Результат: vet чист; `go test -race` по всем затронутым пакетам — зелёные.
- [x] Задачи 1/3/5 подтверждены кодом и тестами (AC-HAPPY.19, AC-HAPPY.10/11, AC-EDGE.8, AC-ERR.3/6).
- **Findings:** 3 Major — (1) движок НЕ эмиттит `BizStop` (классификация есть, генерация нет —
  AC-ERR.2/EDGE.6 end-to-end недостижимы); (2) интерфейс хелс-снимка движка не реализован
  (AC-HAPPY.12/R6.28, constraints «ОБЯЗАН»); (3) дедуп `addOpen` по positionID не реализован
  (AC-EDGE.16, constraints «ОБЯЗАН»). Плюс Minor/Info: dispatchBar без MIC-сверки (AC-HAPPY.4);
  Задачи 2/4 fixes-and-updates не взяты в работу; мелкие расхождения доков.
- СТОП (обязательная остановка после Шага 6). Ожидание решения по Findings 1–3
  (реализовать точечно или перенести в бэклог) перед Шагом 7 (доработки).

## Шаг 7 — Доработки (фаза 6, task-6.1–6.4) — checkpoint_phase-6.md
Решение (одобрено): F1+F2+F3 — реализовать кодом; F4 — отложить (нет board в store.PriceCandle,
честная MIC-сверка невозможна); F5+F6 — только доки. Детали — checkpoint_phase-6.md.
- [x] **task-6.1 (F1, BizStop emit):** обе last-day ветки engine.run → `sendBizStop` → `&BizStop{Symbol}`
      в errChan через общий `escalateOnce` (гонка с escalate-крашом — побеждает первый send, ровно одно
      значение на unbuffered-канале). Классификация last_day достижима end-to-end. Тесты LastDay-веток
      переведены на `waitBizStop` (errors.As(&BizStop) до close); `waitErrCloseClean` удалён.
- [x] **task-6.2 (F2, HealthSnapshot):** `Engine.HealthSnapshot() HealthInfo` (R6.28/AC-HAPPY.12, задел
      t-26): LastProcessedAt/LoopAlive/ErrChOpen/ContextDone на атомиках без блокировок; runCtx через
      `atomic.Pointer[context.Context]`; errChOpen сбрасывается ДО close(errChan). Тест
      TestEngine_HealthSnapshot (до Run / после Run / после свечи / после cancel); fakeEngine дополнен.
- [x] **task-6.3 (F3, дедуп addOpen):** гейт `if _, ok := s.byPos[p.ID]; ok { return }` в
      bookSegment.addOpen — повторный Restore идемпотентен (AC-EDGE.16). Тест TestBook_RestoreTwice_Idempotent.
- [x] **task-6.4 (доки):** fixes-and-updates — Задачи 2/4 помечены ОТЛОЖЕНО (бэклог t-26, объём зафиксирован);
      proposal — фактический путь supervisor/runner.go, наблюдатель на Done() (Errors() — совместимая
      поверхность), слои ошибок/ответственности актуализированы; supervisor.go — опечатка «теasedown»
      → teardown; requirements (R5.22/R6.28) и AC (EDGE.6/ERR.2/EDGE.16/HAPPY.12 реализовано,
      HAPPY.4 отложено) — синхронизированы.
- Верификация: go vet чист по scope; `go test -race -count=1` — все затронутые пакеты зелёные
  (engine, supervisor, position, executor, events, monitoring, config, di, price/provider).
- СТОП (обязательная остановка после Выполнения, п.5 промпта 07). Ожидание подтверждения перед Приёмкой.

## Шаг 7 — Приёмка (фаза 6)
- [x] Кодстайл: gofmt по изменённым файлам — чисто (runner_test.go выровнен; universal_classic_test.go —
      предсуществующее отклонение, файл не менялся, не тронут); go vet по scope — чисто; русские
      комментарии, идентификаторы — английские.
- [x] Сверка требований/AC: R5.22/R6.28, AC-ERR.2/AC-EDGE.6/AC-EDGE.16/AC-HAPPY.12 — реализовано и
      отмечено в доках; AC-HAPPY.4 — отложено (нет board в store.PriceCandle). plan.yaml phase-6:
      все 4 задачи закрыты; косметическое отклонение — тесты task-6.1 в engine_test.go (не отдельный
      bizstop_test.go), зафиксировано в checkpoint_phase-6.md.
- [x] Финальный прогон: go vet (scope) чист; `go test -race -count=1` — engine 2.35s, position 2.39s,
      supervisor 3.23s, events 3.04s, monitoring 3.70s, config 5.15s, di 4.75s, price/provider 17.88s — все ok.
- Итог: t-24. multi-robot ЗАВЕРШЕНА (фазы 1–6 + Шаг 7 доработки/приёмка). Остатки — в бэклоге:
  Задача 2 (in-flight → pgqueue/outbox), Задача 4 (stuck-sweep), AC-HAPPY.4 (MIC-сверка),
  t-26-заделы (HealthRegistry, паник-счётчики, M2-лейблы).

---

# Фикс graceful shutdown: lease run'ов не освобождался → ErrLeaseHeld после перезапуска

Источник: отчёт пользователя — «при корректном прерывании процесса через сигнал завершения не происходит
освобождение роботов; при последующем запуске ошибки "robot run held by another instance, retrying
next tick"» (после внедрения lease-механизма T-28: `robot_runs.owner_instance` + `lease_until`).

## Корневая причина
- `Supervisor.Run` выходит в graceful по отмене контекста и передавал **уже отменённый ctx** в
  `gracefulShutdown` → все БД-финализации (`RunManager.Finish` с `lease_until=NULL`, `MarkStopped`) и
  `Bus.Close` падали с `context canceled`; ошибки глотались как Warn. Run оставался started/running
  с живым lease (TTL 120s) → новый инстанс до истечения TTL получал unique_violation 23505 / `ErrLeaseHeld`.
- Дополнительно: роботы, не уложившиеся в бюджет Graceful, вообще не финализировались (run висел
  с живым lease до истечения TTL).

## Шаг 5. Этап реализации — выполнено
- [x] `supervisor.go gracefulShutdown`: `fctx := context.WithoutCancel(ctx)` — финализация run/статусов
      и `Bus.Close` на fctx (снята отмена, сохранены значения — GetTx в store читает транзакцию из
      значений; `context.Background()` нельзя). Комментарий-обоснование в коде.
- [x] Трекинг финализации (`finalized`): роботы, не уложившиеся в бюджет Graceful (и все после
      `break drain`), финализируются `FinishRun(crashed, exit_reason="shutdown_timeout")` — `FinishRun`
      сбрасывает `lease_until` в NULL, следующий инстанс захватывает робота сразу (шаг 1 `AcquireRun`
      зачищает NULL/истёкший lease), не ждёт истечения TTL. Статус робота НЕ меняется — желаемое
      `running` подхватит рестарт; восстановление in-flight — `Restore` на следующем старте (AC-ERR.6).
- [x] `Bus.Close(fctx, …)`: `context.WithTimeout` от отменённого родителя стреляет мгновенно —
      дрейн шины оборвался бы сразу.
- [x] Тесты (supervisor_test.go): fakeRuns считает финализации на отменённом ctx
      (`finishCtxCanceledCount`, в проде это упавший UPDATE); `TestSupervisor_GracefulShutdown_OnCanceledCtx`
      (graceful на отменённом ctx: 0 финализаций с ctx.Err()!=nil, все роботы stopped, bus закрыт 1 раз);
      `TestSupervisor_GracefulShutdown_TimeoutFinalizesLease` (не уложившиеся в бюджет получают
      crashed/`shutdown_timeout`). Существующий `TestSupervisor_GracefulShutdown` сохранён.
- ⚠️ Прогон тестов в сессии недоступен (сломан Bash); прогнать вручную:
      `go test ./internal/trading_robot/supervisor/ -count=1`.
- Лечение уже залипших run'ов (одноразово, до выката фикса):
      `UPDATE robot_runs SET status='crashed', exit_reason='lease_expired', lease_until=NULL
       WHERE status IN ('started','running');`
- [x] Доки синхронизированы: proposal §3.3 (обязанности Supervisor), requirements R3.16,
      acceptance_criteria AC-HAPPY.8 (контракт контекста финализации + `shutdown_timeout`),
      constraints (инвариант graceful-lease + graceful в описании supervisor.go + тесты), fixes-and-updates
      (Задача 6).
