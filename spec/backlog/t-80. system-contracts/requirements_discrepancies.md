# T-80 — расхождения требований и исходного кода

Назначение: отдельный реестр отличий spec выполненных задач от исследованного кода и пробелов spec.
Итоговые REQ/AC/CON формируются по коду согласно решению пользователя и [migration_flow.md](migration_flow.md).
Отбор существенных обязательств предшествует записи нормы. Фактическое ограничение/возможный дефект
сохраняется явно, но запись в реестре не требует создавать REQ или AC, обязывающий сохранить дефект.
Здесь сохраняются прежние ожидания, фактическое поведение и основания расхождений. Этот файл не
содержит альтернативную действующую спецификацию и не заменяет status/evidence выполнения T-80.
Ранняя поставка процесса P не публикует доменные требования и не закрывает GAP; связь с интеграцией
ниже относится к итоговой передаче доменных контрактов, а не к обновлению flow/skills/memory.

## Текущее состояние

Все 18 доменов исследованы на B; актуальность на T подтверждается EV-RECONCILE-001.
Все GAP сохраняют RECORDED: миграция описания не устраняет расхождения.
Полный состав и распределение — в итоговом evidence; записи ниже являются источником ID.

## Виды записей

| Вид | Что фиксируется |
|---|---|
| CODE_DIFF | Spec и достижимый код задают разное поведение, результат AC или архитектурную границу |
| SPEC_ONLY | Spec выполненной задачи обещает поведение, реализация которого не найдена после исследования значимых путей; фиксируется область доказанного отсутствия |
| CODE_ONLY | В коде есть существенное поведение/граница, а соответствующая spec отсутствует или неполна |

Неопределённое поведение сначала записывается как ограничение анализа в status; оно не объявляется
CODE_DIFF/SPEC_ONLY без достаточного основания. Разные режимы не смешиваются в одно противоречие.
Документы невыполненных задач учитываются как будущие дельты в карте, а не автоматически как дефекты.
CODE_ONLY означает существенный пробел описания, а не автоматически дефект кода. Приватные helpers
и заменяемые детали без самостоятельного обязательства получают результат разбора в migration-map,
без отдельных GAP. Существенное расхождение нельзя исключить только потому, что оно не стало REQ.

## Обязательное содержание записи

Стабильный ID: `GAP-<DOMAIN>-NNN`; назначается один раз. Для одной причины допустимы несколько
связанных исходных пунктов/путей; разные причины не объединяются ради уменьшения количества записей.

- Domain/stage/unit ID и вид CODE_DIFF/SPEC_ONLY/CODE_ONLY.
- Источник spec: полный путь, REQ/AC/CON или точный раздел, версия и основание завершённости задачи.
  Для CODE_ONLY — явно «соответствующая spec не найдена» и область выполненного поиска.
- Прежнее ожидание: точная формулировка/оракул/ограничение, достаточные для понимания отличия.
  Для CODE_ONLY — какое поведение раньше не было описано; фиктивный REQ не создаётся.
- Фактическое поведение: вход, режим/условия, результат, эффекты и существенные границы.
- Основание в коде: source_snapshot, пути и символы, цепочка вызовов/DI, значимые зависимости.
  Для SPEC_ONLY — проверенные альтернативные пути и предел вывода об отсутствии реализации.
- Подтверждение: ссылка на evidence в status, статический анализ и/или действительно выполненная
  проверка, её результат и ограничения. Старый тест не превращается в новый PASS.
- Итог: отобранные доменные REQ/AC/CON и их ревизии; при отсутствии гарантии/возможном дефекте —
  точный раздел и якорь фактического ограничения в том же контракте. Нормативный ID ради заполнения
  записи не создаётся. Основание содержания — приоритет кода; основание отбора — потребитель,
  существенность и область. Историческая причина из spec сохраняется как историческая, если её
  применимость к нынешнему коду не подтверждена.
- Возможное последствие/риск и дальнейшее действие, если требуется; возможный дефект не считается
  исправленным от записи в реестр. Миграция не включает его молчаливое исправление.
- Состояние: `RECORDED` либо `RESOLVED_BY_CHANGE` с полным SHA изменения, проверенным срезом
  и новым evidence; задача указывается при наличии, её отсутствие не требует фиктивного task ID.
  Сохраняется связь с общей интеграцией T-80. Прежнее имя RESOLVED_BY_TASK в истории r3/r4 означает
  частный случай разрешения изменением связанной задачи; реальных записей такого статуса ещё нет.
  Запись RECORDED не блокирует миграцию, если фактический вывод определён и корректно документирован.

## Обновление и восстановление

1. До назначения нового GAP-ID проверить существующие записи того же домена, исходного пункта и пути
   кода. Повтор после прерывания использует прежний ID, а не создаёт дубль.
2. Для каждого вывода сохранить полный source_snapshot (B либо T, полный SHA и пути); карта и
   кандидат ссылаются на GAP-ID. До общей интеграции в master обязательные записи должны быть готовы.
3. При сверке B..T и следующих диапазонов прежнее ожидание, фактический вывод и версия кода
   сохраняются как история уже до интеграции. Новый анализ добавляет основание на T, не стирая B.
   Если код устранил расхождение, записать изменение/задачу и новое evidence; сверка контракта сама
   по себе не считается исправлением. После интеграции тот же принцип сохраняется.
4. Само согласование контракта по коду оставляет RECORDED: оно фиксирует различие, но не реализует
   прежнее ожидание. RESOLVED_BY_CHANGE требует доказанного устранения различия: исправления кода
   либо явно зафиксированного снятия/замены прежнего ожидания в источнике. Наличие любого нового
   коммита и статус COMPLETE задачи сами по себе недостаточны. Основание, SHA и evidence обязательны.
5. Если откат или переписывание истории возвращает то же различие, вернуть RECORDED для того же
   GAP-ID с новой записью среза; старое подтверждение устранения не стирать. Новая причина — новый ID.
6. Старые spec artifacts и тесты сохраняются; текущие требования находятся в опубликованном контракте.

## Записи

### GAP-IDENTITY-001 — граница проверки account у прямого OrderPlacer

Состояние: RECORDED. Вид: CODE_DIFF; ST-IDENTITY / MIG-002.
Source_snapshot: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8` (B).
Прежнее ожидание: `docs/robot/broker-id-contract.md`, «Account и identity робота»:
«Все runtime/store boundaries получают account явно и проверяют owner до RPC, mutation или создания
in-memory state». Docs на B относится к T-63; отдельный spec/status T-63 отсутствует, завершённость
всей T-63 не утверждается (`docs/robot/store.md` сохраняет verdict «ТРЕБУЕТ ДОРАБОТКИ»).

Факт: `internal/trading_robot/order_management/order_placer.go:GetOrders` передаёт произвольный
argument account в RPC через RetryUnauthenticated без сравнения с bound account. `PlaceOrder`
отправляет bound account без ValidateAccount, достижим из
`internal/trading_system/strategies/filtered_trend_v1/strategy.go:placeOrder`.
Проверенные альтернативы: production `internal/di/robot_process.go:brokerOrderReader.GetOrders`
проверяет request до RPC и payload после; Executor.Place/PlaceRetry и PlaceOrderWithComment имеют guard.
Следовательно, отказ foreign account основного recovery пути подтверждён, универсальная гарантия
самого OrderPlacer — нет. Заявления о реальном чужом RPC или эксплуатации не делаются.

Результат: кандидат `spec/contracts/identity/r01.md`, REQ/AC-006, REQ/AC-010 и L-001.
Риск: прямой потребитель может обойти assembly guard. Дальнейшее изменение API/кода вне T-80.
Evidence: [EV-IDENTITY-001](status.md#ev-identity-001--val-domain-identity), static B, runtime NOT_RUN.
Запись контракта не устраняет расхождение; связанной исправляющей задачи пока нет.

### GAP-IDENTITY-002 — точные пределы валидаторов отсутствуют в доступной spec

Состояние: RECORDED. Вид: CODE_ONLY; ST-IDENTITY / MIG-002.
Source_snapshot: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8` (B).
Соответствующая spec точных границ не найдена. Проверены дерево spec на B, docs/robot и domain skills;
поиск `ValidateName|MaxNameLength|255|Unicode` не дал относящейся нормы. T-63 artifacts, на которые
ссылаются docs, отсутствуют. Broker-id-contract описывает непрозрачность account и локальность name,
но не исчерпывающие проверки Unicode и длины. Это пробел доступного описания, не дефект валидатора.

Факт: `internal/types/account_identity.go:ValidateAccountID/ValidateName` требует непустой account
без любого unicode.IsSpace; name — непустой, максимум 255 runes, без whitespace на краях.
`internal/trading_robot/robot_config.go:Validate` использует оба валидатора; прямой
`internal/store/robot_store.go:Create/CreateOrGetByName` не проверяет name.
SQL CHECK account в `migrations/20261001000001_t63_account_identity.sql` проверяет только `<> ''`.
Проверены config loader, account_scope, RobotStore и DB constraints; границы не обобщены до всех writers.

Результат: кандидат identity/r01, REQ/AC-001 и L-002. Существенность: допустимые идентификаторы и
совместимость вводимых конфигураций. Evidence: EV-IDENTITY-001, чтение валидаторов и oracle
TestT63IdentityPrimitives (тест не запускался). Историческая мотивация числа 255 не установлена.
Отдельной исправляющей задачи нет; описание в T-80 не восстанавливает отсутствующий исходный spec.

### GAP-IDENTITY-003 — комментарий обещает создание сегмента после evidence

Состояние: RECORDED. Вид: CODE_DIFF; ST-IDENTITY / MIG-002.
Source_snapshot: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8` (B).
Прежнее ожидание: API-комментарий `internal/trading_robot/position/order_apply.go:ApplyOrderState`:
«Сегмент создаётся только после принятого evidence»; docs/robot/position-book.md §1 и
broker-id-contract требуют проверки owner до in-memory state. Отдельная завершённость T-63 не доказана.

Факт: applyOrderState сначала resolveAttribution, затем Segment, затем position lock, повторный
resolveAttribution, CheckLegacyPosition и RecordEvidence. При успехе первого чтения и отказе
повторного/evidence создание нового сегмента уже возможно. Начальный foreign account/owner conflict
и live без OrderId действительно отказывают до Segment; эти гарантии не снимаются.
Проверены порядок вызовов в applyOrderState, resolver и Segment; DB transition идёт после evidence.
Это узкое расхождение API-комментария, а не доказательство записи торгового состояния при ошибке.

Результат: identity/r01 REQ/AC-007 и L-004; риск неверного ожидания полного отсутствия effects.
Evidence: EV-IDENTITY-001, static ordering на B; гонка не воспроизводилась и runtime PASS не заявлен.
Исправление/уточнение исходного API-комментария вне документарной миграции, отдельной задачи нет.

### GAP-REPORTS-001 — atomic execution вместо обещанного atomic batch

Состояние: RECORDED. Вид: CODE_DIFF; ST-REPORTS / MIG-003.
Source_snapshot: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8` (B).
Источник: `docs/trading_system/report-metrics-rollout.md`, «Normalization: restart и повтор»:
«Normalizer обрабатывает ограниченный размер batch внутри транзакции» и «Ошибка расчёта/записи
откатывает batch целиком». T-67 status COMPLETE и final-verification «ГОТОВО К ПРИЁМКЕ» на B.
При этом её `spec/t-67. report-metrics-correctness/constraints.md:CON-PERF-001` явно требует отдельный
атомарный результат каждого execution; расхождение локализовано в runbook, не во всей постановке.

Факт: `internal/trading_system/report/normalizer.go:NormalizeBatchWithContext` выбирает IDs и вызывает
`internal/store/metrics_normalization_store.go:NormalizeLegacyExecution` отдельно для каждого.
BeginTx/row locks/Commit принадлежат одному execution. После успеха обновляются Processed/Cursor;
ошибка следующего возвращает partial progress и не откатывает предыдущий commit. Проверены также
NormalizeBatch wrapper и REQ-REC-002/AC-REC-002 T-67: они допускают сохранение committed порций.
Встроенного max ceiling нет, только limit>0 и SQL LIMIT; операторское ограничение не доказано кодом.

Результат: `spec/contracts/report-metrics/r01.md`, REPORTS-REQ/AC-010, CON-002, L-002.
Риск: оператор может неверно оценить выполненную часть batch; cursor/manifest должны сохраняться.
Evidence: EV-REPORTS-001 в status, статическая сверка B; DB normalization не запускалась.
Документарная миграция не исправляет runbook/код и не переводит GAP в RESOLVED; отдельной задачи нет.

### GAP-REPORTS-002 — binning и граница валидации dividend dispersion

