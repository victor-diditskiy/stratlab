# Ревью T-62 против кода и связанных постановок

Дата: 2026-10-11. Режим: анализ и уточнение документов по `$spec-code-review`.
Актуализация после решения пользователя: DEC-62-001–003 приняты 2026-10-11, default TTL выбран 1h.
Актуальные нормы — requirements.md r6, acceptance_criteria.md r5, constraints.md r5 и source-contract.md.
Независимый SPEC-002 в verification.md закрыл T62-R04/R10; план подготовлен. Исторически:
T62-R07 — внешний ingress-risk. Исторический verdict цикла 2: до этих решений постановка была
не готова из-за DEC-62-001–003 и источников обязательных параметров.
Это авторский документарный review, не независимый этап проверки и не запуск реализации.

## Проверенный срез и ограничения

- Runtime: `b6cecce439f127894cab243e1c6f4942446ee539`, HEAD совпал с локальным master; code WIP
  основного checkout не переносился. Перенесён только `spec/`.
- Исходный WIP T-62/T-72/T-73, T-53 requirements/status, T-36 proposal и backlog сохранён до правок:
  `/private/tmp/t62-review-20261011/spec-before.zip`. Архив содержит тексты, а не только digest.
- У T-62 до ревью был только proposal; task/requirements/AC/constraints/plan/status отсутствовали.
  Прямое ревью не создаёт их и не выбирает новый flow. Принятое разделение T-62/T-72 сохранено.
- Прочитаны T-72 целиком, T-73 целиком, релевантные T-36 и T-53, требования T-58, карта/методика
  контрактов и reference-data/r01. T-53 status заявляет реализацию без final verification в другом
  рабочем состоянии; в проверенном runtime raw-intake нет. Это не основание объявлять T-53 DONE.
- GoLand tools недоступны, `.codegraph/` отсутствует; выполнено обычное статическое чтение.
  `go doc` для assets не разрешил пакет в текущем окружении; после этого прочитаны только нужные
  объявления установленного модуля из локального Go cache. Зависимости/toolchain не менялись.
- Тесты, сборка, миграции, live broker, основная и тестовая БД не запускались. Упомянутые тесты
  прочитаны как конкретные свидетельства oracle; их прошлый результат не выдан за новый PASS.
- API-свидетельство — локальный модуль из go.mod:
  `github.com/FinamWeb/finam-trade-api/go@v0.0.0-20260813094515-ac0abddcd07d` (ниже «API»).
  Комментарий закреплённого API — документированная семантика, не проверка фактических ответов брокера.

Устаревшие справки: `.claude/skills/domain/risk-manager.md` показывает int64/default 1, тогда как
`internal/trading_robot/risk_management/risk.go:35,40` использует decimal/default 4.
CLAUDE.md указывает Go 1.23.10, `go.mod:3` — 1.26.2. Эти справки не использованы как oracle;
их исправление не включено в узкую дельту T-62.

## Карта существенных путей и владельцев

