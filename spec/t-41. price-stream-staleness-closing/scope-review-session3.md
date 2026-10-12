# Проверка границ T-41 — session3

Дата: 2026-10-12. Режим: проверка scope по запросу пользователя, не новая полная SPEC-03.

## Исправление исходного вывода

Первоначальный локальный обзор этой сессии ошибочно применял REQ/AC/CON r4 из основного checkout
к продолжению session3. Его verdict и новые локальные обозначения R16–R19 **отозваны**:
они не являются текущими findings T-41 и пересекались с уже занятыми ID авторского review.
Они не переносились в основной checkout. Собственные ошибочные добавки status/backlog отменены
без изменения импортированного WIP. Этот файл сохраняет историю исправления первоначального отчёта.

Актуальная session3 находится в `/Users/vdiditskiy/.o3-cli/o3_plugin_agent/codex/worktrees/69b7/finam-downloader/spec/t-41. price-stream-staleness-closing`: REQ/AC/CON r16,
status с принятыми DEC-41-011/012/013 и независимый SPEC-001 с единственным OPEN T41-R21.
Main и текущий 7a03 содержат r4. Более новые документы session3 не копировались поверх старых:
это проверка границ, а не массовая синхронизация или переаттестация всех требований.

## Что действительно относится к T-41

| Проверенный вопрос | Основание актуальной r16 | Вывод и граница |
|---|---|---|
| Mapping трёх account streams в generation | REQ-REC-013; status DEC-41-012 | T-41. Уже принято общее account epoch и пересоздание всей тройки. Выбор повторно не требуется; задача реализации и проверки остаётся. |
| Возраст Account и periodic trigger | REQ-REC-012/014; status r9/r10 | T-41 уже поставляет проверку 86400с, periodic 30м ±60с, общий pass 30с/15 RPC. T-50 предоставляет typed evidence/coordinator; новый TTL-механизм внутри T-50 требовать не нужно. Policy-owner T-36 не становится prerequisite T-41. |
| Cutover против начатого business apply | REQ-REC-010:500–509; CON-CONC-003; AC-CONC-009 | Интеграционная обязанность T-41, уже явно заданная: отозвать permit, дождаться допущенных effects, затем публиковать N+1; unknown write не считать успешным drain. Не второй catch-up и не новый domain writer. |
| Сохранение raw Trade при миграции транспорта | REQ-COMP-011/013; AC-COMP-011/013 | T-41 передаёт исходный envelope/pass и корректно завершает handle-bound pass. Durable intake/store/очереди и attribution остаются T-53; crash-safe business apply — T-79. |
| Account-scoped inventory | REQ-COMP-010; T-63 final-verification r5 | Потребление завершённого T-63 и проверка интеграции T-41. Повторять schema/backfill или объявлять T-63 незавершённой нельзя. |

Эти обязанности T-41 не являются новыми пробелами постановки r16: они уже конкретизированы.
Их отсутствие в runtime до начала реализации само по себе не блокирует планирование готовой постановки.

## Что исключено из T-41

- Отсутствующие в GetOrders локальные незавершённые заявки, domain predicate и targeted GetOrder:
  пользователь перенёс в T-51 R2/R3 (status r16 и уточнение proposal T-51 в session3).
  Нового блокирующего ребра T-51 → T-41 нет. T-41 уважает текущие success/incomplete/error/stale,
  но не обещает исправить известное ограничение domain source.
- Durable cursor/progress, продолжение истории после restart и полноценное доказательство pagination:
  T-82 по DEC-41-011. Не prerequisite T-41. Текущий запрос T-41 — фиксированное UTC окно
  [start pass −168ч, start pass], одинаковое на retry; это не обещание универсальной полноты истории.
- Broker/local net и watermark — T-73; durable placement unknown/safe retry — T-69;
  обязательное закрытие по deadline — T-48. Их результаты нельзя приписывать transport recovery.
- Новый raw ledger, отдельная raw queue/DB timeout policy — T-53; instrument units/metadata
  version/validation — T-62. T-41 сохраняет их границы при миграции adapters.

## Оставшееся замечание T41-R21 принадлежит T-41

