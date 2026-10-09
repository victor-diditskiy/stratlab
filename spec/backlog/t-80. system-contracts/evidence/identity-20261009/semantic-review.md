# Авторская проверка VAL-DOMAIN-IDENTITY на B

Источник: 1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8. Метод — чтение веток/DI/SQL и сопоставление
текста кандидата с 10 AC, историческими oracle и таблицей MIG-002. Не независимое review и не runtime test.

| Проверяемый смысл | Наблюдение и итог |
|---|---|
| 001 opaque account/границы name | Код unicode.IsSpace и RuneCountInString подтверждает точные examples; direct RobotStore name исключён из обещания. PASS описания |
| 002 ownership | Predicate account, pair unique, parent locks и persisted reread прослежены; CAS false не назван OwnerMismatch. PASS |
| 003 namespaces/durability | Lookup только O→O/E→E, no mutation; evidence отдельно от primary payload; O/E двух identities даёт conflict. PASS |
| 004 legacy/ref | Guards до и после locks, withPositionRef сравнивает persisted owner/aliases; exact replay исключение отделено от new fact. PASS |
| 005 source E | Live/restore аргументы E пусты, placement сохраняет E; trade conversion не использует operation E. Partial T-74 replacement сохранён. PASS |
| 006 provenance | Вложенный Order проверяется только при наличии, Trade account обязателен; production reader scoped, direct placer ограничен L-001. PASS |
| 007 no-O/attribution | Ранний no-O до lookup; known/comment/persisted owners согласуются; run из KnownOrder; segment до second check отражён L-004. PASS |
| 008 snapshots | Обычный/catch-up snapshot preflight до loop; restore локальный этап до broker read отражён отдельно; applied=true только catch-up. PASS |
| 009 trade replay | Все существенные comparator поля перечислены; SQL equality не заменена округлением diagnostics; new/replay финансовые эффекты разделены. PASS |
| 010 placement guard | ValidateAccount/ValidatePositionScope/legacy стоят до dedup/RPC и повторяются для retry. Direct PlaceOrder исключён. PASS |
| CON-001 | Protocol hash/ordered locks/ambient tx сопоставлен docs/store и коду; broker+DB atomicity не обещана. PASS |
| Полнота | Начальные 7 групп расширены независимыми store/placer/config/schema входами; по каждой принятой норме есть путь, по каждому входу — норма/ограничение/явный сосед. PASS |
| Происхождение | T-42 historical final и T-34 historical final не переиспользуются как новый PASS; T-74 COMPLETE содержит partial replacement; T-63 source отсутствует/старый verdict не закрыт; T-69 BLOCKED SPEC-03 и T-75 fallback будущие. PASS |
| GAP | 001 direct placer, 002 validator exact bounds, 003 API-comment/segment ordering — разные причины; исходное ожидание/факт/риск/source/outcome сохранены. PASS |

Уточнения до freeze: исправлено имя BindTradesStore; найдено прежнее описание lock protocol
в docs/robot/store.md, поэтому этот CON не объявлен CODE_ONLY. Глобальный search основного checkout
не использован как источник B: поиск отсутствующих validator spec повторён в migration-worktree.
Прочитанные тесты — oracle/supporting evidence, не запуск. Существенного неразобранного identity
поведения в назначенной области не осталось; downstream обязательства ещё требуют своих проверок.

Ограничения: основная БД/брокер не использовались, миграции не выполнялись; не подтверждена схема
какого-либо deployment. Проверка T ещё не проведена. GAP RECORDED не означает исправление.