| Вход/режим → обязанность | Код/источник на проверенном срезе | Владелец / результат |
|---|---|---|
| Получение справочника → полный typed snapshot | `internal/finam/client/services.go:47` AssetService; `internal/store/securities.go:40` Security; API assets types | reference-data / T-62 R1/R3. Методы API есть, готового provider нет; DEC-62-001 |
| Placement → единицы отправленного quantity | `internal/trading_robot/position/book.go:590` → `order_management/order_placer.go:49` buildOrder → API Order.Quantity | T-62 R2 задаёт единицы; risk sizing/admission — T-72/T-36; текущее число отправляется без lot conversion |
| Place/live/GetOrders → cumulative quantity | `internal/types/order_quantity.go:44` ParseOptionalQuantity; `order_stream/real_order_streaming.go:107`; T-58 requirements REQ-001/006 | T-58 сохраняет точность/presence order quantity; не устанавливает единицы и не чинит все account/trade adapters |
| Live/recovery trade → attribution → store | `order_stream/real_trade_streaming.go:88,101` → `position/trade_apply.go:57` → `position/order_apply.go:333` → `store/finam_trade.go:21` | trade-accounting/identity; raw symbol/size и exact replay сохраняются. T-53 — будущий intake, не prerequisite T-62 |
| Account stream → normalize → reducer/read | `account_stream/account_streaming.go:101` → `state.go:97,133` → reducer; T-50 read API | account-reconciliation; signed quantity сохраняется при успешном parse, nil/malformed превращаются в zero; T62-R07 |
| T-73 → broker/local сравнение | `spec/backlog/t-73. net-position-reconciliation/proposal.md`, семантика/watermark | Будущий consumer units и версии; actual net gate в рамках T-62 не заявляется |
| Открытие → отказ размера → draft | `position/book.go:590–627`; `position/book_test.go:542,564` | risk-admission/position lifecycle: risk error блокирует draft, но reason сводится к risk_size_rejected. Typed validator ещё не подключён |
| Restore/replay → старые symbol/quantity | `position/book_recovery.go:131,1200`, `store/order_identity_store.go:389`, `store/finam_trade.go:85` | identity/trade-accounting: точные сравнения, изменение canonical mapping не разрешает перепись raw facts |
| Метрики/история → ticker и notional | `account_stream/reducer.go:474,588`, `price/provider/adapter.go:125`, `tools/symbol.go:9` | observability/market-data: ticker-only нормализация существует, не подходит для нового canonical key; массовый рефакторинг вне T-62 |
| Исторический справочник/экспорт/offline | `store/securities.go`; `migrations/20251018205208_securities.sql:21,27` | reference-data: unique trade_code, нет полноценного trading identity. Добавление полей/миграция не подразумеваются автоматически |

Нормы: `spec/contracts/reference-data/r01.md` REFERENCE-REQ-001/002, CON-001 и фактические ограничения;
`account-reconciliation/r01.md` RECON-REQ-001/005; источники identity/trade-accounting сохраняют свой scope.
По `spec/contracts/README.md` редакции помечены кандидатами, не опубликованы. Они служат картой
проверенного поведения, не доказательством поставленного нового InstrumentRiskSpec. Task-local R1–R5/AC-01–11
описывают дельту T-62. Не затрагиваются календарь, offline execution, отчётные формулы и транспортный retry.

## Замечания

### T62-R01 — не определён поставляемый источник спецификации

- **Тип / риск:** пробел постановки; высокий для реализуемости и приёмки, уверенность высокая.
- **Доказательство:** исходный proposal заканчивается на «описании данных и единиц», но обещает отказ
  при stale/incomplete. `Security` содержит только ID/классификацию/ticker/PriceStep; AssetService
  объявляет чтение broker DTO, но runtime InstrumentRiskSpec/provider отсутствует. T-72 R5 говорит об
  источниках valuation, не закрепляя явно поставку справочного provider.
- **Контрпример:** T-62 поставляет DTO с fixtures; T-72/T-73 готовы вызывать его, но получить реальные
  units/step/minimum неоткуда. Принимать T-62 как готовую production-предпосылку нельзя.
- **Простое решение:** типы, validator, fixtures и явно отдельная непоставленная зависимость provider.
  Ограничение: этого недостаточно для production-приёмки consumers.
- **Полноценное:** provider поверх подтверждённого источника с account/symbol validation, immutable
  snapshots, timeout/refresh и provenance. Добавка к исходному DTO-scope: адаптер, wiring и отказные
  тесты; valuation, margin и постоянная история редакций не включаются автоматически.
- **Рекомендация / владелец / приёмка:** DEC-62-001, provider в T-62; проверить AC-06/11 с fake source.
  **Статус:** OPEN DECISION; в proposal добавлены условные требования, выбор не выдан за принятый.

### T62-R02 — broker quantity ошибочно отождествляется с лотами

- **Тип / риск:** противоречие постановок и API; высокий (масштаб суммы/сравнения), уверенность высокая
  для акций и текста API, фактическое broker поведение не проверялось.