**Описание и доказательство:** AC-SEC-003 r16 (строки 1504–1514) требует zero persistence delta для
partial/domain-inconsistent Trade. AC-COMP-011 (1451–1462) требует сохранить valid-account raw Trade
с missing/malformed numeric. AC-COMP-013 (1752–1762) прямо разрешает raw/diagnostic delta при запрете
business effects. Это противоречие между двумя собственными критериями T-41.

**Последствие:** transport adapter, следующий буквальному zero-persistence oracle, может отбросить
raw evidence; правильное сохранение raw, напротив, не проходит буквальный AC-SEC-003. Production-инцидент
не заявляется. Существующий код `ValidateTradeEvent → Gateway.IntakeLive` сохраняет отдельную raw
границу; весь SendTrade handler с последующим ApplyStored не является raw-only callback.

**Минимальное решение:** уточнить AC-SEC-003: запрет относится к business persistence, orders/positions,
financial effects, freshness/gates/readiness; допустимый raw envelope проходит T-53 по AC-COMP-011/013.
Account/identity guards сохранить. Плюс — устраняет противоречие без расширения scope;
минус — нужно явно назвать два вида effects; риск — слишком широкое исключение для чужого account.
Проверка: malformed numeric своего account сохраняется точно в raw, business delta нулевая;
чужой/недоказанный account не получает запись в чужом ledger.

**Полноценные варианты:** первый совпадает с минимальным. Второй — две группы fixtures внутри того же
AC-SEC-003: недопустимый envelope/account и допустимый raw с недопустимыми business числами.
Плюс второго — нагляднее oracle; минус — дублирует часть AC-COMP-011; риск — разъезд повторённых норм.
Новый intake/resolver и изменение T-53 не требуются.

**Рекомендация:** исправить AC-SEC-003 в актуальной session3 и независимо проверить только дельту.
Это собственная совместимость транспортной миграции T-41 с T-53, не присвоение реализации T-53.
Принятые product decisions и исключения T-51/T-82 не переоткрывать. В этой проверке нормативные
документы r16 и чужой verification не изменялись; новый runtime PASS не заявлен.

## Источники и проверки

- [Актуальный status](/Users/vdiditskiy/.o3-cli/o3_plugin_agent/codex/worktrees/69b7/finam-downloader/spec/t-41. price-stream-staleness-closing/status.md), [REQ r16](/Users/vdiditskiy/.o3-cli/o3_plugin_agent/codex/worktrees/69b7/finam-downloader/spec/t-41. price-stream-staleness-closing/requirements.md),
  [AC r16](/Users/vdiditskiy/.o3-cli/o3_plugin_agent/codex/worktrees/69b7/finam-downloader/spec/t-41. price-stream-staleness-closing/acceptance_criteria.md), [независимый SPEC-001](/Users/vdiditskiy/.o3-cli/o3_plugin_agent/codex/worktrees/69b7/finam-downloader/spec/t-41. price-stream-staleness-closing/verification.md),
  [handoff](/Users/vdiditskiy/.o3-cli/o3_plugin_agent/codex/worktrees/69b7/finam-downloader/spec/t-41. price-stream-staleness-closing/spec-review-handoff.md).
- T-51: `/Users/vdiditskiy/.o3-cli/o3_plugin_agent/codex/worktrees/69b7/finam-downloader/spec/t-41. price-stream-staleness-closing/../backlog/t-51. reconciliation-protections/proposal.md`, уточнение R2/R3.
- T-82 proposal, T-50 REQ r7 / CON r6, T-36 proposal R1 и текущий код 7a03 HEAD
  `0c0eec38e71ad09f9cbf9d2f1c614d37baf11a5f` прочитаны статически.
- Tests/build/race/БД/broker: NOT_RUN. Принадлежность scope подтверждена документами;
  фактическая реализация этих гарантий не проверялась тестами.

## Синхронизация связанных постановок — 2026-10-12

По запросу пользователя обновлены T-51 (принятый перенос R2/R3), T-82 (граница ограниченного
recovery), T-50 (coordinator/evidence vs runtime), T-53 (raw-only/lifecycle boundary), T-36
(freshness consumer vs policy) и upcoming backlog. Приоритеты сохранены; новые блокирующие
рёбра T-51/T-82/T-36 → T-41 не добавлены. Нормативная r16 T-41 и её открытый T41-R21 этим
документарным переносом не исправлялись и не получают PASS. Код и прежние verdicts не менялись.
