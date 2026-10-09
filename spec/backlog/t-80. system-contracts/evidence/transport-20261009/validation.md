# EV-TRANSPORT-001 — проверка кандидата на B

VAL-DOMAIN-TRANSPORT: PASS (авторская статическая проверка документации).
Срез: `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`; зависимость go-finam-grpc v0.8.1.
Runtime/race/network/broker/DB: NOT_RUN. Проверка не заявляет исправление GAP и готовность на T.

## Смысловая сверка

| Область / oracle | Прочитанное основание | Вывод |
|---|---|---|
| Auth: retries=1, первый Unauthenticated, refresh success/failure | refresh.go: цикл и ранние return; callers adapter/order_placer; vendor client/token | AC-001 соответствует веткам; mutating retry выделен L-007, общая stream recovery не обещана |
| Transient retry: 3 попытки, паузы 1/2s, fatal/cancel | brokerretry.go: IsTransient/Retry; Engine и recovery callers | AC-002 соответствует; уже отменённый ctx/attempts<=0 не скрыты; wrapper не объявлен interruptible для произвольного fn |
| Shared symbol и owner release | Run/attachOwner/dropOwner/Stop; runner wiring | AC-003 в последовательной области; duplicate Run T-25 заменён, конкурентные first Run/Start не объявлены безопасными |
| Routing и subscription | dispatchBar/Subscribe/Unsubscribe/processQueue; Engine.SendPrice | AC-004: ticker-only, nil reject, FIFO одного worker, unsubscribe wait; MIC/полный drain не приписаны |
| Локальные закрытия без данных, MaxAttempts=2 | runReader/reconnect четырёх providers | AC-005: два пересоздания, третье закрытие exhausted; паузы фактически начальные, GAP-005 сохраняет исторический exponential oracle |
| Vendor terminal/Subscribe/Close | четыре сохранённых *_stream.go, errors.go, real adapters | GAP-001/003 обоснованы полной цепочкой; комментарии adapters о terminal-close и timeout не приняты за код |
| Account ownership и consumer dispatch | Order/Trade/Account Start/Subscribe/Stop/dispatchWorker, DI process | AC-006 и CON-001; ожидание всех subscriber workers/finite vendor shutdown не заявлено |
| Conversion/history | adapter.go, latest_candles_provider.go; live callers | AC-007: Close×Vol, Quote Turnover, days<=0, symbol validation; parse errors/unknown timeframe перечислены L-006 |
| Generations и междоменные границы | frame.go, account adapter, RobotProcess setter, Coordinator; поиск caller в internal/cmd | На B production publisher не найден; T-41 task/REQ r4 остаётся будущей delta. Readiness/reducer, order/trade apply, session policy имеют явных следующих владельцев |
| Историческая полнота | T-25 REQ 1–23 + 13.1, все AC HAPPY/EDGE/ERR и CON; transport subset T-24/32/34/35; будущие T-29/41/49 | В MIG-006 сохранены source→результат и обратные связи для 7 REQ/7 AC/CON. T-24/T-34 partial evidence не повышено до полного PASS |

У исходного T-25 нет REQ 24–26: предварительная ссылка на этот диапазон удалена при сверке.
Исторический cmd/trading_robot_deprecated/main.go отсутствует на B; старое требование изменения
entrypoint не создаёт действующего legacy-пути. Источники из основного WIP не подмешаны в B.

## Структура и доступность

Команда: `python3 'spec/backlog/t-80. system-contracts/evidence/transport-20261009/check_transport.py'`.
Проверяет HEAD, 63 source hashes/соответствие локального runtime B, уникальные IDs/GAP, 8 ограничений,
обратные адреса, существование новых ссылок и якорей. Полный вывод — `structure-result.json`.
Первый запуск выявил ошибку классификации root go.mod/go.sum как external; checker исправлен,
повтор дал PASS. Это ошибка инструмента проверки, не runtime finding.

`checked.zip` сохраняет точные тексты кандидата, новых смысловых evidence и документов-владельцев;
`checked-manifest.json` содержит состав/digests. Baseline перед правками — `resume-before.zip`.
Ссылки на shared документы относятся к версии внутри snapshot; последующие домены могут их дополнить.
Структурный checker проверяет форму/доступность, смысловое заключение основано на таблице выше и
semantic-review. Одни совпавшие строки/счётчики не использованы как доказательство поведения.

## Остаток

GAP-TRANSPORT-001…006 RECORDED, runtime NOT_RUN; это не blockers документирования существующего
среза. Уточнение/исправление кода выполняется владельцами будущих изменений. Доменный пакет ещё
не опубликован; проверка актуальности B..T, ST-FINAL и ST-TRANSFER остаются впереди.