- **Доказательство:** API `orders/orders_service.pb.go:962` — «Количество в шт.»;
  `trade.pb.go:35` — «Размер в шт.»; `accounts/accounts_service.pb.go:744` — quantity в штуках signed.
  В T-72 прежний AC требовал unit notional = risk_price × 10 для lot size 10.
  `buildOrder` передаёт size напрямую, `convertTrade` не делит его на lot size.
- **Контрпример:** 10 акций по 250 RUB, lot size 10 → старый AC даёт 2500 RUB на штуку и 25000 RUB
  за заявку вместо 2500 RUB. Это ошибка спецификации; работающий active evaluator не обнаружен,
  поэтому реальный инцидент/занижение риска не заявляются.
- **Простое достаточное решение:** endpoint-unit table и исправленный oracle акции; одно преобразование
  ровно на нужной границе. Для futures отдельно доказать quote units/contract units; «штуки» не означают
  автоматического умножения broker net на размер базового актива.
- **Полноценное:** те же нормы плюс fixtures каждого разрешённого класса и источника; это уже необходимая
  приёмка T-62, не дополнительная универсальная accounting-система.
- **Владелец / приёмка:** T-62 units, T-72 деньги; AC-02/03 и исправленный AC T-72.
  **Статус:** SPEC CLARIFIED, runtime NOT_RUN. История старого oracle сохранена в T-72 и снимке.

### T62-R03 — canonical identity допускает потерю площадки и scope

- **Тип / риск:** пробел постановки и риск изменения; высокий при совпадающих ticker, уверенность высокая
  в наличии lossy helpers; наличие такого конфликта в рабочих данных не исследовалось.
- **Доказательство:** `tools.GetTickerFromSymbol`, `provider.normalizeTicker`, `normalizeAccountSymbol`
  отбрасывают `@MIC`. SQL unique key справочника — trade_code. API GetAssetResponse различает
  ID/Ticker/MIC/Board; GetAssetParamsResponse дополнительно содержит account/symbol.
- **Контрпример:** `ABC@X` и `ABC@Y` попадают в ticker-only кэш `ABC`; параметр первого счёта/площадки
  используется для другого. Подстановка request symbol в чужой ответ скрывает противоречие.
- **Простое достаточное:** узкий lookup полного broker identity, проверка response, отказ ambiguous;
  сохранить raw IDs и account scope параметров. Принято как следствие исходной canonical identity.
- **Полноценное:** глобальная canonical migration securities/order/trade/price и alias history; существенно
  расширяет scope, затрагивает legacy/backfill и не требуется для узкого нового read contract.
- **Владелец / приёмка:** T-62 R1, AC-01/09/11; точный canonical key зависит от source evidence.
  **Статус:** SPEC CLARIFIED; глобальная миграция не согласована и не включена.

### T62-R04 — LotSize не доказывает step, minimum и денежный multiplier

- **Тип / риск:** непроверенное допущение/пробел; высокий, так как без параметров нет обещанной успешной
  спецификации. Уверенность высокая в форме API, неполная в доступности других внешних источников.
- **Доказательство:** API `assets/assets_service.pb.go:623` LotSize — штук в лоте; `:908`
  TradeLotSize — торговый размер лота, zero=absent; `:1961` ContractSize — единицы underlying/контракт.
  `MinStep/10^Decimals` описывает цену. Проверенные DTO не называют самостоятельные minimum quantity
  и quantity step. Возможность документированного вывода из TradeLotSize пока не установлена.
- **Контрпример:** TradeLotSize=0 → fallback 1 или LotSize → приложение считает неизвестный минимум
  доказанным. Либо ContractSize используется как денежный коэффициент без единицы quote.
- **Простое:** provenance каждого поля, unknown → refusal, не заполнять пробелы догадками.
  Ограничение: класс может не иметь ни одного рабочего полного fixture/ответа и не считается поставленным.
- **Полноценное:** исследовать документированные class-specific правила/дополнительный источник;
  provider и fixtures для доказанного набора. Ручные overrides и новый внешний сервис не выбраны.
