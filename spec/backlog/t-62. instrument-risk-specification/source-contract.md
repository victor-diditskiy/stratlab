# Источники профилей T-62

Нормативное уточнение REQ-001/003/005/007/011/012/013, CON-001/003/004/007.
Область первой поставки: локально каталогизированные акции (identity/net) и фьючерсы (net/sizing), RUB.
Это mapping реализации по существующим источникам и принятым правилам; payload fixtures ниже
не выдаются за запись живого ответа брокера.

## Актуальность manifest миграции

Manifest содержит тот же согласованный набор из 160 фьючерсов, снятый 2026-10-11. Read-only сверка
2026-10-12 по trade_code подтвердила уникальность всех строк и неизменность instrument_type,
last_day_of_appeal и price_step, но выявила изменившиеся primary key у 140 строк. Поэтому столбец id
и адресные UPDATE в миграции обновлены по текущей строке securities. Для всех 160 строк step_price
был NULL либо 1; конфликтов целевого значения не найдено. Состав набора и правило step_price=1 не менялись.

## Источники и поддерживаемые профили

Закреплённый API: github.com/FinamWeb/finam-trade-api/go@v0.0.0-20260813094515-ac0abddcd07d.
Пути ниже относительно grpc/tradeapi/v1. Поля GetAssetResponse: assets/assets_service.pb.go:603–640.
Локальные классы: internal/store/securities.go:40–57; выбор по supertype в GetSecurities:66.

| Правило | Источник | Поддерживаемое поведение |
|---|---|---|
| Класс акции | securities.supertype = 'Акции', SharesSecurityType | Явный локальный профиль; broker Type не интерпретируется по вымышленному enum |
| Класс фьючерса | securities.supertype = 'Фьючерсы', FuturesSecurityType | Явный локальный профиль; broker FutureDetails при наличии подтверждает futures; OptionDetails/BondDetails противоречат профилю |
| Коллизия класса | локальный supertype + broker asset_details | Акция с FutureDetails/OptionDetails/BondDetails либо фьючерс с OptionDetails/BondDetails — отказ; отсутствие details не угадывает класс, его задаёт локальный каталог |
| Денежные параметры | securities.price_step/step_price | Шаг котировки / денежная стоимость шага; локально заданные значения, не обещание broker тарифов |
| Фьючерсные min/step и units | явное решение пользователя 2026-10-11 | minimum=1 контракт, quantity_step=1 контракт; underlying conversion не используется |
| Валюта | решение пользователя 2026-10-12 | RUB; явно противоречащая source currency — отказ, не FX 1:1 |

## Identity и привязка локальных параметров

Вход адресного GetAsset — полный symbol с MIC. Разбор строго на ticker и MIC с отказом для пустых,
лишних/неоднозначных частей; старые ticker-only helpers не являются identity resolver.
GetAssetResponse.Ticker и Mic должны точно совпасть с частями запроса. Source-scoped Id и Board
сохраняются в идентичности результата; явно заданный caller board должен совпасть. Пустые Id/Board/Mic/Ticker
не дают usable-result. Уникальность Id вне конкретного источника/режима не предполагается.

Локальная строка выбирается по точному trade_code=Ticker и поддержанному supertype; требуется ровно
одна строка и отсутствие коллизии классов. Локальный каталог задаёт денежные параметры тикера;
он не доказывает broker identity. До объединения обязательна описанная проверка полного broker ответа.
Если одному trade_code соответствуют различные broker MIC/board и разные параметры, текущая локальная
схема не может их различить: профиль не расширяют молча, неоднозначный lookup отклоняется.
Частный поддерживаемый futures fixture использует точный контракт из manifest; migrations guard
проверяет одновременно id, trade_code и supertype, не один id из последовательности другой БД.

## Endpoint quantity rules