Состояние: RECORDED. Вид: CODE_ONLY; ST-REPORTS / MIG-003.
Source_snapshot: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8` (B).
Соответствующая полная spec binning не найдена. Проверены spec/docs/domain skills на B поиском
`DivDispersion|дисперси|dispersion`: T-67 REQ-FUNC-014/CON-COMP-003 задают готовые строки процентов;
`spec/archive/t-15. scenarios/proposal.md`, «Пакетный отчет дисперсии дивов», только называет отчёт;
`.claude/skills/domain/reports.md` перечисляет файл без формул. Завершённость этого фрагмента T-15
не выводится из расположения в archive.

Факт: `internal/trading_system/report/div_dispersion_report.go:GenerateDividendProfitDispersionReport`
считает известные dividend.Profit по math.Round bins, присоединяет Profit/MFE deals по dividend.ID,
выдаёт готовые percent strings и sorted bins. Прямой API проверяет nil config, но не positive/finite
StartCapital/facts. Достижим из GenerateV2 и Publisher; validation основного MetricsContext не валидирует
отдельный additional dividend config. Поэтому универсальное обещание finite всех report inputs не сделано.

Результат: report-metrics/r01, REPORTS-REQ/AC-013, L-006. Потребитель — dividend CSV/JSONB report;
риск — неясные units/bins и невалидные числовые строки при нарушенных предусловиях.
Evidence: EV-REPORTS-001, статический разбор цикла, callers и raw formatter; runtime NOT_RUN.
Причина конкретного округления исторически не установлена, отдельной исправляющей задачи нет.

### GAP-REPORTS-003 — CSV адрес и naming старого описания

Состояние: RECORDED. Вид: CODE_DIFF; ST-REPORTS / MIG-003.
Source_snapshot: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8` (B).
Прежнее ожидание: `spec/archive/t-13. trading-system-reports/requirements.md`, общие 3–4 и выходные
данные, AC-HAPPY.1…4: `reports/{ts_name}/` рядом с бинарником, `{name}_2025-01-02T15-04-05Z.csv`.
Stage_changelog T-13 подтверждает пять фаз реализации и исторические тесты; отдельного final verdict нет.
Более поздний `.claude/skills/domain/reports.md`, «Формат имён файлов», различает V1/V2, но V2 также
указывает Z (`{YYYY-MM-DD HH-MM-SZ}_{type}.csv`), а таблица продолжает называть Generate и GenerateV2.

Факт: единственный текущий CSV generator `internal/trading_system/report/generator.go:GenerateV2`
использует `filepath.Join("reports",tsName)` относительно cwd, layout `2006-01-02 15-04-05`, затем
`_general.csv`/другой type. `Z` и `T` не добавляются. Direct execution вызывает этот путь.
Проверены generator declarations/callers, docs/spec/skill naming: действующий V1 path не найден.
Смысл числовых формул T-13 заменён T-67 явно; это отдельное оставшееся расхождение файлового интерфейса.

Результат: report-metrics/r01 REPORTS-REQ/AC-012, L-005; ограничение частичных file effects — L-001.
Риск: внешнее чтение файлов по старому шаблону/директории их не найдёт; факт такого consumer не заявлен.
Evidence: EV-REPORTS-001, static на B. Файлы runtime не создавались, код/docs источников не исправлены.
Связанной исправляющей задачи нет; снятие старого нормативного владельца до интеграции не выполнено.

## ST-REFERENCE / MIG-004

### GAP-REFERENCE-001 — тип карты дат расходится с T-4 AC

Состояние: RECORDED. Вид: CODE_DIFF; ST-REFERENCE / MIG-004. Source_snapshot B:
`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Источник: `spec/archive/t-4. calculate-trading-dates/acceptance_criteria.md`, AC-HAPPY.2 утверждает
`DatesMap (map[time.Time]struct{})`; архивная spec не имеет локального task/status/final-verification,
но phase-6 checkpoint отмечает подключение компонента. Фактический тип `store.TradingDates.DatesMap`
— `map[string]struct{}`, ключ `date.Format("2006-01-02")` в `internal/store/trading_date_store.go`.
Потребители на B используют строковые ключи в `trading_dates.Calculator.filterNewDates`.
Итог: REFERENCE-REQ/AC-003 фиксирует фактический тип и формат ключа. Риск — прежний AC не соответствует
API, а смена типа сломала бы callers; миграция не меняет код. Подтверждение: EV-REFERENCE-001,
статическое чтение типа и callers; тесты не запускались.

### GAP-REFERENCE-002 — существующие даты не получают string_date

Состояние: RECORDED. Вид: CODE_DIFF; ST-REFERENCE / MIG-004. Source_snapshot B:
`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Источник: `spec/archive/t-4. calculate-trading-dates/requirements.md`, финальное требование 1 и
`acceptance_criteria.md`, AC-HAPPY.4 требуют сохранение date и string_date; завершённость исходной
задачи по отдельному final evidence не установлена, checkpoint phase-1 указывает на миграцию.
Миграция `migrations/20260418100000_trading_dates_string_date.sql` добавляет `NOT NULL DEFAULT ''`
без backfill. `TradingDateStore.AddTradingDates` задаёт `YYYY-MM-DD` для новых записей, но
`GetTradingDates` выбирает и сканирует string_date, затем строит результат только из date.
Итог: REFERENCE-REQ-003/фактические ограничения; старые строки могут остаться с пустым отображаемым
полем, при этом текущий reader это поле не использует. Риск зависит от других SQL consumers;
миграция T-80 не исправляет данные. Подтверждение: EV-REFERENCE-001, статическое чтение миграции/store;
БД не подключалась. Требуется отдельное решение/изменение, только если downstream потребитель
должен читать старые string_date значения.

### GAP-REFERENCE-003 — UTC-день потребителя отличается от документированного MSK-дня

Состояние: RECORDED. Вид: CODE_DIFF; ST-REFERENCE / MIG-004. Source_snapshot B:
`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Источник: `docs/robot/engine.md`, §2b («все времена — MSK») и `docs/robot/position-book.md`, §5a
описывают предохранитель по дню LastDayOfAppeal; исходные artifacts t-46 недоступны в дереве.
Фактические consumers `internal/di/last_day_gate.go:IsLastDayOfAppeal`,
`internal/trading_robot/engine/engine.go:isLastDayOfAppeal` и
`internal/trading_robot/strategies/futures/universal_classic/universal_classic.go:isLastDayOfAppeal`
сравнивают `UTC().Truncate(24h)`. Для timestamp экспирации в конце MSK-дня UTC-дата может быть
предыдущей. Результат зависит от времени свечи и хранения timestamp; runtime сценарий не воспроизводился.
Итог: REFERENCE-REQ/AC-002 ограничивает справочник выдачей nullable timestamp; семантический gate
принадлежит downstream доменам. Риск — защита от открытия/завершение может применяться не к
документированному MSK-календарному дню. Подтверждение: EV-REFERENCE-001, статическое сравнение
docs и всех найденных consumers; без runtime/БД. Исправление не входит в MIG-004.

## ST-MARKET-DATA / MIG-005

### GAP-MARKET-DATA-001 — повтор timestamp не продвигает итератор gluer

Состояние: RECORDED. Вид: CODE_ONLY; ST-MARKET-DATA / MIG-005. Source_snapshot B:
`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Факт: `internal/price/gluer/gluer.go:kWayMerge` при `itemTs == lastDatetime` делает `continue`
до продвижения соответствующей группы. Следующая цена этого iterator остаётся необработанной.
`MARKET-REQ-004/AC-004` описывает только сортировку обработанных элементов и выбор дубля; полнота
склейки не обещана. Evidence: EV-MARKET-DATA-001, статическое чтение; runtime не запускался.

### GAP-MARKET-DATA-002 — cache возвращает весь ряд при пустом пересечении диапазона

Состояние: RECORDED. Вид: CODE_ONLY; ST-MARKET-DATA / MIG-005. Source_snapshot B:
`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Факт: `GluedPriceCachePool.Get` возвращает `c.prices`, если `readPartPrices` вернул nil. Пустой
результат фильтра при запросе за пределами кэша тем самым возвращает полный ряд. Риск — offline
consumer может получить цены вне запрошенного диапазона. Evidence: EV-MARKET-DATA-001, static;
runtime не запускался.

### GAP-MARKET-DATA-003 — ошибка saver завершает общий writer

Состояние: RECORDED. Вид: CODE_ONLY; ST-MARKET-DATA / MIG-005. Source_snapshot B:
`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Факт: `startSavingPrices` при ошибке batch save отправляет progress/error и выходит из общего saver
goroutine. Producers общего канала после выхода могут заблокироваться; `Load` не получает
синхронного результата завершения saver. Исход зависит от конкурентного расписания.
Evidence: EV-MARKET-DATA-001, статическое чтение каналов/saver; runtime не запускался.

### GAP-MARKET-DATA-004 — MOEX retry не проверяет cancellation context