- **Владелец / приёмка:** T-62 R3/AC-04/06; T-72 подтверждает денежную формулу. Дополнительный объём
  — источник недостающих параметров и его проверки, а не повтор работы evaluator.
  **Статус:** OPEN EVIDENCE. Нужна техническая проверка источника до завершения требований, не выбор
  пользователем произвольного «правильного» числа.

### T62-R05 — version/time не определяют freshness и совместимость истории

- **Тип / риск:** пробел; высокий при обновлении параметров/рестарте, уверенность высокая.
- **Доказательство:** исходный T-62 обещает version/time и stale refusal без policy/семантики версии.
  T-72 R1 получает TTL из T-36; T-73 требует раннего автономного units contract. Старые FinamTrade
  содержат Symbol/Size, но не spec version. `resolveAttribution`/restore сравнивают symbol точно.
- **Контрпример:** кэш загружен заново и получил новый timestamp, хотя источник не подтверждён;
  либо старый fill переинтерпретирован текущим lot size. DTO формально «версионирован», результат неверен.
- **Простое:** разделить schema/content/freshness, передавать policy явно, сохранять raw facts,
  выдавать целые immutable snapshots и отказывать при неизвестной совместимости исторических units.
- **Полноценное:** durable temporal history, effective intervals и воспроизводимые as-of lookups;
  дополнительное хранилище/retention/recovery, не подразумевается исходным version/time.
- **Владелец / приёмка:** T-62 R4/AC-07–09, T-73 TTL — DEC-62-002; T-36 TTL для admission уже принят.
  **Статус:** SPEC CLARIFIED по инвариантам; OPEN DECISION по policy T-73. Temporal history не выбрана.

### T62-R06 — гарантия «до draft/reservation» не обеспечивается одним DTO

- **Тип / риск:** пробел границы приёмки; средний, уверенность высокая.
- **Доказательство:** `risk.go:60` возвращает фиксированный Size. `book.go:590` вызывает risk до draft,
  но не запрашивает InstrumentRiskSpec; ошибка превращается в `risk_size_rejected`. Прямой
  `orderPlacer.PlaceOrder` также не выполняет новый validator. T-73/T-72 — будущие consumers.
- **Контрпример:** validator правильно отвергает spec в unit test, старый caller всё равно создаёт
  draft с fixed size; исходный сквозной AC не доказан.
- **Простое достаточное:** разделить приёмку provider/validator и consumer integration; typed refusal
  проверяет T-62, отсутствие торгового эффекта проверяют T-72/T-73/T-36 в их реальных путях.
- **Полноценное:** внедрить active admission и новый net gate в T-62; это дублирует соседей и создаёт
  цикл зависимости, не рекомендуется. Альтернативный legacy placer нельзя объявить защищённым без wiring.
- **Владелец / приёмка:** T-62 R5/AC-10, сквозные AC владельцев consumers.
  **Статус:** SPEC CLARIFIED; T-62 может поставляться раньше T-53/T-72/T-73/T-36.

### T62-R07 — качество raw quantity теряется до нового контракта

- **Тип / риск:** существующее ограничение ingress и риск неверной гарантии; высокий для будущей
  net-сверки, высокая уверенность по коду. Наблюдавшийся инцидент не заявляется.
- **Доказательство:** `account_stream/state.go:133` protoDecimal возвращает zero для nil/empty/malformed;
  `order_stream/real_trade_streaming.go:101` convertTrade возвращает Size=0 при неуспешном parse.
  `TestConvertTrade_Minimal_AndNil` закрепляет nil→zero, `TestNormalize_FromProtoNil` — account
  normalization. T-58 требования ограничены cumulative order quantities, где presence сохраняется.
- **Контрпример:** broker quantity malformed → canonical AccountState.Quantity=0 → валидный instrument
  spec и local net=0 → будущий naïve consumer считает значения равными. Поздний validator units не
  способен отличить явный zero от потерянного payload.
