# Проверка спецификации: Восстановление потоков и транспорта Finam (T-41)

## SPEC-001 — история

Статус на момент проверки: **ТРЕБУЕТ ДОРАБОТКИ**. Входы: requirements r16 / acceptance_criteria r16 /
constraints r16; baseline кода — `f087a4ce3a92a7bc699ad47c8014dd3370bca7be`.
Независимый reviewer зарегистрировал единственный blocker T41-R21: AC-SEC-003 требовал нулевую
`persistence`, тогда как AC-COMP-011/013 требовали допустимую запись raw Trade. Детали исходного
контрпримера и решения сохранены в истории SPEC-001 в Git; finding здесь остаётся исторически открытым,
не задним числом переписанным результатом.

## SPEC-002 — независимая проверка исправления

verification_id: SPEC-002

Статус: **ГОТОВО К ПЛАНИРОВАНИЮ ПО ПРОВЕРЕННОЙ ПОСТАНОВКЕ**

Дата: 2026-10-12

Проверяемые входы: requirements r16 / acceptance_criteria r17 / constraints r16.

Кодовый срез: `85073471ba65bb34f23560e9dcc6419e87cd9048`.
Область: delta AC-SEC-003 r17 против T41-R21; связанные AC-COMP-011/013, account identity/raw persistence
границы T-53 и текущие adapter → intake → business handoff источники. Это самостоятельный повторный
анализ: вывод SPEC-001 использован как заявка на проверку, не как доказательство.

### Проверка delta r17

T41-R21 **устранён в постановке**. В [acceptance_criteria.md](acceptance_criteria.md) r17, AC-SEC-003
(около строки 1504), перечисляет неизменными freshness/readiness/gate и business persistence (orders,
positions, financial effects), а для Trade с подтверждённой account identity допускает raw envelope по
AC-COMP-011/013 как отдельную, не business persistence дельту. Trade без account identity или с чужим
account не получает raw attribution/запись. AC-COMP-011 (около строки 1451) требует сохранить raw strings,
presence и parse outcome для valid-account Trade; AC-COMP-013 (около строки 1756) разделяет raw ledger
и business state/gates/freshness/readiness/broker calls. Так заданы совместимые oracle для допустимого
raw факта и отрицательные oracle для бизнес-эффектов и чужой identity.

Связанные r16 документы не противоречат уточнению: REQ-SEC-003 запрещает payload влиять на freshness,
health/readiness и apply до проверки; REQ-COMP-013 ограничивает поздний старый Trade raw-only эффектами
при доказанной identity/provenance. CON r16 сохраняет владельца T-53 raw intake и отдельную границу
бизнес-применения. Нового продуктового решения для исправления R21 не требуется.

### Проверка актуального кода

Рабочие исходники затронутых путей чисты в указанном HEAD (`git status --short -- internal` пуст).
SPEC-001 ссылался на более старый baseline; приведённые ниже факты прочитаны заново с HEAD:

- `internal/trading_robot/order_stream/real_trade_streaming.go:86-94` — `ValidateTradeEvent` до
  преобразования сверяет непустой `AccountTrade.AccountId` с account подписки. Строки 115-119 сохраняют
  исходные numeric strings и presence, включая отсутствие size, до legacy conversion.
- `internal/trading_robot/raw_intake/raw_intake.go:99-121` — raw service проверяет account scope,
  совпадение `ev.AccountID`, обязательный `TradeID`, затем передаёт store те же `accountID` и факт.
  Несовпадение или пустая identity возвращают отказ до вызова `InsertRawTrade`.
- `internal/trading_robot/order_stream/trade_stream_handler.go:81-95` и
  `internal/di/robot_process.go:838-844` — текущая live wiring после успешного intake вызывает
  `ApplyStored` без stale/fenced raw-only ветки. Это подтверждает необходимость адаптации T-41, но не
  противоречит AC r17: будущий AC-COMP-013 прямо требует, чтобы stale callback не запускал resolver inline.
- `internal/trading_robot/raw_intake/coordinator.go:252-271` принимает immutable `SourcePass`, не
  подменяет его текущим, проверяет account scope и записывает raw fact. `position/trade_recovery.go:251-280`
  повторяет account guard перед intake/apply; `store/finam_raw_trade.go:78-94,222-266` проверяет
  совпадение account, а уникальный ключ ledger использует account и broker Trade ID и хранит
  отдельные
  account ID, Trade ID, generation, exact decimals и normalized payload. Следовательно, r17 может
  задать raw-only stale путь, сохранив provenance и раздельный бизнес handoff. Точечные существующие
  тесты просмотрены только как текстовое evidence, не запускались.

### Findings и вердикт

Новых findings по проверенной delta нет. T41-R21 закрыт в содержании AC r17: неверный критерий больше
не вынуждает выбирать между raw durability валидного account Trade и нулём business effects. Проверки
будущей реализации должны отдельно подтвердить: (1) raw insert сохраняет только валидно scoped identity
и исходные поля/provenance; (2) для invalid/domain-inconsistent payload business apply, freshness,
gates и readiness не меняются; (3) foreign/unknown account не получает запись; (4) fenced late frame
не запускает resolver/apply inline. Эти проверки описаны AC-SEC-003 и AC-COMP-011/013.

### Границы

Это документарный SPEC-03 по указанной постановке и статический source review текущего HEAD; runtime
гарантии не подтверждались. Tests/build/race, БД, migrations, live broker/robot — **NOT_RUN**. Отдельно:
в основном checkout обнаружена незакоммиченная входящая редакция T-41, меняющая REQ/AC/CON относительно
проверяемых файлов cd08. Она не перенесена: поручение явно запрещает менять REQ/AC/CON, а проверяемые
входы зафиксированы здесь как r16/r17. Это граница синхронизации документов, не новый finding о delta.
Секретные пути и рабочая БД не читались; код, требования, критерии и constraints не изменялись.