| Endpoint/поле | Акции | Фьючерсы | Основание |
|---|---|---|---|
| orders.Order.Quantity | штуки | контракты | orders/orders_service.pb.go:962; futures — принятое правило пользователя и подтверждённое исполнение quantity=4 |
| AccountTrade.Size | штуки, магнитуда с Side | контракты, магнитуда с Side | trade.pb.go:35; futures — то же явное правило класса |
| accounts.Position.Quantity | signed штуки | signed контракты | accounts/accounts_service.pb.go:744; futures — то же правило класса |
| OrderState.ExecutedQuantity | исполненная часть Order.Quantity, штуки | исполненная часть Order.Quantity, контракты | связь состояния с Order; текущий exact decimal path internal/types/order_quantity.go; отдельного multiplier не вводится |

Единица cumulative совпадает с quantity соответствующего заказа; cumulative не складывается с trade
как независимый объём. Это правило доменного контракта, не вывод из имени decimal. Missing/malformed
исходного quantity не становится валидным из-за этого mapping; исправление legacy ingress вне T-62.

## Воспроизводимые положительные contract fixtures

Это заданные field-rule fixtures для fake transport, не live captures. Строковые Type вообще не нужны.
- Futures: локальная строка из manifest id=30018, trade_code=CRU6, supertype='Фьючерсы',
  price_step=0.001, step_price=1; broker ответ с Ticker=CRU6, Mic, Id и Board, совпадающими
  с точным полным входом/ожидаемым board; без противоречащего asset_details. Quantity 4 проходит
  order/trade/account/cumulative без масштабирования; sizing metadata дают 12.521*1/0.001=12521 RUB.
- Shares: локальная строка trade_code=SBER, supertype='Акции'; broker Ticker=SBER и согласованные
  Mic/Id/Board, без противоречащего details. Quantity 10 — 10 штук, даже при LotSize=10;
  net успешен, lot-aware sizing вне поставки. Конкретные Mic/Board fixture берутся из адресного
  документированного примера, не используются как универсальные константы всех инструментов.
- Отрицательные варианты: несовпадающий MIC/ticker/board, дубликаты локального ticker, конфликт класса,
  missing local row/price_step/step_price, отличная от RUB currency, повтор того же id с иным trade_code.

Документация полного symbol/полей: https://api.finam.ru/getting-started/bystryy-start/nayti-instrument-i-proverit-torgovye-parametry/
Архивность: отсутствие в active list не является отказом identity; адресный ответ плюс локальная
строка допустимы. Если адресный источник не подтвердил обязательные данные — отказ, без удаления истории.

## Свежесть по источникам

| Вид | Авторитетный источник | Что подтверждает confirmed_at | Применение TTL |
|---|---|---|---|
| Статические правила min/step=1, quantity profile, RUB | версионированная конфигурация/код принятого профиля | confirmed_at не требуется | TTL не применяется; версия входит в content provenance |
| Локальные price_step/step_price и class/trade_code | текущая строка securities | завершённое успешное чтение из БД с проверкой identity и значений | TTL 1h/default policy применяется к времени этого чтения |
| Broker identity/availability и account-dependent поля, если нужны | успешный адресный RPC | завершение валидного ответа; при наличии пригодного source timestamp используется он | TTL применяется отдельно на каждый обязательный source result |
| Кэш/гидрация/restart | не авторитетный источник | ничего не подтверждают, сохраняют предыдущие времена | не продлевают TTL |

Чтение securities подтверждает актуальную локальную конфигурацию, а не соответствие брокерским
тарифам. step_price=1 первоначально задан миграцией, затем provider читает фактическое поле без fallback.
Ошибка запроса/валидации не обновляет время; локально выданный номер версии не обеспечивает атомарности
нескольких источников. При отсутствии общей broker revision сверяются identity и совместимость полей,
но глобальная атомарность внешних RPC не заявляется. Unknown/future timestamps для TTL-частей invalid.
Смена rules/policy повторно проверяет пригодность, restart не делает старое чтение свежим.