- **Простое:** честно ограничить гарантию T-62 валидными facts; для будущей T-73 отсутствие validity
  evidence не считать доказательством сравнимости. Это ограничение, а не устранение дефекта.
- **Полноценное:** ingress validation/presence/quality evidence до нормализации, handoff consumer,
  совместимость snapshot/replay и тесты nil/invalid/zero; меняет account/trade контракт и требует
  отдельного согласования. Владелец обязанности account-reconciliation/trade-accounting; новая task
  и перенос работы в T-62 этим ревью не назначены.
- **Приёмка:** настоящий zero допускается, malformed/missing отличимы и не дают false reconciled;
  trade raw intake не теряет исходное evidence. **Статус:** RECORDED OUTSIDE T-62; ограничение добавлено
  в T-73. Для readiness её строгой гарантии проблема остаётся открытой.

## Исторические варианты решений до пользовательского ответа

| ID | Решение | Риск без закрытия | Простое решение | Полноценное решение | Рекомендация и компромисс |
|---|---|---|---|---|---|
| DEC-62-001 | Состав поставки и классы v1 | Нет рабочего входа T-72/T-73 либо незаявленное расширение T-62 | DTO/validator/fixtures; отдельная работа источника, consumers пока не готовы | Provider для акций/фьючерсов с подтверждёнными параметрами, typed refusals и refresh | Provider; увеличивает объём адаптера/проверок, не добавляет valuation. Список разрешённых class mappings и источники ещё доказать |
| DEC-62-002 | Instrument freshness для T-73 | Неопределённый stale refusal или зависимость от готового admission | Явный TTL на вход T-73; wiring может читать policy T-36 без её runtime | Самостоятельная настройка freshness T-73 с отдельными эксплуатационными правилами | Явный параметр и единое значение из policy при совместном wiring; автономность без скрытого default |
| DEC-62-003 | Полнота по назначению: net comparison и sizing | Либо лишняя блокировка сверки из-за missing step/minimum, либо выдача частичного snapshot за полноценный | Один полный набор: проще API, но T-73 ждёт trading metadata | Общие identity/provenance и две явные проверки полноты по назначению | Раздельные проверки; небольшой дополнительный validator/consumer-test scope. Не разрешает sizing по неполной spec |

Вопросы переданы пользователю; отсутствие ответа не означает согласие. Подтверждение API единиц,
quantity step/minimum и class mappings — исследовательская работа, а не пользовательский выбор чисел.

## Цикл 1: выполненные уточнения и завершающий проход

- T-62: добавлены R1–R5, адресуемые AC-01–11, источники/единицы/scope/версии/границы и открытые решения.
- T-72: исправлен ошибочный oracle lot size; разделены денежная размерность и contract size;
  отражён открытый вопрос provider. Прочитана целиком, но полный отдельный аудит price/FX/margin не заявляется.
- T-73: уточнены units/freshness и предел достоверности нормализованного quantity без quality evidence.
- Backlog: сохранены P0 и порядок, добавлены открытые решения; блокирующие рёбра не изменены.
  В графе уже есть T-62 → T-72/T-73. Новая зависимость T-53 → T-62 не введена.
- Сохраняемые нормы: raw replay/ownership, signed net, отсутствие округления facts, отсутствие live effects
  в документарном ревью. Неприменимые обязанности: календарь/стратегии/commission/PnL и глобальная миграция.
- Принятые решения соседних задач не переоткрыты. Typed price/FX valuation, margin, gate и reservations
  остаются у прежних владельцев; DTO не объявляется реализованной end-to-end защитой.

Окончательная проверка документов: относительные ссылки четырёх затронутых документов разрешаются;
AC-01–11 уникальны, R1–R5 адресованы. Собственная дельта относительно снимка проверена;
`git diff --check` для изменённых tracked документов — без ошибок. Граф не менялся, связи
T-62 → T-72/T-73 согласованы с текстом. Runtime NOT_RUN. Открытые DEC/evidence и внешний ingress-risk не закрываются фактом редактирования.

