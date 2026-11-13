# Статус sl-88

Статус: COMPLETE. Этап 06: ГОТОВО К ПРИЁМКЕ с принятым исключением E88-LINT.
Полный plan.yaml утверждён пользователем 2026-11-12 («да»); task-1.1…task-2.3 выполнены.
SPEC-002: ГОТОВО К ПЛАНИРОВАНИЮ; F-001–003 закрыты в постановке.
Все AC-001…009 подтверждены целевыми проверками. VAL-FINAL принят с исключением: полный lint остаётся FAIL на прежнем baseline; см. FV-001.
2026-11-13 пользователь поручил завершить задачу, закоммитить и слить в локальный master.
Это отдельное принятие FV-001 для SL-88 и разрешение локальной поставки; push не разрешён.

## Результат и технические уточнения

- ma_reversal/1 и daily_window/1 зарегистрированы через futuresSimpleLogic; состояния локальны
  запуску. futuresDealExecution применяет запросы исполнения и обновляет капитал. Полный Classic
  не копировался: executeClassicPrices используется прежним входом и адаптером.
- Канонический конфиг нормализуется без изменения исходного. GetConfig сохраняет прежний mutable
  указатель для scenario modifier; GenerateKey и fingerprint сами канонизируют snapshot.
- Политика/диапазон выбираются после ApplyConfig через отдельный pool. Стандартные cache API
  для других ТС не изменены. Для новых pools явно задан ASC, границы дополнительно фильтруются TS.
- Scenario принимает успешный результат настоящего executor при saving=false либо пустом ключе;
  nil result и отсутствие ожидаемого persisted execution остаются ошибками.
- Перенесённый Classic код больше не подавляет ошибку отсутствующего price_step через Wrap(nil).
  Валидные истории сохраняют поведение; ни ошибочные metadata, ни дефекты не являются oracle.
- Один старый тест scenario содержал абсолютный путь /home/claude/...; исправлен на относительный
  путь к тому же fixture. Проверяемые ожидания не изменены.
- Внутренние tasks редактировались связным пакетом: общий интерфейс требует обеих реализаций
  для компиляции. Сначала получен baseline, затем выполнены назначенные проверки обеих фаз.

## Evidence

Исходный HEAD d2a9717; master 3b792aa неизменён. Baseline с прежним WIP и проверенный текст:
/var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/sl88-implementation-bdksqdtq/baseline и /var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/sl88-implementation-bdksqdtq/evidence/checked-code.tar + manifest.json.
Логи перечислены ниже в /var/folders/tz/wqqn_xbj10j10rmspzv04ptw0000gn/T/sl88-implementation-bdksqdtq/evidence. Изменения CLI/cache SL-85 до baseline не считаются
результатом sl-88. Инструкции master и карта контрактов повторно сверены перед 06.

| ID | Проверки и результат |
|---|---|
| E88-BASE | До извлечения go test -mod=readonly ./internal/trading_system -run 'TestFutures(Simple|UniversalClassic)' -count=1 — PASS; lint 327 diagnostics сохранён отдельно, не PASS. Старые fixtures сохранены в baseline. |
| E88-TS | go test -mod=readonly -race ./internal/trading_system -run '^TestFutures|^TestComputeResultFingerprint|^TestAdaptMetricsConfig|^TestGetIdempotencyKey|^TestNewConfigGenerateKey|^TestMetricRateSurvives' -count=1 -json — 97 tests/subtests PASS, 0 SKIP. sl88-ts-final.jsonl. |
| E88-DAILY | go test -mod=readonly -race ./internal/trading_system -run '^TestFuturesSimpleDailyWindowFullExitsAndClock$' -count=1 -json — 1 PASS; добавленный после основной suite oracle TP/SL на полном окне и Location. sl88-daily-extra.jsonl. |
| E88-WIRING | go test -mod=readonly -race ./internal/price/cache ./internal/price/gluer ./internal/trading_system/indicators ./internal/scenario ./cmd/app/trading_system/futures/futures_simple -count=1 -json — 164 tests/subtests PASS, 0 SKIP. sl88-other-final.jsonl. |
| E88-SQL | В составе E88-TS TestFuturesSimpleVariantsPersistence и два subtest: реальный publisher, короткий ключ, оба варианта, чтение JSONB, смена скрытого от списка параметра/fingerprint, повтор, неизменность legacy row. Отдельная *_test БД на временном кластере 56388, создаваемая guarded testdb helper; PASS. |
| E88-CLI | Текущий binary go build -mod=readonly -o /tmp/sl88-cli ./cmd/app/trading_system/futures/futures_simple; два запуска -config: ma_reversal и daily_window. В каждом 1 сделка, капитал 117991.90, saving=false/false, PGOPTIONS default_transaction_read_only=on. Отдельная sl88_cli_test без таблиц публикации; PASS. Два *-cli.log. |
| E88-LINT | golangci-lint run --modules-download-mode=readonly --timeout=5m ./internal/trading_system/... ./internal/price/cache/... ./internal/scenario/... ./cmd/app/trading_system/futures/futures_simple/... — FAIL, 326 diagnostics против 327 исходных; новых по file/message нет. Устранён перенесённый ineffassign. sl88-lint-baseline.txt / sl88-lint-final.txt. |
| E88-DOC | git diff --check; YAML/examples; граф и ссылки, manifest — PASS. |

GOCACHE и GOLANGCI_LINT_CACHE — codex-* в TMPDIR. Initdb в sandbox получил отказ shmget;
временный кластер запущен штатной escalation и остановлен после проверок. Основная БД и broker
не использовались. Промежуточные FAIL fixture (нет securities/A, затем id) исправлены до E88-SQL;
первый прогон scenario suite обнаружил старый абсолютный путь, после исправления полный E88-WIRING PASS.
Go build завершился успешно с предупреждением о недоступной записи stat cache в GOMODCACHE;
binary фактически выполнен в E88-CLI.

## Покрытие

AC-001/002/004/009 — E88-TS, E88-WIRING; AC-003/007 — E88-SQL и canonical identity unit;
AC-005 — прежние Classic oracle, новый ручной oracle дневной сделки, E88-DAILY;
AC-006 — E88-CLI и настоящий scenario→TSExecutor в E88-WIRING;
AC-008 — неполный TP/SL tail при cap=len и cap>len, E88-TS; полный tail — E88-DAILY.
VAL-BASELINE/MA/IDENTITY/CLASSIC/CACHE/WIRING/PERSISTENCE PASS в своих областях.
VAL-FINAL: runtime/diff PASS, lint FAIL. FV-001 принят пользователем 2026-11-13, общий статус COMPLETE.

## Проверка после явного добавления logic_variant в idempotencyKey

E88-CONFIG-FOLLOWUP: оба YAML обновлены по просьбе пользователя. Три проверки
ConfigAndClone / VariantsCanonicalIdentity / VariantColdRangeAndExamples повторены:
go test -mod=readonly ./internal/trading_system -run
'^TestFuturesSimple(ConfigAndClone|VariantsCanonicalIdentity|VariantColdRangeAndExamples)$'
-count=1 -json — 3 PASS, 0 SKIP. YAML и git diff --check PASS.
Лог sl88-config-followup.jsonl и config-followup.tar/manifest сохранены рядом с E88 evidence.
По manifest изменились только два YAML; Go-код прежний, поэтому E88-LINT/TS/SQL/CLI актуальны
по смыслу: GenerateKey уже включал пару автоматически и пропускает её дубли в списке.
FV-001 закрыт принятым исключением от 2026-11-13; lint не переименован в PASS.