Состояние: RECORDED. Вид: CODE_ONLY; ST-MARKET-DATA / MIG-005. Source_snapshot B:
`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Факт: `requestPricesWithRetry` принимает `context.Context`, но цикл до `maxRetries` его не проверяет;
`requestPrices` вызывает exporter без context. Отмена не гарантирует прерывание сетевого retry пути.
Риск — задержка завершения загрузки. Evidence: EV-MARKET-DATA-001, статическое чтение; сеть/runtime
не запускались.

### GAP-TRANSPORT-001 — terminal vendor outcome не закрывает локальный вход

CODE_DIFF; RECORDED. Срез B: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`, vendor v0.8.1.
Прежний oracle: `spec/archive/t-25. multi-symbol-price-provider/acceptance_criteria.md` AC-HAPPY.6/7
требует reconnect при разрыве и onLost после исчерпания; `spec/archive/t-32. position-manager-refactoring/requirements.md`
п.23 — process-wide onLost; `spec/archive/t-35. account-streaming/requirements.md` п.4–5 — provider как
страховка поверх vendor retry. T-25/T-32/T-35 имеют историческое подтверждение provider paths;
оно не проверяет текущую vendor terminal цепочку.
Факт: vendor run при EOF/Canceled/NotFound возвращается и закрывает done, но не raw data channels;
Order/Trade callbacks не получают terminal. Real adapters поэтому не закрывают локальные каналы,
runReader не входит в reconnect. Проверены shouldTerminate, run/Close всех четырёх streams,
price/account channel adapters и order/trade callback bridges; таймер terminal detection не найден.
Риск: внешний источник уже завершён, IsRunning остаётся true, onLost не вызывается. Наблюдаемую
частоту Finam не утверждаем. Итог: TRANSPORT-REQ/AC-005 ограничены фактом закрытия локального канала,
[контракт L-001](../../contracts/broker-transport/r01.md#l-001--скрытое-завершение-vendor-stream).
Evidence: [semantic-review](evidence/transport-20261009/semantic-review.md), источники там же; static,
runtime NOT_RUN. Будущая T-41 решает managed terminal outcome; её постановка не закрывает этот GAP.

### GAP-TRANSPORT-002 — backpressure маскирует потерю данных

CODE_DIFF; RECORDED. Срез B, полный SHA указан в GAP-TRANSPORT-001 и sources-B.
Oracle: `spec/archive/t-24. multi-robot/acceptance_criteria.md` AC-EDGE.17:
«переполнение буфера не должно тихо маскировать потерю цен / блокировать dispatchBar/runReader»;
требуется drop либо backpressure с onLost. Этот oracle сохраняется, несмотря на незавершённые findings
исторического T-24 final-verification. T-29 proposal с replace/evict не считается реализованным решением.
Факт: `realtime_provider.go:dispatchBar` последовательно блокируется на очереди 100. Если SendPrice
не завершается, reader не читает закрытие upstream и не вызывает reconnect/onLost. Отмена subscriber
context освобождает send, но не является автоматической политикой перегрузки. Order/Trade dispatch
и Account dispatch также блокирующие; для них не выдумывается тот же price oracle.
Проверены processQueue, dispatch, runReader, runner teardown; отдельной overflow escalation нет.
Риск: задержка остальных подписчиков symbol и обнаружения разрыва. Итог: REQ/AC-004/006,
[контракт L-002](../../contracts/broker-transport/r01.md#l-002--блокирующая-доставка).
Evidence: semantic-review, static; runtime NOT_RUN. Текст контракта не требует сохранять блокировку.

### GAP-TRANSPORT-003 — vendor teardown может не завершиться или паниковать

CODE_DIFF; RECORDED. B / vendor v0.8.1, точные hashes в sources-B.
Oracle: `spec/archive/t-25. multi-symbol-price-provider/acceptance_criteria.md` AC-HAPPY.5,
AC-EDGE.11/12, AC-ERR.3/4/6 — безопасная остановка и завершение без утечек/двойного close;
`constraints.md` «Компоненты» — cancellation и ожидание reader. Область local subscriber queue
отделена от vendor raw channel: первая не закрывается и не является источником vendor panic.
Факт: SubscribeBars/Orders/Trades/Account error → subscribeAndListen → Close → ожидание done;
done закрывается только при выходе того же run. Bar Close закрывает канал до завершения handleMessage
с безусловным send. Account handleMessage может стоять на полной очереди после отмены adapter,
а Close ждёт его. Дополнительно Stop Price/Order/Trade не ждёт subscriber wg (Unsubscribe и exhausted
path ждут); Account Stop ждёт queueWG. Поэтому полный oracle безопасного finite teardown не доказан.
Риск: зависание shutdown/утечки либо panic. Проверены Close/run/send и local stop paths, альтернатива
«отмена context сама всё завершит» отвергнута для безусловного send/self-wait.
Итог: CON-001 с [L-003](../../contracts/broker-transport/r01.md#l-003--остановка-vendor-и-полнота-ожидания).
Evidence: semantic-review; static trace, runtime/race NOT_RUN. Исправления vendor не входят в миграцию.

### GAP-TRANSPORT-004 — singleton map не обеспечивает конкурентный lifecycle

CODE_DIFF; RECORDED. B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Oracle: `spec/archive/t-24. multi-robot/requirements.md` п.15 — общий поток/последний владелец;
`spec/archive/t-32. position-manager-refactoring/requirements.md` п.23 — один поток на счёт;
`spec/archive/t-35. account-streaming/requirements.md` п.4/6 — один поток и lifecycle процесса.
Факт: параллельные первые Price Run/Order Start/Trade Start запускают candidate до повторной проверки
карты, проигравший candidate не Close/cancel. Account Start делает Close, но не отменяет parent
context adapter, который ждёт незакрытый rawCh. Проверки identity и последующий Stop не атомарны;
конкурентная публикация stream относительно полного Stop также не линеаризована.
Проверены обе проверки map, создание/публикация, Release/dropOwner и stop paths. Последовательная
production startup не является доказательством безопасности публичных конкурентных методов.
Риск: лишний upstream stream/adapter и teardown другого поколения при допустимом interleaving.
Итог: REQ/AC-003/006 имеют последовательную область,
[L-004](../../contracts/broker-transport/r01.md#l-004--конкурентный-lifecycle).
Evidence: semantic-review, static; эксплуатационный interleaving и race detector NOT_RUN.

### GAP-TRANSPORT-005 — outer reconnect сбрасывает backoff раньше получения данных

CODE_DIFF; RECORDED. B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Oracle: `spec/archive/t-25. multi-symbol-price-provider/requirements.md` п.13/13.1 и
`acceptance_criteria.md` AC-HAPPY.6: «наращивает backoff по stream.cfg (InitialBackoff → MaxBackoff)».
Факт: reconnect умножает backoff, но затем после NewBarStreamWithChannel сбрасывает его в InitialBackoff
до Start/первого бара. Закрытия без данных дают default паузы 1s,1s,… до MaxAttempts, а не 1s,2s,4s,… .
Счётчик попыток при этом сохраняется до получения сообщения. Аналогичный reset найден в трёх
account providers. Проверены весь reconnect и reset в runReader; внутренний vendor backoff — отдельный
механизм, он не выполняет обещание local oracle. Reconnected означает Start handle, не broker ack.
Риск: более частые попытки и преждевременная индикация восстановления. Итог: REQ/AC-005 и
[L-005](../../contracts/broker-transport/r01.md#l-005--backoff-и-смысл-reconnected).
Evidence: semantic-review; статическая последовательность, runtime NOT_RUN. Дефект не закреплён как норма.

### GAP-TRANSPORT-006 — неполная spec unary/conversion границ

CODE_ONLY; RECORDED. B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Поиск spec: T-24/T-25 REQ/AC/CON, docs/robot/price-provider.md, T-32/34/35, T-29/T-49 proposals,
T-41 revision 4 и integration handoff. Они не дают завершённого oracle точных auth retry и
normalization/history-period границ; будущая T-41 не превращается в выполненную норму.
Факт: RetryUnauthenticated обновляет JWT/повторяет call и при PlaceOrder; точные conversion/timeframe,
volume truncation, Quote Turnover, ForLastDays now+15min определены adapter/latest provider.
Run сверяет только наличие @/ticker; timeframe второго owner не сравнивается, MIC по payload не
проверяется. brokerretry при attempts<=0 возвращает zero,nil, а при отменённом ctx всё равно вызывает fn.
Кодовые основания: refresh.go, adapter.go, latest_candles_provider.go, realtime_provider.go,
brokerretry.go, order_placer.go. Риск: ошибочное ожидание строгой валидации, at-most-once размещения
или общего finite timeout. Placement consequence передано ST-ORDERS, history sufficiency — ST-LIVE-STRATEGIES.
Итог: TRANSPORT-REQ/AC-001/002/007, фактические [L-006](../../contracts/broker-transport/r01.md#l-006--валидация-routing-и-timeframe)
и [L-007](../../contracts/broker-transport/r01.md#l-007--unary-retry-не-гарантирует-exactly-once-и-deadline).
Evidence: semantic-review и sources-B, static; runtime NOT_RUN. CODE_ONLY не объявляет все перечисленные
границы дефектами; потенциальные ошибки оставлены ограничениями, их исправление требует своей работы.

### GAP-EVENTS-001 — Publish может успешно поставить сигнал завершённому worker

CODE_DIFF; RECORDED. Срез B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Oracle: `spec/archive/t-22. async-bus/requirements.md` п.2/13 — inactive игнорируется, накопление без
потерь; `acceptance_criteria.md` HAPPY.10/12 — обработать принятые сигналы/drain.
Факт: async_bus.go Publish читает rq и closed=false, освобождает b.mu, затем вызывает enqueue.
Между ними Close может очистить router и дождаться worker, который увидел пустую очередь;
enqueue не проверяет closing/done и возвращает управление без error. Аналогичная поздняя запись
возможна при Unregister; после fatal dead worker остаётся в map до teardown владельца.
Проверены enqueue/run/Close/Unregister/error path; повторного admission check нет. Production
facade/runner позже снимает worker, но не делает Publish/teardown атомарными. Риск — ложное
подтверждение постановки и недоставленный торговый сигнал. Текущая норма имеет ограниченную область:
EVENTS-REQ/AC-001/005, [L-001](../../contracts/event-delivery/r01.md#l-001--admission-не-атомарен-с-закрытием-worker).
Evidence: [events semantic-review](evidence/events-20261009/semantic-review.md), static interleaving;
runtime/race NOT_RUN. Документирование не исправляет admission race.

### GAP-EVENTS-002 — новая регистрация может обогнать завершение старого worker

CODE_DIFF; RECORDED. B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Oracle: T-22 `requirements.md` п.1/8/11 — один worker и полный порядок внутри робота;
`acceptance_criteria.md` HAPPY.11/EDGE.12 — restart без двойной доставки после остановки.
Факт: UnregisterRobot удаляет robotID под b.mu до stopWorker/ожидания done. Конкурентный RegisterRobot
успевает создать worker того же ID, пока прежний handler ещё выполняется; старый и новый handler
могут иметь одновременные внешние эффекты. Последовательный Stop→Start после возврата безопасен
в этой части. Проверены обе registry mutations, wait done, facade Start/Stop; generation fence нет.
Риск: нарушение единственности исполнителя при concurrent restart. Код production runner не
используется как доказательство произвольной конкурентной безопасности API.
Итог: EVENTS-REQ/AC-002/003 и [L-002](../../contracts/event-delivery/r01.md#l-002--concurrent-replacement).
Evidence: semantic-review, static; runtime NOT_RUN. Статус RECORDED не закрывает риск.

### GAP-EVENTS-003 — context и callback пределы описаны неполно

CODE_ONLY; RECORDED. B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Поиск прежнего oracle: T-22 REQ 12/23, AC HAPPY.12/ERR.6/8, CON ownership/lifecycle,
final-verification, docs/robot/event-bus.md. Они задают drain/эскалацию, но не полную область
Publish context, повторного Close после timeout, root cancellation idle worker и self-Unregister.
Факт: Publish игнорирует свой ctx; worker использует общий baseCtx. waitWork/popNext не слушают
ctx.Done. Close timeout отменяет baseCtx, не ждёт завершения handler; subsequent Close возвращает
nil по closed без ожидания. Unregister без timeout. onFatal/metrics синхронны вне safeSignal:
callback, вызывающий self-Unregister, ждёт собственный done. Queue хранит borrowed pointers без
копии и durable journal; размер не ограничен. Это существенные границы завершения/доставки,
а не требования сохранять опасные режимы.
Проверены constructor/Publish/run/waitWork/Close и реальные facade→engine→runner callbacks;
production callback не назван self-Unregister. Восстановимость broker/DB исходов передана orders/
positions, процессный drain — robot-lifecycle (Supervisor финализирует runners до Bus.Close).
Итог: EVENTS-REQ/AC-003–005/CON-001,
[L-003](../../contracts/event-delivery/r01.md#l-003--cancellation-callbacks-и-повторный-close), L-005/L-006.
Evidence: semantic-review, static; runtime NOT_RUN. Потенциальные blocking/OOM/late-call риски открыты.

### GAP-EVENTS-004 — документация приписывает bus dedup и account-scoped delivery

CODE_DIFF; RECORDED. B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Прежние утверждения: `docs/robot/event-bus.md` §1 — «поверх него InMemoryBus — простая очередь/воркер»
и «каждое торговое событие несёт явный account_id»; §2 — bus гасит дубли; §3a — raw Order/Trade events
передают canonical OrderRef. Это проверены как docs-ожидания, не как новая выполненная spec T-26.
Факт: AsyncBus не использует InMemoryBus, ключ — RobotID, StrategySignal не имеет AccountID;
ExecutionRequest имеет, ExecutionResult/PositionEvent не имеют. DTO OrderStateEvent/TradeEvent
содержат raw OrderID (OrderState ещё ExecID), canonical resolution downstream. Дедупликация bus
отсутствует, RequestID.seen принадлежит Executor; PositionBook pending имеет другую область.
Проверены events/*.go, DI constructor, facade/Executor и callers internal/cmd через Git B;
InMemoryBus найдена отдельно в comparative harness, не под AsyncBus. Её offline путь сохранён
как EVENTS-REQ/AC-006 и не объявляется неиспользуемым. Риск: принять docs за boundary защиты от wrong-account/duplicate
placement. Итог: EVENTS-REQ/AC-001/002 и [L-004](../../contracts/event-delivery/r01.md#l-004--routing-не-является-dedupaccount-boundary).
Доказательства identity/placement остаются у ST-IDENTITY/ST-ORDERS; эта запись не отменяет их точечные
проверки. Evidence: semantic-review, static; runtime NOT_RUN. Старый docs не переписан до передачи норм.

## Order-management / ST-ORDERS / MIG-008

Source snapshot всех записей: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8` (B).
Состояние каждой записи: RECORDED, не исправлено; интеграция T-80 ещё не выполнена.
Основание: [рабочий смысловой разбор](evidence/orders-20261009/semantic-review.md),
[сохранённые источники и hashes](evidence/orders-20261009/sources-B.json).
VAL-DOMAIN-ORDERS завершена: EV-ORDERS-001 PASS static; runtime NOT_RUN. Эта редакционная
актуализация статуса не меняет смысл GAP; проверенный текст до неё сохранён в orders checked.zip.

### GAP-ORDERS-001 — unsuccessful placement не доказывает отсутствие broker effect

Вид: CODE_DIFF. `docs/robot/executor.md` §2 трактует Failed как «заявка не размещена»;
`spec/archive/t-43. bugfix-fix-closing/requirements.md` T-3 и AC-ERR.1/2/6 разрешают retry
при исходе «заявка не создана», исключая Critical. Историческая завершённость T-43 описана
в final-verification; она не подтверждает безопасность неизвестного transport outcome на B.
`Executor.place` любую ошибку PlaceOrderWithComment превращает в Success=false, Critical=false.
`RobotPositionFacade.placeCloseWithRetry` повторяет её через PlaceRetry без доказательства отсутствия
первого внешнего эффекта; scope refusal, QuantityFailure и post-success persistence Critical
имеют отдельные неповторяемые ветви. RequestID.seen не durable и PlaceRetry его обходит.
Проверены executor, facade, placer, auth retry (GAP-TRANSPORT-006), result consumers и будущая T-69.
Последствия: возможная повторная заявка после потерянного ответа; safe retry не следует из local dedup.
Итог по приоритету кода: ORDERS-REQ/AC-001/002 и
[L-001](../../contracts/order-management/r01.md#l-001--неоднозначная-ошибка-placement-и-retry).
Транспортный повтор остаётся отдельной причиной у broker-transport; T-69 — существующая будущая
дельта durable attempts, не evidence устранения. Дефект миграцией не исправляется.

### GAP-ORDERS-002 — live apply error останавливается на логировании

Вид: CODE_DIFF. `spec/archive/t-43. bugfix-fix-closing/requirements.md` T-4/A2 и
`acceptance_criteria.md` AC-ERR.3 требуют rejected/canceled closing → RevertClosing→open
и критическую остановку робота. Historical final-verification отмечает AC-ERR.3 PASS по helper.
На B `position/order_apply.go:applyCloseRejected` применяет committed revert, синхронизирует
канон и возвращает error. Production DI подключает PositionBook напрямую к
`OrderStreamHandler.SendOrderState`; handler только логирует error. Интерфейс subscriber
не возвращает error и не вызывает facade/onFatal. Проверены handler, provider subscriber call,
DI wiring, apply helper и отдельно QuantityFailure callback: последний здесь не вызывается.
`spec/t-65. close-order-stream-race/requirements.md` EVD-014 уже фиксирует этот остаток за T-51;
T-65 не объявляет его исправленным. Следовательно, исторический helper PASS не равен stop oracle.
Риск: после частичного apply/ошибки торговля может продолжиться без обещанной эскалации.
Итог: ORDERS-REQ/AC-006 и [L-002](../../contracts/order-management/r01.md#l-002--live-apply-error-не-передаётся-fatal-receiver).
Callback stop для invalid quantity сохраняет собственный REQ-004 и не подменяет общую политику ошибок.

### GAP-ORDERS-003 — active и settled partial opening классифицируются иначе

Вид: CODE_DIFF. `spec/archive/t-32. position-manager-refactoring/requirements.md` п.17/18,
`acceptance_criteria.md` AC-HAPPY-OPEN.3, AC-HAPPY-RESTORE.5/6, AC-EDGE-RESTORE.7:
active partial должен оставаться opening, settled partial с fill>0 — стать open,
terminal неисполненная с 0 fill — failed. Historical final-verification утверждает эти AC пройденными.
На B `shared.go:classifyOrder` различает только enum; `order_apply.go:applyOrderStateLocked`
и `book_recovery.go:reconcileOpening` открывают active заявку с positive fill, но terminal
открывающую при opening переводят в failed независимо от положительного quantity. FILLED
подтверждает open без positive quantity guard. В комментарии recovery active partial с fill>0
назван принятым упрощением; это не изменяет точный старый oracle. T-58 не меняет status semantics.
Проверены live/replay, normal GetOrders и отдельная recovery ветка; документированная замена T-34
касается close, не устраняет эту opening границу. Риск: потеря подтверждения частичного открытия
при первом terminal наблюдении либо более ранняя доступность закрытия active partial.
Итог: ORDERS-REQ/AC-007 и [L-003](../../contracts/order-management/r01.md#l-003--partial-opening-не-соответствует-settled-partial-oracle).
Это ограничение/возможный дефект, а не обязательство сохранять failed при положительном fill.

### GAP-ORDERS-004 — копии docs не отражают заменённые границы orders

Вид: CODE_DIFF. `docs/robot/executor.md` вступление обещает размещение всех заявок через Executor;
`docs/robot/order-management.md` §3 обещает partial close→open и единый live/recovery алгоритм;
§7 обоих docs относит placement resolver к T-58. Это постоянные описания реализованной системы.
На B standalone int PlaceOrder вызывается `internal/trading_system/strategies/filtered_trend_v1/strategy.go`;
comparative harness `cmd/strategy_comparison_tests/filtered_trend_v1/main.go` использует свой recorder.
Они обходят Executor. `applyCloseFilled` закрывает позицию на FILLED без проверки полноты объёма
(законная замена через `spec/archive/t-34. trade-stream-metrics/requirements.md` п.15/19).
`RestorePositions` использует local draft/orders и отдельный алгоритм, normal/catch-up также различаются.
Завершённая T-58 r4 explicitly сохраняет durable attempt/outcome будущей T-69; T-69 task.md ждёт SPEC-03.
Проверены прямые callers Git B, recovery, T-34/T-58/T-65/T-69 и текущие docs; старые нормы T-32/T-31
не объявляются самостоятельной регрессией после документированной замены.
Риск — принять устаревшую копию за single-executor/recovery/resolver гарантию.
Итог: ORDERS-REQ-001/002/007, [L-004](../../contracts/order-management/r01.md#l-004--несколько-алгоритмов-recovery),
[L-005](../../contracts/order-management/r01.md#l-005--standalone-api-вне-executor),
[L-006](../../contracts/order-management/r01.md#l-006--состояние-источников-и-будущие-дельты).
Identity guard standalone уже GAP-IDENTITY-001, не дублируется. Docs сохраняются до нормативной передачи.

## Trade-accounting / ST-TRADES / MIG-009

Source snapshot: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8` (B).
Записи RECORDED, не исправлены. Основание: [разбор](evidence/trades-20261009/semantic-review.md),
[источники](evidence/trades-20261009/sources-B.json). EV-TRADES-001 / VAL-DOMAIN-TRADES PASS static; runtime NOT_RUN.
Кандидат: [trade-accounting/r01](../../contracts/trade-accounting/r01.md).

### GAP-TRADES-001 — повтор committed сделки не восстанавливает агрегаты

Вид: CODE_DIFF. Oracle: `spec/archive/t-34. trade-stream-metrics/requirements.md` п.12/14/16,
AC-HAPPY.8/9, AC-EDGE.1/10 и CON §4/6: финальные агрегаты по полному набору сделок и live-equivalent
recovery, независимость результата от порядка. `internal/store/finam_trade.go:InsertOutcome`
коммитит новый факт до `position/trade_apply.go:recalcPosition`. Ошибка чтения или
UpdatePositionMetrics после commit оставляет ledger и старые/NULL metrics. Следующий compatible
replay выходит до recalc. Повтор order после closed также выходит до пересчёта.
Проверены callers recalc, live handler, production catch-up и legacy recovery: repair-прохода
closed metrics не найдено; coverage читает только held positions. Новый последующий trade может
исправить агрегат, но его появление не гарантировано. Локальный mutex не объединяет SQL commit.
Последствие: сохранённые сделки при stale profit/slippage, успешный duplicate не свидетельствует
о сходимости. Итог: TRADES-REQ/AC-002/003/004 и L-002; обещание crash-safe apply не мигрируется
как действующая гарантия. T-80 runtime не меняет; полнота будущего repair здесь не заявлена.

### GAP-TRADES-002 — полнота выхода сравнивается с fill другой заявки

Вид: CODE_DIFF. Oracle: T-34 requirements п.19, AC-ERR.6 и CON §4: сравнить сумму сделок
закрывающей заявки с filled_quantity именно этой заявки. На B `trade_apply.go:syncMismatch`
вычисляет sumExit по текущему CloseOrderRef, но `closeOrderFilled` выбирает максимальный fill
всех opposite-side known orders позиции. Пример: прежний close fill=5, текущий=2, текущие
exit trades=2; проверяется |2−5|, хотя текущая заявка покрыта полностью. Обратная конфигурация
также может признать неподходящий набор полным. Условия identity match в sumOrderSize проверены:
они не сужают выбор denominator. Recovery coverage проверяет каждую identity, но не заменяет
syncMismatch и не пересчитывает закрытые позиции.
Последствие: задержанный или неверный volume mismatch; partial metrics нельзя считать финальными.
Итог: TRADES-REQ/AC-006, L-004. После миграции GAP остаётся открытым.

### GAP-TRADES-003 — healthy callback не означает сходимость всего счёта

Вид: CODE_DIFF. Oracle: T-34 requirements п.19/21, AC-ERR.3/6 и CON §7: readiness деградирует
при несходимости и отражает восстановление трейд-ленты. `trade_apply.go:recalcPosition` вызывает
TradeUnconvergedSet(false) и tradeLensHealthyOrNil после любого false из syncMismatch.
False означает в том числе отсутствие entry/exit, неизвестный/нулевой fill, неполный exit или
ошибку ListKnownOrders. Production callback `internal/di/robot_process.go` устанавливает общий
TradeLensOK=true. Успешный пересчёт другой позиции способен снять деградацию первой.
Проверены обе callback ветви, условия syncMismatch и held-only coverage; счётчик множества
проблемных closed positions на этом пути отсутствует. Это отдельная причина от выбора wrong fill
в GAP-002: проявляется даже при одной заявке/позиции и неизвестных данных.
Последствие: положительная readiness не доказывает восстановление aggregates/полноты trade facts.
Итог: TRADES-REQ/AC-006, L-005; handoff account-reconciliation/observability для общей health policy.
История: T-34 `fixes-and-updates.md` §9.7 и checkpoint_phase-9 уже приняли coarse re-arm как
известное ограничение до будущей позиционной сверки. Эта запись сохраняет прежнее расхождение,
не объявляет его вновь возникшей регрессией и не отменяет согласованное отложенное устранение.

### GAP-TRADES-004 — полный ledger до close не гарантирует объёмного алерта

Вид: CODE_DIFF, граница отложенной сходимости. Oracle: T-34 requirements п.14/19, AC-ERR.6,
CON §4: после сходимости выходных trades рассинхрон entry/exit вызывает диагностику независимо
от порядка доставки. В `order_apply.go:applyCloseFilled` после committed close вызывается
`recalcPosition(..., false)`; в `trade_apply.go` syncMismatch выполняется только при escalate=true.
Если entry=3, close fill=2 и exit=2 уже сохранены до terminal close, этот close запишет profit,
но не вызовет volume mismatch. Дубли не пересчитают, held-only coverage пропустит closed.
Проверены оба callers recalc, production GetTrades/catch-up, handler и отсутствие другого caller
UpdatePositionMetrics: отдельного финального diagnostic repair на B не найдено.
От GAP-001 отличается отсутствием ошибки persistence: все операции успешны, пропущен именно
триггер сверки. Исторический запрет преждевременной эскалации на close сохраняется; он не
доказывает наличие последующей проверки. Grace/повторная сверка явно отложены T-34 requirements
«Отложенные задачи» и fixes §8.8/9.7. Итог: TRADES-REQ/AC-006, L-010;
handoff ST-RECONCILIATION/ST-OBSERVABILITY. Это не требование включить безусловный алерт на close.

### GAP-TRADES-005 — исходные CON смешивают принятые решения и устаревшие обещания

Вид: CODE_DIFF нормативных копий. T-34 constraints §2 называет price/metrics decimal, тогда как
финальные requirements п.3 (R4.1), DDL и `computeTradeLens` используют float. Constraints §4 и
requirements п.14 обещают per-position FIFO; T-34 fixes §8.6 явно откладывает очередь, а T-65
REQ-INV-004/CONC задаёт локальный линейный порядок и recheck, не FIFO по времени прихода.
Constraints/AC-ERR.1 требуют общий brokerretry для insert; fixes §9.6 принимает собственный
bounded цикл, поскольку gRPC classifier не подходит DB insert. В B обычный insert retry
повторяет non-identity ошибки, а brokerretry используется для legacy GetTrades.
Проверены final requirements, историческая final-verification, checkpoints 8/9, fixes, mutex/retry
и актуальная T-65; исправленный recheck не выдаётся за FIFO. Последствие — неверные ожидания
precision, очередности и retryability из устаревшего документа. Итог: TRADES-REQ/AC-003/005,
L-008. Старые spec сохраняются как история, передача норм будет адресной.

## Account-reconciliation / ST-RECONCILIATION / MIG-010

Source snapshot: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8` (B).
Состояние записей: RECORDED, не исправлены. [Источники](evidence/reconciliation-20261009/sources-B.json),
[смысловой разбор](evidence/reconciliation-20261009/semantic-review.md).
Кандидат [account-reconciliation/r01](../../contracts/account-reconciliation/r01.md), EV-RECON-001 /
VAL-DOMAIN-RECONCILIATION PASS static; runtime NOT_RUN.

### GAP-RECON-001 — мультимножество с одинаковыми sort keys зависит от порядка

Вид: CODE_DIFF. Oracle: `spec/archive/t-35. account-streaming/requirements.md` п.8/15,
AC-EDGE.2, CON детерминированная сериализация и мультимножество без учёта порядка.
`internal/account_stream/state.go:positionsSortKey` включает только symbol/quantity/average_price.
`positionsChanged` сортирует по этому ключу, затем сравнивает попарно pnl/margin; Serialize сортирует
тем же ключом и пишет полный content. Две позиции с одинаковыми ключами и margin=1/2, переставленные
в следующем кадре, могут дать Changed=true при неизменном мультимножестве и разный payload order.
Проверены FromProtoResponse, normalizeOrder, positionsChanged, Serialize и вход адаптера: запрета
таких повторяющихся ключей/слияния позиций до reducer не найдено; схема repeated positions не
сводится кодом к unique symbol map. Независимый поиск не выявил альтернативного matcher.
Последствие: лишние event/seq/write и недоказанная каноничность сериализации для equal-key строк.
Итог: RECON-REQ/AC-002, L-003. Основное различение количеств/цен сохранено; это не разрешение
игнорировать pnl/margin или ослабить исторический multiset oracle.

### GAP-RECON-002 — отказная гидрация не восстанавливает источник seq

Вид: CODE_ONLY — существенный отказный путь не имеет отдельного oracle в T-35.
Исследованы T-35 requirements п.7/14, AC-HAPPY.7/EDGE.4/6 и ERR.2, CON «Гидрация», corrections A/B/C:
они описывают успешное восстановление и rollback ошибки **записи**, не политику ошибки начального
MAX(seq). `internal/account_stream/reducer.go:hydrate` при такой ошибке ставит lastSeq=0 и продолжает
worker. Если журнал содержит seq=1, новый changed frame пробует 1, получает UNIQUE conflict;
processFrame не продвигает seq и не вызывает hydrate/MaxSeq повторно. Последующие changed frames
повторяют конфликт. Аналогичный отсутствующий reconcile нужен при неизвестном результате commit,
но его конкретный исход в этой миграции не моделировался и не объявляется runtime finding.
Проверены store transaction/MAX(seq)/unique DDL, worker loop и production lifecycle: отдельного
re-hydration caller после write failure не найдено. Последствие — поток принимается и gauges
обновляются, а durable account journal перестаёт продвигаться до внешнего вмешательства/restart.
Итог: RECON-REQ/AC-003/004, L-005; запись сохраняет неопределённость желаемой retry/fail-start policy.
T-80 не вводит эту политику и не объявляет продолжающееся чтение доказательством persistence.


## Position-lifecycle / ST-POSITIONS / MIG-011

Разбор продолжается. Следующий вывод подтверждён статическим прослеживанием на B;
полнота домена и VAL-DOMAIN-POSITIONS ещё не установлены.

### GAP-POSITIONS-001 — recovery не заменяет существующий канон после перехода

Вид: CODE_DIFF. Состояние: RECORDED. Срез: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Источник: `spec/t-65. close-order-stream-race/requirements.md`, r3, REQ-FUNC-009:
«После каждого применённого перехода или допустимого no-op канон, held-индексы и производный
position size ОБЯЗАНЫ отражать актуальное persistent state». REQ-CONC-004 включает все recovery
ветки. Завершённость T-65 подтверждена final-verification.md «ГОТОВО К ПРИЁМКЕ», 58 AC;
тот исторический PASS не является выполненной сейчас проверкой данного сценария.

Факт: startup `runner.Start → facade.LoadHeld → syncHeldCandidate` помещает opening/open/closing
в книгу. Фоновый `runner_wiring.Reconcile = Book.ReconcileSymbol → RestorePositions` может
изменить persistent status, но `restoreOpeningToOpen → addOpen`,
`restoreCloseActive → addClosing`, `restoreCloseTerminal → addOpen` не заменяют запись,
если byPos уже содержит тот же ID. Helpers возвращают false до обновления bySymbol/метрики.
Например, LoadHeld(opening) → broker FILLED → committed MarkOpen оставляет GetPosition.status=opening;
LoadHeld(open) → active close → MarkClosing может оставить в книге open. Это последовательный
путь; общий per-position lock не устраняет ошибку публикации snapshot.

Проверенные альтернативы: execution result и order apply используют syncCanonicalPositionLocked;
LoadHeld и ветка changed-candidate используют syncHeldCandidate. Они способны позже обновить книгу,
но не вызываются автоматически как часть перечисленных успешных heavy recovery transitions.
Тест `TestBook_RecoverOpen_ActiveCloseBringsToClosing` начинает с пустого канона и проверяет
persistent closing/непустой GetPosition, что не доказывает обновление предварительно загруженного
канона. Тест повторного Restore проверяет отсутствие дубликатов, а не смену статуса имеющегося ID.

Evidence: [рабочая сверка](evidence/positions-20261009/semantic-review.md),
точные тексты в sources-B.zip рядом. Runtime/DB NOT_RUN. Риск: неверная доступность close,
лишняя попытка закрытия и устаревший производный размер. Итог: [POSITIONS L-001](../../contracts/position-lifecycle/r01.md#l-001--существующий-канон-heavy-recovery); прежний oracle сохранён.
Миграция T-80 не исправляет этот код и не закрывает GAP от публикации описания.

### GAP-POSITIONS-002 — rollback draft оставляет восстановленный pendingPos

Вид: CODE_DIFF. Состояние: RECORDED. Срез B: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Oracle: `spec/t-65. close-order-stream-race/requirements.md` r3 REQ-FUNC-009 и REQ-CONC-004
(производная память соответствует persistent state, включая draft recovery). T-65 завершена
по final-verification.md. `spec/archive/t-21. robot-refactoring/requirements.md` п.26a(vi/vii)
требует draft→failed при отсутствии подтверждения; этот persistent переход действительно выполнен.

Факт: `Runner.Start → facade.LoadHeld → book_recovery.LoadHeld` сохраняет draft D в pendingPos.
Последующий heavy RestorePositions при отсутствии local/broker order выполняет restoreRollback:
committed MarkFailed, лог, return nil; pendingPos[D] не удаляется. На следующем проходе D уже не
в draft/held SQL выборках. GetPosition продолжает возвращать старую копию D, activePositionsLocked
включает её, а новое открытие остаётся заблокировано (not_reconciled либо open_pending).

Альтернативы: removeHeldCandidate умеет exact cleanup, но вызывается при сменившемся candidate
между list/re-read, не после собственного restoreRollback. Order apply удаляет канон, но не
является гарантированным будущим событием для draft без заявки. Process restart создаёт новую
память; обычный Stop/новый run сохраняет сегмент. Это отдельная причина от GAP-POSITIONS-001.

Итог: [POSITIONS L-002](../../contracts/position-lifecycle/r01.md#l-002--очистка-восстановленного-draft).
Evidence: sources-B.zip и semantic-review.md в evidence/positions-20261009; статическое
прослеживание. Runtime/DB NOT_RUN. Риск — блокировка торговли после успешного persistent rollback.
Устранение не входит в документарную миграцию; публикация контракта не закрывает запись.

### GAP-POSITIONS-003 — UUID-only oracle не совпадает с проверкой raw OrderId

Вид: CODE_DIFF. Состояние: RECORDED. Срез B: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Oracle: `spec/t-65. close-order-stream-race/acceptance_criteria.md` AC-COMP-002: same AccountID и
IdentityID с неполными aliases дают same-effect, «доступность одного сырого alias» не меняет outcome;
REQ-FUNC-005/COMP-002. Исторический final-verification T-65 объявляет все 58 AC PASS.

Факт API: `book.go:positionMatchesOrderRef` кроме UUID проверяет raw O; incoming.O пуст
совместим только с nil position.O. `applyOpenResult/applyCloseResult` используют исходный result.Ref
после committed transition; store `withPositionRef` канонизирует ref по сохранённой identity.
При уже сохранённой позиции/identity с O и том же входящем UUID/E без O store может вернуть
same-effect snapshot с O, после чего book возвращает committed_snapshot_mismatch и оставляет pending.
В closed post-check действует та же raw-проверка. UUID-only oracle не соблюдается этим API.

Проверены альтернативы: `positionHasOrderRef` в store также включает O, но получает canonical
ref. `TestT65_Contract_EvidenceProfiles/scoped_identity_accepts_alias_variation` вызывает только
тестовый t65ScopedSameEffect (account+UUID), не production result/store path. Этот тест не доказывает
совпадение production поведения с его oracle. Неполный DTO конструктивно валиден NewOrderRef;
обнаруженный предел относится к заявленному scoped API, а не к доказанному реальному брокерскому
инциденту. Текущий Executor обычно возвращает canonical ref; частота/достижимость alias evolution
из конкретного broker trace не установлена и здесь не выдумывается.

Итог: [POSITIONS L-004](../../contracts/position-lifecycle/r01.md#l-004--равенство-raw-o-дополнительно-к-uuid).
Evidence: sources-B.zip, semantic-review.md; прочитаны тела production predicates и test-only helper.
Runtime/DB NOT_RUN. Риск API — ложный conflict и сохранение pending для той же identity.
Исторический oracle сохраняется; не ослаблен до raw equality и не объявлен новым PASS.


## Risk-admission / ST-RISK / MIG-012

### GAP-RISK-001 — production default Size=4 вместо исторического 1

Вид: CODE_DIFF. Состояние: RECORDED. B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
Источник: `spec/archive/t-32. position-manager-refactoring/requirements.md` п.2 и
`acceptance_criteria.md` AC-HAPPY-RISK.1: default Size=1, без сети. Final-verification задачи
отмечает risk AC пройденными. T-34 §10 переводит интерфейс на decimal, реальную формулу
называет вне scope; отмены default=1 в рассмотренных требованиях/corrections не найдено.

Факт: `risk_management/risk.go:defaultSize` равен decimal(4); RobotProcess создаёт
NewFixedAllocationRisk без изменения Size. Новая открывающая request получает 4, если остальные
гейты разрешили открытие. `risk_test.go:TestFixedAllocationRisk_DefaultSize` и Book_RiskSizeInRequest
уже ожидают 4; изменение теста не доказывает изменение исходного product oracle.
Итог: RISK-REQ/AC-001 описывает B; прежний oracle здесь сохранён. Риск — иной объём новой заявки
относительно исторически заявленного default. Причина изменения не установлена.
Evidence: evidence/risk-20261009/sources-B.zip, caller-search.json, semantic-review.md; static,
runtime/БД NOT_RUN. Публикация описания не устраняет расхождение.

### GAP-RISK-002 — ценовые hints T-32 отсутствуют в production вызове

Вид: SPEC_ONLY в ограниченной области completed T-32 wiring. Состояние: RECORDED. B тот же.
Источник: `spec/archive/t-32. position-manager-refactoring/requirements.md` «Уточнения / Цена для
риска», п.1/2: ядро передаёт последнюю цену/шаг в SizeRequest; цена/equity заполняются хинтом
из ядра/GetAccount, хотя FixedAllocationRisk пока их не использует. Историческое завершение —
final-verification T-32; отсутствие hints не переименовывается в выполненную future формулу.

Факт: единственный production ComputePositionSize caller — book.go:onOpenSignal; заполняет
AccountID/RobotID/Symbol/Side, Price/PriceStep остаются zero. FixedAllocationRisk не содержит
portfolio/account/provider dependency и req не читает. Account reducer/metrics не имеют обратного
канала к этому объекту. Проверены DI, интерфейс/implementation, все Go callers B и соседние
account consumers; альтернативного production hint setter не найдено.

`spec/backlog/t-62. instrument-risk-specification/proposal.md` §«Что уже есть» прямо фиксирует
незаполнение этих полей и планирует evaluator; T-36/59/62 остаются будущими задачами. Это известный
остаток старого wiring, не утверждение новой регрессии или отсутствия всех market/account данных.
Итог: [RISK L-002](../../contracts/risk-admission/r01.md#l-002--pricecapital-hints-не-подключены).
Риск: подключение формулы, доверяющей комментариям/hints, получает нулевые входы.
Evidence: sources-B.zip/caller-search.json/semantic-review.md; runtime/БД NOT_RUN.

## Robot-lifecycle / ST-ROBOT-LIFECYCLE / MIG-013

Общий source_snapshot всех записей этого раздела:
`1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8` (B).
Источники сохранены в [sources-B.zip](evidence/lifecycle-20261009/sources-B.zip),
[manifest](evidence/lifecycle-20261009/sources-B.json); способ — статическое чтение цепочек
main → DI → supervisor → runner/store и исторических оракулов. Runtime/БД NOT_RUN.
[Смысловой разбор](evidence/lifecycle-20261009/semantic-review.md).
T-28 final-verification оставляет DB/migration проверки невыполненными; T-30 и T-37 содержат
исторический успешный итог. T-24 final-verification имеет открытые findings: ни архив, ни
чужой старый PASS не объявляются новым подтверждением на B. Дальнейшее действие для записей —
отдельная реализационная задача; документарная миграция не исправляет код и не закрывает GAP.

### GAP-LIFECYCLE-001 — обход owner guard при финализации

Вид: CODE_DIFF. Состояние: RECORDED; интеграцией T-80 не разрешается.
Источник: `spec/archive/t-30. runtime-run-fixes/requirements.md` 4/5,
`constraints.md` «невладелец пропускает Finish/Mark*», historical final-verification.
Прежнее ожидание: только владелец живого run записывает финализацию run и robots.status.
Факт: `internal/trading_robot/supervisor/supervisor.go:gracefulShutdown` без AmIOwner вызывает
Finish и MarkTerminated, startRobot при MarkRunning→ErrLeaseLost тоже вызывает Finish без guard.
`internal/store/robot_run_store.go:FinishRun` фильтрует только id/account, допускает перезапись
terminal run. При takeover старый handle может переписать историю и общий статус робота.
Обычные failStart/onTerm имеют guard; они не доказывают защиту остальных путей. Check/write
также не атомарны, абсолютное fencing не установлено; T-28 принимала отдельный crash/status race.
Итог: robot-lifecycle/r01.md L-001/002, REQ/AC-003/007, CON-002 rev1. Runtime incident не заявлен.

### GAP-LIFECYCLE-002 — drain шины после финализации

Вид: CODE_DIFF. Состояние: RECORDED.
Источник: `spec/archive/t-24. multi-robot/requirements.md` R3.16 требует
Stop → ожидание → Bus.Close → Finish; `acceptance_criteria.md` AC-HAPPY.8 сам содержит обратный
порядок. Сохранено именно противоречие исходных документов, а не вымышленный единый oracle.
Факт: `supervisor.go:gracefulShutdown` записывает terminal runs/robots до Bus.Close;
`cmd/trading_robot/main.go` вызывает process Close позднее через defer. Не доказано отсутствие
in-flight effects после terminal статуса; local Done не равнозначен drain process consumers.
Итог: robot-lifecycle/r01.md REQ/AC-007/L-004 rev1. Связан с GAP-EVENTS-003: тот описывает
доставку/контексты, этот — владельца порядка процессной финализации. Не независимый runtime PASS.

### GAP-LIFECYCLE-003 — потеря контроля за runner при ownership error

Вид: CODE_DIFF. Состояние: RECORDED.
Источник: `spec/archive/t-30. runtime-run-fixes/requirements.md` 6/7,
AC-HAPPY.7/AC-EDGE.4/AC-ERR.5. Требуется удалить stale handle без чужого Stop, но stale-run
не должен продолжать торговлю; ожидается последующий lease-lost teardown.
Факт: `supervisor.go:reconcile` в STOP-цикле при AmIOwner error удаляет active без Stop.
Если предыдущий heartbeat завершился ошибкой либо ещё продлил run, локальный runner не отменён.
Последующие heartbeat обходят только active: потерянный handle больше не получает lease-lost.
Новый процесс после expiry может acquire, пока старый движок ещё работает. При нормальном
успешном heartbeat loss Stop уже вызван — этот путь не обвиняется в том же пропуске.
Итог: robot-lifecycle/r01.md L-003 rev1. Ошибка guard и удаление handle подтверждены статически,
конкретный production случай не воспроизводился.

### GAP-LIFECYCLE-004 — graceful budget ограничивает только ожидание Done

Вид: CODE_DIFF. Состояние: RECORDED.
Источник: `spec/archive/t-24. multi-robot/acceptance_criteria.md` AC-HAPPY.8:
единый process budget, Bus.Close с остатком, при превышении принудительный выход.
Факт: `supervisor.go:gracefulShutdown` использует deadline лишь для ожидания Done;
Finish/MarkTerminated выполняются на WithoutCancel без deadline, Bus.Close получает полный
Graceful. SQL может задержать shutdown сверх лимита; автоматический принудительный выход
по общему deadline отсутствует. Второй пользовательский сигнал в main — отдельный механизм.
Итог: robot-lifecycle/r01.md L-004/REQ-007 rev1. Причина независима от порядка drain (GAP-002).

### GAP-LIFECYCLE-005 — дозаправка без непрерывной работы

Вид: CODE_DIFF. Состояние: RECORDED.
Источник: `spec/archive/t-37. robot-startup-retries/requirements.md` R4,
AC-HAPPY.4/EDGE.1 и CON bounded-budget; historical final-verification заявляла успех.
Ожидание: бюджет восстанавливается после T непрерывной работы без аварийного терма.
Факт: `supervisor.go:scheduleRestart` сравнивает now с lastCrash; downtime/backoff входит в T.
При валидном config stableTTL<=backoff очередной неудачный старт получает свежий бюджет, хотя
робот не работал. `TestSupervisor_TRefill_BudgetAfterStable` проверяет только позитивный сценарий
с работающим runner, не отличает оба алгоритма. Oracle не ослаблен и тест не изменён.
Итог: robot-lifecycle/r01.md L-005/REQ-006 rev1; возможны неограниченные неудачные попытки.

### GAP-LIFECYCLE-006 — lease-off не согласован с owner predicate

Вид: CODE_DIFF. Состояние: RECORDED.
Источник: `spec/archive/t-28. instance-lease/requirements.md` 9,
AC-HAPPY.9: empty InstanceID → NULL/NULL и работоспособный одноинстансный lifecycle без TTL.
Факт: supervisor передаёт исходный TTL в StartRun; store выбирает NULL/NULL по TTL<=0,
а heartbeat/sweep выключаются по InstanceID. Empty owner при TTL>0 остаётся строкой с lease;
при TTL0 SQL MarkRunRunningGuarded `owner_instance=''` не совпадает с NULL → ErrLeaseLost.
`TestSupervisor_Lease_LeaseOff_NoHeartbeatNoSweep` использует fakeRuns и проверяет лишь отсутствие
heartbeat/sweep, не реальную SQL-композицию. Production newInstanceID+Validate включает lease,
поэтому finding ограничен документированным API tests/backtests, не обычным prod bootstrap.
Итог: robot-lifecycle/r01.md L-006/REQ-003/004 rev1.

### GAP-LIFECYCLE-007 — production cadence остаётся 30 секунд

Вид: CODE_DIFF. Состояние: RECORDED.
Источник: `spec/archive/t-42. bugfix-stream-closing-reconcile/requirements.md` п.11,
AC-HAPPY.7 и цель снижения reconcile нагрузки: интервал с 30 секунд до минуты.
Факт: `supervisor/runner.go` действительно меняет fallback defaultConvergeInterval на минуту,
но `internal/di/robot_process.go:BuildRobotProcessWithDependencies` передаёт 30*time.Second в
RunnerProcessDeps.ConvergeInterval; runner_wiring переносит его в Runner. Штатный запуск не
использует новый fallback. Literal требование к константе выполнено, заявленный operational
результат минутного cadence — нет. Итог: robot-lifecycle/r01.md REQ-008/L-008 rev1.
Логи подтверждений сами по себе — observability, этот GAP владеет частотой вызова.

### GAP-LIFECYCLE-008 — сужение duration в jitter

Вид: CODE_ONLY. Состояние: RECORDED.
Соответствующая spec предела не найдена: проверены REQ/AC/CON T-24/28/30/37/42, docs lifecycle,
RunnerDeps/RunnerProcessDeps callers. T-42 п.12 описывает deterministic jitter, но не этот предел.
Факт: `supervisor/runner.go:convergeStartJitter` преобразует положительный time.Duration в uint32.
Interval=4294967296ns даёт делитель 0; вызов из отдельной goroutine converge не имеет recover,
возможна process panic. Штатный production interval=30s и fallback=1m дают ненулевой делитель:
production incident не заявлен. Для этих значений диапазон jitter сужен до остатка по 2^32 ns,
коллизии разных robotID возможны. Итог: robot-lifecycle/r01.md L-008 rev1. Дефект не норма к сохранению.

### GAP-LIFECYCLE-009 — env override зависит от постороннего параметра

Вид: CODE_DIFF. Состояние: RECORDED.
Источник: `spec/archive/t-28. instance-lease/requirements.md` п.10 / AC-HAPPY.8:
ROBOT_LEASE_TTL переопределяет дефолт; T-24 R7/AC-HAPPY.18 описывает YAML/env configuration.
Факт: `cmd/trading_robot/main.go:runWithBootstrap` вызывает ApplyProcessConfig только внутри
условия непустого PROCESS_CONFIG. Сам `internal/di/robot_process.go:ApplyProcessConfig` умеет
обрабатывать ROBOT_LEASE_TTL/ROBOT_CONF_INTERVAL без файла, но обычный main туда не входит.
При заданном ROBOT_LEASE_TTL и пустом PROCESS_CONFIG остаётся 120s. При непустом PROCESS_CONFIG
(даже отсутствующем необязательном файле) override применяется и Validate выполняется.
Итог: robot-lifecycle/r01.md L-009/REQ-006 rev1; последствия — иной TTL/cadence, чем ожидал оператор.

## Live-strategies / ST-LIVE-STRATEGIES / MIG-014

Все записи: B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`, domain live-strategies.
[Исходники](evidence/strategies-20261009/sources-B.zip),
[manifest](evidence/strategies-20261009/sources-B.json),
[смысловой разбор](evidence/strategies-20261009/semantic-review.md).
Подтверждение — статическое чтение managed callers, реализации, docs и исторических оракулов;
runtime/БД NOT_RUN. T-41 historical final-verification ГОТОВО не является новым runtime PASS;
T-21 не имеет final-verification на B, доступны requirements/AC/CON и checkpoint phase10
(историческое evidence уже учтено MIG-011). Все записи RECORDED, интеграция T-80 не исправляет код.

### GAP-STRATEGIES-001 — panic вместо неполного прогрева

CODE_DIFF / RECORDED. Источник: `spec/archive/t-41. strategy-warmup/requirements.md` 2/4.4–6,
AC-HAPPY.1/EDGE.8/ERR.1: неполный прогрев безопасно оставляет koef nil, ошибка WarmUp нефатальна.
Факт: `internal/trading_robot/strategies/futures/universal_classic/universal_classic.go:WarmUp`
получает nil от `internal/trading_system/indicators/sma.go:CalculateSMA` при window index0 и
немедленно разыменовывает SMA при подготовке zap.Float64. Это panic до возврата error; engine
recover превращает её в crash. Аналогичное разыменование есть в HandleCandle. История,
начинающаяся с самой свечи окна, достаточна для пути; live брокерный инцидент не утверждается.
Итог: live-strategies/r01.md L-003/REQ-003 rev1. Тесты с пятью предшествующими свечами не
закрывают этот случай; oracle безопасного partial не заменяется ожиданием panic.

### GAP-STRATEGIES-002 — WarmUp и live SMA имеют разные наборы

CODE_DIFF / RECORDED. Источник: T-41 requirements 4.7 и AC-HAPPY.4 из
`spec/archive/t-41. strategy-warmup/acceptance_criteria.md`: одинаковые 5 предшествующих свечей
должны дать одинаковый результат прогрева и on-arrival.
Факт: WarmUp фильтрует предыдущий UTC-день; live HandleCandle использует всю history.
Когда до окна есть менее пяти свечей текущего UTC-дня, live включает прошлый день, WarmUp — нет.
Например, 3 предыдущие Close=100 вчера и 2 Close=200 сегодня: live SMA140, WarmUp SMA200.
При полном сегодняшнем окне расхождения нет. Первая live свеча дополнительно не добавляется
engine в history, что ограничивает equivalence. Existing integration PartialWarmupOpens прямо
компенсирует это шестью свечами вместо пяти; это не доказательство общего равенства.
Итог: live-strategies/r01.md L-002/003, REQ-002/003 rev1; формула SMA не исправляется.

### GAP-STRATEGIES-003 — SendPrice может выбрать отправку в закрытый канал

CODE_DIFF / RECORDED. Источник: `docs/robot/engine.md` §1 и комментарий
`internal/trading_robot/engine/engine.go:SendPrice` (t-44) утверждают отсутствие send-on-closed panic.
Факт: после false atomic precheck run может закрыть priceDone и prices. В select готовый receive
priceDone не имеет приоритета перед send в закрытый prices; выбор последнего паникует.
В SendPrice нет recover/синхронного запрета close. Runner Unsubscribe уменьшает окно, но Stop
отменяет engine до observer teardown; самостоятельный API также допускает concurrent close.
Итог: live-strategies/r01.md L-008 rev1. Transport GAP-003 относится к ожиданию очередей,
этот GAP владеет Engine channel boundary. Runtime race test не запускался.

### GAP-STRATEGIES-004 — коэффициент живёт между днями без явной свежести

CODE_ONLY / RECORDED. Соответствующая норма границы не найдена после T-20/21/41 REQ/AC/CON,
поиска docs/strategy и чтения единственной live implementation/callers. WarmUp обещает фильтр
чужого дня на старте, но не задаёт freshness для многодневного HandleCandle.
Факт: `universal_classic.go:HandleCandle` после open очищает SMA, оставляет koef; day reset нет.
При пропуске нового окна и отсутствии позиции старый коэффициент может разрешить новый open.
Повтор WarmUp с другим/неполным input тоже не очищает старые поля; managed startup создаёт свежий
объект, поэтому это не ошибка обычного первого WarmUp. Итог: L-004/REQ-004 rev1.
Существенное следствие — решение по устаревшему вычислительному состоянию; defect сохранён как предел.

### GAP-STRATEGIES-005 — два close-сигнала на одной expiry-свече

CODE_ONLY / RECORDED. Соответствующая норма взаимодействия normal/force не найдена в T-21,
T-34 last-day, docs/robot/engine.md §2b; описан one-shot force, но не совмещение с normal close.
Факт: `universal_classic.go:HandleCandle` при open, expiry day, не-cached и
CloseDealTime>=900 выполняет normal close, затем force branch по тому же snapshot. Получаются
два RequestID. State.forceCloseSent ограничивает только force branch; downstream book guards
могут отвергнуть второй сигнал, но это не единственная публикация. Успех Publish также не
доказывает фактический close, а флаг уже запрещает повтор force. Итог: L-005/REQ-005/006 rev1.
Финансовый двойной fill не утверждается: placement gates принадлежат MIG-008/011.

### GAP-STRATEGIES-006 — MSK deadline зависит от Local

CODE_DIFF / RECORDED. Источник: `docs/robot/engine.md` §2b «все времена — MSK», t-46 описание
15:00; T-34 AC-LD.2 сохраняет last-day signal price. Отдельного spec t-46 на B не найдено.
Факт: `engine.go:run` берёт candle.Hour(), helper/time.go — Hour/Minute без In(Moscow).
`internal/price/provider/adapter.go:createCandleFromFinamStreamingBar` использует time.Unix
с Location Local. На UTC-хосте 15:00 local соответствует 18:00 MSK; на MSK-хосте совпадает.
Day filtering отдельно UTC, early tomorrow — candle timezone. Не заявляется фактическая timezone
production host. Итог: live-strategies/r01.md L-006/REQ-006 rev1, ограниченная переносимость.

### GAP-STRATEGIES-007 — вложенный context timeout классифицируется как stop

CODE_DIFF / RECORDED. Источник: `spec/archive/t-21. robot-refactoring/requirements.md` 20,
AC-ERR.2/6: ctx.Done — штатная остановка; обычные ошибки HandleCandle проходят threshold.
Факт: `engine.go:run` проверяет errors.Is(err, context.Canceled/DeadlineExceeded) без ctx.Err().
Schedule dependency может вернуть обёрнутый context.DeadlineExceeded при живом run context;
стратегия возвращает ошибку, engine закрывает errChan без fatal send. Runner классифицирует
stopped и может припарковать робота вместо retry/crash. Не любой gRPC DeadlineExceeded совпадает
с context sentinel; предел finding — указанная error-chain. Итог: L-007/REQ-007 rev1.

### GAP-STRATEGIES-008 — календарный close без полной постоянной нормы

CODE_ONLY / RECORDED. Поиск T-20/21/34/41 REQ/AC/CON, docs/robot/strategy.md и proposal
`spec/t-xx. trading-system-deduplication/proposal.md` обнаружил упоминание существующего early
close, но не полную норму границ расписания. Факт: hasTradingTomorrow проверяет пересечение
завтрашнего дня в timezone candle с non-CLOSED сессиями; nil response/отсутствие пригодных
сессий означает отсутствие торгов, ошибка возвращается. Отсутствующий конец не ограничивает
сессию справа; nil interval/start игнорируются. Запрос выполняется даже для cached candle,
но closeOpenPosition её пропускает. Constructor не отклоняет nil assets: такая конфигурация
паникует в этой ветке; managed DI передаёт provider. Итог: STRATEGIES-REQ/AC-005 rev1.
Это существенная реализованная обязанность, а не обещание исторической точности календаря.

## Market-analytics / ST-ANALYTICS / MIG-015

Все записи относятся к B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`.
[Исходные тексты](evidence/analytics-20261009/sources-B.zip),
[manifest](evidence/analytics-20261009/sources-B.json),
[смысловой разбор](evidence/analytics-20261009/semantic-review.md).
Подтверждение — static чтение кода/DDL/callers и исторических REQ/AC/CON. Runtime/БД NOT_RUN.
Текущие оракулы, противоречащие REQ, не использованы для сокрытия расхождений.

### GAP-ANALYTICS-001 — SMA: сохранённые параметры и границы отличаются от T-7

CODE_DIFF / RECORDED. Источник: T-7 requirements Q/AC-HAPPY.6, EDGE.1/3 и checkpoint1/2 описывают batch10000, Period string, первые N-1 дат; Q говорит DO UPDATE, поздние req3/4 и HAPPY.3 — skip existing.
Факт: calculator.go начинает с i=N и усредняет N предыдущих, store batch8000/DO NOTHING, Period int. Старые ожидания противоречат друг другу и checkpoint не подтверждает B. Тип/размер batch не отдельная вечная бизнес-норма; существенны no-current-bar и отсутствие пересчёта исправленных цен.
Итог: market-analytics/r01.md REQ-001/L-001 rev1. Код не изменён.

### GAP-ANALYTICS-002 — невалидный период SMA не отклоняется

CODE_ONLY / RECORDED. Источник: Норма обработки N<=0 не найдена в T-7 REQ/AC/CON, sma skill и caller search.
Факт: Публичный Calculate принимает0 → 0/0 NaN; отрицательный N начинает цикл с отрицательного i → panic при prices[i]. Production TUI передаёт положительные defaults, поэтому production incident не заявлен.
Итог: market-analytics/r01.md REQ-001/L-001 rev1. Код не изменён.

### GAP-ANALYTICS-003 — momentum: проценты вместо отношения

CODE_DIFF / RECORDED. Источник: T-9 FR-1.3 задаёт short/long; AC-HAPPY.2 требует правильное value.
Факт: calculateMomentumForDates вычисляет (short-long)/long*100. Short110/long100 →10 вместо1.1. Текущий unit oracle и momentum skill поддерживают проценты; offline filter сравнивает Min/MaxMomentumValue в процентах. Архивный REQ не актуализирован, разрешение исправлять формулу из этого GAP не следует.
Итог: market-analytics/r01.md REQ-003 rev1. Код не изменён.

### GAP-ANALYTICS-004 — смешивание timeframe в SMA/momentum

CODE_DIFF / RECORDED. Источник: T-7 Q и T-9 FR-4.4 требуют1d; T-9 Q полагается на дневной SMAStore.
Факт: SMA всегда читает1d, но маркирует входным tfs. GetSMAByTicker не фильтрует timeframe; momentum groupSMAByDate теряет его и перезаписывает period/date последней записью. При одинаковом date SQL не задаёт tie order. UI1d защищает обычный запуск, но не произвольные сохранённые строки/API. GetSMAByFilter меняет tf scope при пустом periods.
Итог: market-analytics/r01.md REQ-001/003/L-002 rev1. Код не изменён.

### GAP-ANALYTICS-005 — дивидендные даты сдвинуты относительно колонок

CODE_DIFF / RECORDED. Источник: T-10 req3/8: cell6 last trading,7 cutoff,8 payment; fixture headers подтверждают это.
Факт: parser присваивает6 CutOffDate,7 PaymentDate,8 LastTradingDate. Fixture LKOH:01.05/04.05/14.05; current TestParser_Parse_HappyPath закрепляет ошибочный сдвиг. Он не изменяет исходный oracle. Последствия: ключ upsert и дата выборки yield/backtest отличаются от даты реестра.
Итог: market-analytics/r01.md REQ-006/007/L-004 rev1. Код не изменён.

### GAP-ANALYTICS-006 — HTML boundary: panic, class order и пустая таблица

CODE_DIFF / RECORDED. Источник: T-10 req2/4 CSS classes, AC-EDGE.1/2, ERR.2 требуют empty-slice/безопасный skip неполной строки.
Факт: Regex требует class order simple-little-table перед trades-table и double quotes. Header-only даёт error, что подтверждает существующий test вопреки AC. Valid mandatory prefix с7/8 cells проходит len<7 guard и может panic на cells[7]/[8]. Recover в Planner нет. Нет новой runtime проверки.
Итог: market-analytics/r01.md REQ-006/L-004 rev1. Код не изменён.

### GAP-ANALYTICS-007 — сумма, nullable quarter и диагностика парсинга

CODE_DIFF / RECORDED. Источник: T-10 req10/11/15/18, EDGE.2/4/6, ERR.2: amount>0, quarter NULL, лог ошибок строк.
Факт: parseAmount удаляет минус (-10→10),0 не отклоняет. Planner тоже не проверяет amount>0. Quarter string передаётся SQL как пустая строка, не NULL. Invalid row молча continue, подробного/ошибочного row logging нет. Даты optional могут стать nil без ошибки.
Итог: market-analytics/r01.md REQ-006/007/L-005 rev1. Код не изменён.

### GAP-ANALYTICS-008 — yield на более поздней цене и неоднозначный ноль

CODE_ONLY / RECORDED. Источник: Полной нормы расчёта Profit в T-10 REQ/AC/CON нет; dividends skill утверждает price on ex-date и0 при отсутствии. Прочитаны Planner и PriceCandleStore.
Факт: Planner date range inclusive [cutoff,cutoff+24h], default DESC выбирает завтра при наличии. Zero close не проверяется, отсутствующая цена записывается &0. Amount10,cutoff close100,nextday close200 даёт5%, а не10%. Store upsert построчный, ошибка оставляет ранние записи. Эти края существенны для dividend backtests.
Итог: market-analytics/r01.md REQ-007/L-006 rev1. Код не изменён.

### GAP-ANALYTICS-009 — HTTP глубина и timeout не соответствуют описанию

CODE_DIFF / RECORDED. Источник: T-10 req17/Q задаёт10s; domain dividends skill обещает7 лет, exponential1/2/4 и продолжение после HTTP error.
Факт: Planner запрашивает2 года; checked config timeout60s/retry3, TUI overall180s. Loader sleeps100ms до attempts и1/2/3s после failed attempts, даже последней; ctx не прерывает sleeps. Planner error aborts до сохранения. 10s остаётся TUI default при нулевом config. Не утверждается фактическая длительность внешнего RPC.
Итог: market-analytics/r01.md REQ-005/L-003 rev1. Код не изменён.

### GAP-ANALYTICS-010 — отдельный legacy momentum и пределы ошибок

CODE_ONLY / RECORDED. Источник: По T-7/9/10 и caller search legacy materialized views/Store.GetMomentumKoefs не имеют полного современного контракта.
Факт: Views daily_prices→prices_sma→momentum не обслуживаются новыми calculators, refresh caller не найден в изученном контуре. Legacy SMA допускает неполный prefix, momentum rounding2 и нет long0 guard. GetMomentumKoefs defer rows.Close до проверки Query error может panic; rows.Err не проверяется. cmd/momentum/classic потребляет этот путь, его study-return отдельно ST-SCENARIOS.
Итог: market-analytics/r01.md REQ-008/L-007 rev1. Код не изменён.

### GAP-ANALYTICS-011 — пределы аналитических read API

CODE_ONLY / RECORDED. Источник: T-7/9/10 не задают полную норму GetBy order/filter и внешней сортировки; исходники stores и реальные consumers прочитаны.
Факт: Momentum.GetBy без ORDER BY и nil guard, пагинация не стабильна. Dividend.GetBy вставляет OrderBy/OrderDirection строки без whitelist, текущие backtest callers используют константы; достижимый внешний injection не установлен. Broker join без DISTINCT может дублировать dividend при нескольких matches.
Итог: market-analytics/r01.md REQ-008/L-008 rev1. Код не изменён.

## Offline-trading / MIG-016

Источники: evidence/offline-20261009/sources-B.zip (B); полный путь каждого текста в manifest.

### GAP-OFFLINE-001 — интерфейс и конфигурация

CODE_DIFF / RECORDED. Источник/ожидание: T-14 requirements/AC: раздельные validated configs; trading_system_backtest skill: старый Execute и список registered TS.
Факт: На B Execute имеет key, ApplyConfig обычно не Validate/GetConfig alias; неполные legacy TS не зарегистрированы. Constructor validation не доказывает validation всех входов.
Итог: offline-trading/r01.md OFFLINE-REQ-001/L-001 rev1. Код и исторический oracle сохранены; устранение не входит в T-80.

### GAP-OFFLINE-002 — nil в ключе

CODE_DIFF / RECORDED. Источник/ожидание: T-16 AC-EDGE.2: nil поля пропускаются.
Факт: GenerateKey возвращает null для terminal nil, intermediate pointer не разыменовывает; тип numeric string Parameters может стать int. T-67 не отменяет все эти границы reflection.
Итог: offline-trading/r01.md OFFLINE-REQ-002/L-002 rev1. Код и исторический oracle сохранены; устранение не входит в T-80.

### GAP-OFFLINE-003 — автоматические label bindings

CODE_DIFF / RECORDED. Источник/ожидание: T-19 requirements/AC: CreateExecution связывает execution с labels для дальнейшего поиска.
Факт: CreateExecution создаёт dictionaries, binding calls закомментированы; JSONB Parameters является альтернативой, но binding-search не видит новые executions без Bind.
Итог: offline-trading/r01.md OFFLINE-REQ-003/L-003 rev1. Код и исторический oracle сохранены; устранение не входит в T-80.

### GAP-OFFLINE-004 — SQL bulk и конкурентное создание labels

CODE_ONLY / RECORDED. Источник/ожидание: Полного oracle предела SaveDeals и гонки нового label нет в T-16/T-19; проверены stores/DDL/callers.
Факт: SaveDeals30 parameters на строку,2185 строк дают65550. FOR UPDATE только existing labels; plain INSERT missing может завершиться unique violation при гонке. Borrowed tx не универсальная атомарность standalone API.
Итог: offline-trading/r01.md OFFLINE-REQ-003/L-003 rev1. Код и исторический oracle сохранены; устранение не входит в T-80.

### GAP-OFFLINE-005 — ProfitSingle, входы и тариф

CODE_ONLY / RECORDED. Источник/ожидание: T-13 описывает ProfitSingle как P/L единицы; T-66 фиксирует ratios/fixed. Полной нормы margin-only/Alfa boundary нет; test проверяет Commission, не ProfitSingle.
Факт: Margin вычитается в Profit, но не ProfitSingle при absolute либо margin-only. Nil candle/nonfinite/type/date не полностью guard. Alfa rounding/alignment может превысить capital; invalid threshold panic.
Итог: offline-trading/r01.md OFFLINE-REQ-004/L-004 rev1. Код и исторический oracle сохранены; устранение не входит в T-80.

### GAP-OFFLINE-006 — границы экстремумов и volume slippage

CODE_ONLY / RECORDED. Источник/ожидание: Тесты DealFactory и comment WithMAEMFE проверены; полноты временного/единичного oracle в T-11/13/16/66 нет.
Факт: Provided MFE/MAE масштабируются как per-unit вопреки comment totals; history нет lower bound, daily нет OutDate bound. Volume shortage→0, одна side model для entry/exit, нет price-step conversion.
Итог: offline-trading/r01.md OFFLINE-REQ-005/L-005 rev1. Код и исторический oracle сохранены; устранение не входит в T-80.

### GAP-OFFLINE-007 — Clone и Reset не обеспечивают полную изоляцию

CODE_ONLY / RECORDED. Источник/ожидание: T-14/15 и backtest skill предусматривают конфигурацию/cloning; полная норма retained fields не найдена. Тесты T-66 покрывают только новые поля.
Факт: Reset оставляет margin/price-step/bars; Clone теряет security/bars/dates и alias MFE ptr. Config.Clone теряет ThresholdAlivePeriod. DivFarming.Clone nil. Риск переноса настроек/отказа scenario, не доказательство конкретного production incident.
Итог: offline-trading/r01.md OFFLINE-REQ-006/L-006 rev1. Код и исторический oracle сохранены; устранение не входит в T-80.

### GAP-OFFLINE-008 — Simple universe и Momentum rebalance

CODE_DIFF / RECORDED. Источник/ожидание: T-11 req5 и AC-HAPPY.6: календарные месяцы; HAPPY.7/EDGE.1/ERR.3: пустые Simple tickers означают все акции.
Факт: Momentum Add(days*24h), Simple Validate/Execute требуют tickers; исторический checkpoint days не отменяет несогласованность REQ/AC. Capital/TopN sizing вместо общего fixed Size; ties без стабильного порядка.
Итог: offline-trading/r01.md OFFLINE-REQ-007/L-007 rev1. Код и исторический oracle сохранены; устранение не входит в T-80.

### GAP-OFFLINE-009 — futures границы и состояние

CODE_ONLY / RECORDED. Источник/ожидание: T-66 signal metadata сопоставлено; полного spec для хвостовых TP/SL, history, RTC capital нет. Skill описывает алгоритм, не все края.
Факт: Unclamped i+30 panic, недостаток i+90 пропускает normal close, open заменяет position, неверная верхняя граница history. Missing security/step может panic/ложный nil; long MAE и RTC capital расходятся с общим ожиданием корректных фактов.
Итог: offline-trading/r01.md OFFLINE-REQ-008/L-008 rev1. Код и исторический oracle сохранены; устранение не входит в T-80.

### GAP-OFFLINE-010 — различия трендовых решений

CODE_ONLY / RECORDED. Источник/ожидание: Для backtests/futures TrendCheck/SimpleTrend/FilteredTrendV1 полной спецификации не найдено в spec-search; managed live относится к другому режиму.
Факт: SimpleTrend crossing заменяет position; FilteredTrend same-day close запрещён и prevBullish меняется только на open; final open не даёт trade. Нельзя переносить live equivalence из названия стратегии.
Итог: offline-trading/r01.md OFFLINE-REQ-009/L-009 rev1. Код и исторический oracle сохранены; устранение не входит в T-80.

### GAP-OFFLINE-011 — dividend indices и nullable yield

CODE_ONLY / RECORDED. Источник/ожидание: T-10 владеет входными dividend, не полным backtest loop. Прочитаны четыре реализации/конфиги.
Факт: Base indexN против N-1, history фиксирован i>4, config indices могут panic; Long Profit nil и Momentum nil/0 не guard; sticky flags, base min1 выше capital/volume. V2 всегда SHORT/no-save.
Итог: offline-trading/r01.md OFFLINE-REQ-010/L-010 rev1. Код и исторический oracle сохранены; устранение не входит в T-80.

### GAP-OFFLINE-012 — MultiStrategy экономика

CODE_ONLY / RECORDED. Источник/ожидание: T-67 REQ-ERR-004/AC-ERR-004 исправляют strict preflight; формулы nested resizing ими не определены.
Факт: Всегда FuturesSimple/subset params, step0.001, capital+=original Profit; MFE передан также как MAE и total пересчитан повторно; metadata потеряна. Missing-input исправление не закрывает этот GAP.
Итог: offline-trading/r01.md OFFLINE-REQ-011/L-011 rev1. Код и исторический oracle сохранены; устранение не входит в T-80.

## Scenario-research / MIG-017

Все источники B сохранены в evidence/scenarios-20261009/sources-B.zip/manifest.

### GAP-SCENARIOS-001 — вложенная валидация

CODE_ONLY / RECORDED. Исторический oracle/поиск: T-15 не определяет nested both/or; config/combinator/tests и YAML проверены.
Факт и риск: Validate не рекурсивен: GenerateValues negative nested iterations может panic; both одинаковой нулевой длины проходит. Or→both генерирует parent indices, а не дочерние поля; buildCode может быть пустым. TestOrParamWithBoth закрепляет parent key, не экономический смысл.
Итог: scenario-research/r01 L-001, связанные REQ/AC rev1. Код не изменён; GAP открыт.

### GAP-SCENARIOS-002 — код комбинации и масштаб

CODE_DIFF / RECORDED. Исторический oracle/поиск: T-15 req3/HAPPY4 требует comma code; full nested/size oracle отсутствует.
Факт и риск: Code newline вместо запятых T-15; duplicate names перезаписываются в map, or order нестабилен, дедупликации/ограничения размера нет. Materialization может исчерпать память.
Итог: scenario-research/r01 L-002, связанные REQ/AC rev1. Код не изменён; GAP открыт.

### GAP-SCENARIOS-003 — reflection и shallow clone

CODE_DIFF / RECORDED. Исторический oracle/поиск: T-15 ERR3 обещает warning; req5 clone не устанавливает deep изоляцию, проверены modifier/test/caller search.
Факт и риск: CloneConfig копирует pointer/slice aliases; число в строке превращается0, integer проходит float64 с потерей больших значений. ValidateParams не вызывается production; unknown params без warning.
Итог: scenario-research/r01 L-003, связанные REQ/AC rev1. Код не изменён; GAP открыт.

### GAP-SCENARIOS-004 — исполнение и даты

CODE_DIFF / RECORDED. Исторический oracle/поиск: T-15 req1/5,ERR2/base-config periods; T-67 CON-ERR-001 разрешает fail-fast вместо continue, это согласованная замена, не дефект.
Факт и риск: base_config отсутствует, используется DI config; date defaults2024 вместо base dates. Clone вне recover может panic; nil clone внутри combination skip. skipped счётчик пишется atomically, но log читает напрямую. Context-aware scheduling не отменяет уже опубликованные записи.
Итог: scenario-research/r01 L-004, связанные REQ/AC rev1. Код не изменён; GAP открыт.

### GAP-SCENARIOS-005 — недостижимый aggregate report

SPEC_ONLY / RECORDED. Исторический oracle/поиск: T-15 req6/HAPPY7: индивидуальный и агрегированный CSV с combination filename. TSExecutor может писать собственный CSV, это не scenario pivot.
Факт и риск: generateIndividualReport stub, generateBatchReport не вызывается production. Prewarm использует base config до combination date override, pools сохраняют старый диапазон при reuse; default worker5. cmd регистрирует signal handler после Execute и ждёт signal после успеха.
Итог: scenario-research/r01 L-005, связанные REQ/AC rev1. Код не изменён; GAP открыт.

### GAP-SCENARIOS-006 — feature oracle

CODE_ONLY / RECORDED. Исторический oracle/поиск: Feature plan и report-metrics oracle сопоставлены с обеими loadData; отдельного полного spec для ML нет.
Факт и риск: Malaschitz recovery_factor←AvgLossPercent; wlattner avg_win_percent←AvgWinProfit. Legacy scalar report fields могут не отличать NULL от0 (canonical projection MIG003), нет независимой проверки соответствия learning labels.
Итог: scenario-research/r01 L-006, связанные REQ/AC rev1. Код не изменён; GAP открыт.

### GAP-SCENARIOS-007 — feature persistence

CODE_ONLY / RECORDED. Исторический oracle/поиск: Feature store/interface/DDL+два consumers; полноценный spec для identity/retry не найден.
Факт и риск: Get/unique без Type, Save INSERT вместо comment upsert; SELECT не возвращает distribution. Wlattner distribution empty string передаётся JSONB, недопустимый JSON. Concurrent check-then-insert не atomic get-or-create.
Итог: scenario-research/r01 L-007, связанные REQ/AC rev1. Код не изменён; GAP открыт.

### GAP-SCENARIOS-008 — harness и legacy research

CODE_ONLY / RECORDED. Исторический oracle/поиск: Comparison main/tests, momentum classic/Store и execution_statistic_research; полного spec для этих ограничений нет, docs cubes относятся UI.
Факт и риск: Futures игнорирует HandleCandle error, не вызывает WarmUp; сравнение не биективно и без economics. Filtered global now может сдвинуть timestamp: unbuffered send подтверждает получение, не завершение предыдущего бара; warmup slice без clamp. Momentum profits absolute, late horizons укорочены; chain statistic считает Profit0 win, continuation строго>0, последний исход включён в denominator, empty total делит0.
Итог: scenario-research/r01 L-008, связанные REQ/AC rev1. Код не изменён; GAP открыт.

## User-interfaces / MIG-018

Источники B: evidence/interfaces-20261009/sources-B.zip/manifest.

### GAP-INTERFACES-001 — граница доступа и lifecycle HTTP

CODE_ONLY / RECORDED. Источник/исходный oracle: T-18 не задаёт полный auth/lifecycle; проверены Server и cmd/api.
Факт/риск: В приложении нет auth middleware и server timeouts/graceful shutdown; CORS* не access control. Несколько handlers используют Background вместо request context. Внешняя защита не исследована и не предполагается.
Итог: user-interfaces/r01 L-001, связанные REQ/AC rev1; код не изменён.

### GAP-INTERFACES-002 — валидация и ошибки фильтров

CODE_ONLY / RECORDED. Источник/исходный oracle: API handlers+store+frontend consumers; полноценный фильтрационный spec кроме T-67 отсутствует.
Факт/риск: Malformed parameters/dates молча игнорируются, v2 filter_by_metrics пишет500 без return и продолжает SQL/JSON. v1 label lookup error превращается в no-match. limit не везде валидируется; invalid UUID может дать500. CreatedAt форматирует literal Z без UTC conversion; deals делает UTC.
Итог: user-interfaces/r01 L-002, связанные REQ/AC rev1; код не изменён.

### GAP-INTERFACES-003 — неатомарное удаление

CODE_ONLY / RECORDED. Источник/исходный oracle: ExecutionStore.DeleteBatch/caller HTTP, frontend confirmation; транзакционное обещание в spec не найдено.
Факт/риск: HTTP не создаёт transaction, ошибка после удаления deals оставляет частичный результат. Args SQL параметризованы; это не гарантия общей атомарности. Фактическое удаление не выполнялось.
Итог: user-interfaces/r01 L-003, связанные REQ/AC rev1; код не изменён.

### GAP-INTERFACES-004 — представление справочников

CODE_ONLY / RECORDED. Источник/исходный oracle: Scenario config default progression сравнен с API classifier; T-67/MIG003 metric oracle сохранён.
Факт/риск: classifyParameter распознаёт только explicit progression; empty type становится label_value без values. Все YAML валидируются каждый запрос, CWD-dependent. Labels dictionary не доказывает наличие bindings новых executions (GAP-OFFLINE-003).
Итог: user-interfaces/r01 L-004, связанные REQ/AC rev1; код не изменён.

### GAP-INTERFACES-005 — кэш и состояние frontend

CODE_ONLY / RECORDED. Источник/исходный oracle: hooks/state/fixtures, T-67 canonical compatibility учтено.
Факт/риск: Delete invalidates executions only, deals staleTime Infinity. useFilterState читает URL только при initial/mount, дальнейшая URL navigation не отдельный subscription. JSON storage местами cast без schema check, write failures не перехватываются.
Итог: user-interfaces/r01 L-005, связанные REQ/AC rev1; код не изменён.

### GAP-INTERFACES-006 — полнота куба

CODE_DIFF / RECORDED. Источник/исходный oracle: docs/3D-4D Кубы описывает отдельные3D/4D views и полный визуальный анализ; actual App/Cube/API hooks.
Факт/риск: Один3D cube route; limit5000 без cursor continuation, duplicate coordinates last wins, empty fetch сохраняет старый cube, смена осей при неизменной fetch identity может не rebuild. Heatmap всегда high=green, не учитывает lower-is-better metric direction.
Итог: user-interfaces/r01 L-006, связанные REQ/AC rev1; код не изменён.

### GAP-INTERFACES-007 — TUI navigation и счётчики

CODE_DIFF / RECORDED. Источник/исходный oracle: T-5 APP требования/AC: DD.MM.YYYY, Escape cancel/back, empty-history manual, average progress; T-6 StateAccessor.
Факт/риск: Фактически YYYY-MM-DD, empty-history30days, Escape часто сбрасывает главное меню; progress не обрабатывает key cancellation. completed/total и final render все tickers во всех колонках. Manual selectedCount считает false map keys; empty Down→cursor-1, Toggle может index panic. T-6 PriceState/StateAccessor отсутствуют, screens держат *Model.
Итог: user-interfaces/r01 L-007, связанные REQ/AC rev1; код не изменён.

### GAP-INTERFACES-008 — TUI TS config

CODE_DIFF / RECORDED. Источник/исходный oracle: T-11 UI configuration/запуск и выбранный период/tickers; model/confirm/Factory прослежены.
Факт/риск: Model получает UI dates/tickers, но не ApplyConfig; Factory.Execute использует исходную TS. Выполнение синхронно в Update, может блокировать UI. SMA/Momentum background commands меняют поля screen из worker; no dedicated cancellation.
Итог: user-interfaces/r01 L-008, связанные REQ/AC rev1; код не изменён.

### GAP-INTERFACES-009 — экспорт и ошибки файлов

CODE_ONLY / RECORDED. Источник/исходный oracle: Saver/cmd callers и market-data responsibility; отдельного полного export error oracle нет.
Факт/риск: os.WriteFile0777, panic на error несмотря на error signature, SaveToFile joins batches без дополнительного separator, reverse batches; не atomic temp+rename. CLI реальные exporters/DB не запускались.
Итог: user-interfaces/r01 L-009, связанные REQ/AC rev1; код не изменён.

## Observability / MIG-019

Источники B сохранены в evidence/observability-20261009/sources-B.zip.

### GAP-OBS-001 — регистрация/кардинальность

CODE_DIFF / RECORDED. Oracle/поиск: T-26 req26/30, AC-HAPPY16: gauge labels ограничены живыми роботами; metrics catalog/skills.
Факт/риск: Health.ClearRobot удаляет только последний symbol; UpdateRobot записывает gauges после unlock и может гоняться с Clear. TradeLens partialPrev/гauge series не имеют общего ClearRobot. Counter history lifetime process, не число только живых robots. Catalog/robot-metrics skill часть price/trade collectors описывают как отсутствующие, хотя они зарегистрированы.
Итог observability/r01 L-001/связанные REQ/AC rev1. Код не изменён.

### GAP-OBS-002 — readiness не обновляет все источники

CODE_DIFF / RECORDED. Oracle/поиск: T-26E17,HAPPY13/ERR4 требуют динамическую деградацию DB/broker/async/book/provider; docs health.
Факт/риск: DI выставляет DBUp/BrokerOK/AsyncAlive/BookOK/ProviderOK=true, других production setters найдено не было (readiness-search). DB Collect не обновляет HealthRegistry, readiness может оставаться200 при db_up0. Health robots JSON не содержит обещанные docs и `spec/archive/t-34. trade-stream-metrics/constraints.md` §7 unclassified/unconverged counts (B; obs-sources-supplement.zip).
Итог observability/r01 L-002/связанные REQ/AC rev1. Код не изменён.

### GAP-OBS-003 — session/config пределы

CODE_DIFF / RECORDED. Oracle/поиск: T-26F18–21/G22–23: вне session не sick, configurable fatal window/interval и <=0 error.
Факт/риск: Кэшируется bool, не intervals, поэтому boundary stale до TTL; zero last проверяется раньше session. ReadyFatalWindow и HealthInterval не имеют consumers вне config. ApplyYAML explicit0 сохраняет default, Validate direct0 error. Ready использует errored/backoff, не заданное fatal time window.
Итог observability/r01 L-003/связанные REQ/AC rev1. Код не изменён.

### GAP-OBS-004 — уровень trade gauges

CODE_DIFF / RECORDED. Oracle: `spec/archive/t-34. trade-stream-metrics/requirements.md` п.21 и `constraints.md` §7 на B требуют состояние позиций и число неклассифицированных трейдов per robot; код recorders/position caller использует Set, не агрегирование позиций. MIG-009 владеет trade fact/dedup; полные исходники сохранены в evidence/final-20261009/obs-sources-supplement.zip. Дополнительные границы in-memory метрик ниже — CODE_ONLY наблюдения, не отдельное обещание T-34.
Факт/риск: Partial/unconverged/unclassified Set per robot, не агрегат нескольких позиций; поздний consumer overwrite может скрыть другую position. Profit histogram не net PnL, counter/histograms in-memory теряются при restart; rollback SQL не откатывает уже наблюдённую метрику автоматически.
Итог observability/r01 L-004/связанные REQ/AC rev1. Код не изменён.

### GAP-OBS-005 — ordered logging и debug

CODE_DIFF / RECORDED. Oracle/поиск: Core logger skill fixed order не включает robot_name; исходный orderedCore/test задаёт фактическое поведение.
Факт/риск: В порядке есть robot_name; priority duplicate выигрывает старый With, не новый per-call. EncodeEntry buffers не Free, WriteSyncer не обёрнут общей Lock; универсальная concurrent sink guarantee не доказана. Debug callback/global assignment без lock и unbounded goroutine, порядок/полнота доставки не гарантированы.
Итог observability/r01 L-005/связанные REQ/AC rev1. Код не изменён.

### GAP-OBS-006 — alert и dashboard смысл

CODE_DIFF / RECORDED. Oracle/поиск: T-26K31/L32 и deploy alerts/docs: desired vs active, account-scoped диагностика.
Факт/риск: ActiveVsDesiredMismatch считает count(series), не сумму0/1 значений: существующая active=0 series учитывается как активная. RobotPriceStale max by(robot,symbol) теряет account. Docs обещают дополнительные health counts и отстают от registration, Grafana files сами не подтверждают delivery/наличие scrape target.
Итог observability/r01 L-006/связанные REQ/AC rev1. Код не изменён.