## Повторный цикл 2 — 2026-10-11

Срез кода остался `b6cecce439f127894cab243e1c6f4942446ee539`; `git diff --name-only -- internal/
go.mod go.sum migrations/` пуст. Предыдущие пять затронутых документов сохранены до второй дельты
в `/private/tmp/t62-review-20261011/spec-before-cycle2.zip`. Новых task/plan/status у T-62 нет.
Пользовательского выбора DEC-62-001/002 в текущем обсуждении не получено; повторный вызов skill
не считается выбором рекомендуемых вариантов. Вопросы не объявлены закрытыми.

Проверена дельта первого цикла, повторно прочитана T-72, релевантные правила T-36/T-73 и текущая
карта контрактов. Уже уточнённые T62-R02/R03/R06 не переоткрыты. T62-R01/R04/R05 сохраняют ID.
Дополнительно прочитана официальная публичная документация; authenticated API, брокер и БД не вызывались.

<a id="source-evidence"></a>

### Уточнённое evidence источников

Веб-источники прочитаны 2026-10-11; обе страницы помечены обновлением 2026-09-28:

- [Finam: инструмент и торговые параметры](https://api.finam.ru/getting-started/bystryy-start/nayti-instrument-i-proverit-torgovye-parametry/):
  полный symbol содержит MIC; количество заявки выражено в штуках; торговый лот зависит от счёта;
  `Assets` и `AllAssets` имеют разное покрытие каталога.
- [Finam: пограничные случаи](https://api.finam.ru/getting-started/chto-delat-kogda-api-otvechaet-ne-tak/pogranichnye-sluchai/):
  zero trade_lot_size означает недоступное значение, а не разрешение подставить единицу.

Это дополнительное подтверждение T62-R02/R03/R04, не новый runtime PASS. Закреплённый protobuf
уже содержит `AllAssets` (`assets/assets_service_grpc.pb.go:50–54`), а локальный
`internal/finam/client/services.go:47–54` не выставляет его в AssetService. Веб-пример не доказывает,
что метод доступен через существующий wrapper без адаптации; обновление зависимостей не разрешено этим review.

| Поле/свойство | Доступное основание | Что остаётся недоказанным |
|---|---|---|
| ID/Ticker/MIC/Board | API GetAssetResponse; веб-описание полного symbol | Уникальность ID во всех режимах и точный состав canonical key; правила aliases |
| Order.Quantity / AccountTrade.Size / Position.Quantity | Закреплённые pb declarations первого цикла; веб подтверждает Order в штуках | Для futures — сопоставление с контрактом и underlying по каждому классу |
| OrderState.ExecutedQuantity | API описывает исполненный объём; T-58 сохраняет decimal/presence | Явное доказательство его единицы для каждой строки class/endpoint table |
| LotSize / TradeLotSize | API и веб: разные поля, торговое значение scoped по account | Равенство TradeLotSize одновременно quantity_step и minimum_quantity |
| ContractSize | API FutureDetails: underlying units per contract | Формула денежной оценки и единица котировки — T-72 |
| QuoteCurrency | API GetAssetResponse | Универсальное совпадение с валютой notional/режима торгов; не подставлять account currency |
| Content version / freshness | В просмотренных GetAsset/GetAssetParams нет общей revision/timestamp | Политика локального provenance и совместимость результатов отдельных RPC; DEC-62-002 |

Поиск в официальной документации по quantity step/minimum не дал достаточного правила, которое
позволяет закрыть T62-R04 для всех поддержанных классов. Это ограниченный результат поиска, не
доказательство отсутствия таких правил у брокера. Не создавать дефолт 1 и не обещать поддержку
класса, состоящую только из отказов; нужен хотя бы доказанный успешный fixture каждого заявленного класса.

### Продолжение T62-R05 — составной snapshot и опоздавший refresh

Новое уточнение прежней причины, ID сохранён. R4/AC-07 цикла 1 обеспечивали целостность локального
объекта, но не описывали происхождение нескольких его частей.

- **Доказательство:** AssetService имеет отдельные GetAsset/GetAssetParams; проверенные DTO не дают
  общей broker revision. T-72 R1/R5 требует freshness и версии всех применённых данных.
- **Контрпример:** GetAsset завершён в t0, GetAssetParams — в t1 после истечения TTL первого ответа.
  Присвоение всему snapshot времени t1 скрывает stale metadata. Другой случай: refresh A начат раньше B,
  B уже опубликован, A вернулся позднее и перезаписал B. Локальная immutable struct не исключает это.
- **Тип/риск:** пробел постановки, высокий при многокомпонентном provider; уверенность высокая в
  возможной последовательности, runtime provider ещё отсутствует, существующий баг не заявляется.
- **Простое достаточное:** per-source provenance/freshness, whole publication, последовательный refresh
  либо правило отбрасывания superseded result. При повторе того же содержимого различать подтверждение
  свежести и content version; после restart не допускать ложной идентичности разных редакций.
- **Полноценное:** temporal storage и согласование с внешней revision, если она существует; не требуется
  для базового предотвращения этих контрпримеров и не включено в scope.
- **Владелец/приёмка:** T-62 R4/AC-13, при поставке provider. Дополнительная работа к уже предлагаемому
  provider — metadata и race/clock fixtures; не отдельный transport manager.
  **Статус:** SPEC CLARIFIED; DEC-62-001/002 остаются OPEN.

### T62-R08 — активный каталог не доказывает отсутствия исторической identity

- **Тип/риск:** пробел постановки, средний: ограничивает recovery/диагностику архивного инструмента;
  уверенность высокая по API, фактические production holdings не читались.
- **Доказательство:** protobuf AssetsService различает Assets и AllAssets; локальный AssetService
  объявляет только GetAssets. T-62 R3 цикла 1 перечислял GetAssets как источник без границы покрытия.
  `TradeStore.FindByPositionID` (`internal/store/finam_trade.go:318`) читает историю независимо от
  доступности инструмента для новой торговли; T-62 R4 обещает сохранение replay старых facts.
- **Контрпример:** истёкший фьючерс исчез из active list; resolver трактует miss как несуществующую
  identity, хотя сохранённый trade и архивная запись существуют. Обратный риск — архивная запись
  принимается за разрешение открыть новую позицию.
- **Простое достаточное:** различать identity-known, metadata-unavailable и trading availability;
  неполный список не выдаёт authoritative not-found. Адресный lookup или сохранённое evidence
  допустимы при доказанном покрытии; новые units не угадываются.
- **Полноценное:** AllAssets с cursor и архивным локальным каталогом; дополнительны pagination,
  хранение, обновление и restart. Не обязателен без доказанной потребности, не выбран автоматически.
- **Владелец/приёмка:** T-62 R1/R3, AC-12. Наличие identity не ослабляет readiness T-72/T-73 и не
  меняет gate. **Статус:** SPEC CLARIFIED, runtime NOT_RUN.

### T62-R09 — единый критерий полноты связывает net-сверку с sizing

- **Тип/риск:** противоречие границ/неопределённое поведение; средний по доступности, высокая уверенность
  в неоднозначности текста. Это не разрешение использовать неполные данные для допуска торговли.
- **Доказательство:** T-62 R1 требует step/minimum/currencies/multiplier в общем InstrumentRiskSpec,
  R3 отказывает без обязательных полей. Одновременно границы T-62/T-73 обещают раннюю quantity-сверку
  независимо от денежного evaluator. T-72 R4 использует step/minimum для нового размера.
- **Контрпример:** identity и единица account/local количества доказаны, но TradeLotSize недоступен.
  Один validator блокирует даже net comparison; другой разработчик пропускает поля и возвращает
  тот же «валидный InstrumentRiskSpec», который T-72 ошибочно принимает для sizing.
- **Простое:** единый полный объект/validator; безопаснее по отказам, но блокирует сверку на trading
  metadata. Это разумный вариант, но его эксплуатационная цена должна быть принята явно.
- **Полноценное:** общие исходные evidence и отдельные проверки назначения net/sizing с различимым
  результатом. Дополнительно — два набора правил/fixtures; второй справочник и новый runtime не нужны.
- **Рекомендация/владелец/приёмка:** DEC-62-003; T-62 проверяет готовность нужного набора, T-73/T-72
  потребляют соответствующий результат. При выбранном разделении missing step/minimum не мешает
  доказанной quantity-сверке, но не даёт usable sizing spec; неизвестные units блокируют обе.
  **Статус:** OPEN DECISION. Условия пока не внесены как принятый AC и не ослабляют прежние отказы.

### Результат цикла 2

- T62-R02/R03 получили дополнительное внешнее подтверждение, не повторно объявлены дефектами.
- T62-R04 остаётся OPEN EVIDENCE; таблица отделяет известное от предположений.
- T62-R05 уточнён AC-13; T62-R08 закрыт на уровне spec через AC-12. Реализация не заявлена.
- DEC-62-001/002 сохранены; добавлен DEC-62-003 с вариантами. Изменения выбора пользователя не подменены.
- T-72/T-73 и backlog синхронизированы ссылками на открытый вопрос полноты; зависимости/приоритеты
  не изменены. Проверены локальные ссылки, anchor source-evidence и уникальность AC-01–13;
  собственная дельта сопоставлена со снимком цикла 1. Mermaid-граф побайтно совпал со снимком,
  `git diff --check` не выявил ошибок; исходный код, go.mod/go.sum и миграции не менялись.
  Evidence: `/private/tmp/t62-review-20261011/validation-cycle2.json`. Runtime NOT_RUN.

## Принятие решений и переход к task-flow, 2026-10-11

Пользователь явно принял пункты 1, 2, 3 и поручил выставить default, затем продолжить task-flow.
DEC-62-001 CLOSED/ACCEPTED: рабочий provider акций/фьючерсов.
DEC-62-002 CLOSED/ACCEPTED: явный TTL; выбран default 1h с возможностью настройки, missing отличается от invalid.
DEC-62-003 CLOSED/ACCEPTED: раздельная полнота net/sizing при общих identity/provenance.

T62-R01/R09 закрыты на уровне выбора scope/поведения; T62-R05 — на уровне policy/spec.
Их прежние варианты выше сохранены как история, повторного ответа не требуют. T62-R04 не закрыт
одним одобрением архитектуры: source evidence проверяется отдельно в AC-15 и на независимом 03.
Статус готовности REQ/AC/CON к проверке не означает готовность реализации или runtime PASS.

## Уточнение пользователя после циклов review: r3

Добавлены REQ-013/014, AC-17/18, CON-008: securities.step_price, источник/размерности,
поконтрактная атомарная миграция. Lot size и lot-aware sizing акций вынесены в T-83 (P3).
T62-R04 сужен: подтверждение фактического mapping price_step/step_price, источника значений и
quantity step/minimum фьючерсов; ContractSize не является обязательным для формулы через шаг.
Прежние требования полного lot-aware sizing акций в T-62 заменены этой дельтой.
Доказательство пользователя: исполнение по 4 контракта. Статический код подтверждает неизменную
передачу quantity=4; это не доказывает minimum/step всех контрактов. Независимый 03 ещё не выполнен.

## Уточнение r4 пользователя
Фьючерсы: minimum_quantity=1 и quantity_step=1; бюджет по AccountState.Equity.
Эти части T62-R04 закрыты пользовательским правилом; не требуют повторного согласования.
Остаются источники и mapping денежных параметров шага, identity/source evidence прочих путей.

## Evidence БД: список для миграции
2026-10-11, явный read-only апрув пользователя: securities, supertype='Фьючерсы', 160 строк.
CRU6 price_step=0.001; формула price × step_price / price_step. Список в
[futures-step-price-manifest.csv](futures-step-price-manifest.csv); целевой step_price=1 — решение
пользователя для всех строк, не результат обращения к брокеру. Mapping и список больше не открытые вопросы.
