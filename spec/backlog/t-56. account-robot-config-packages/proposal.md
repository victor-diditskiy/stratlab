# Proposal: Пакеты конфигураций роботов по брокерским счетам (t-56)

Статус: BACKLOG / PROPOSAL.

## Что нужно сделать

Описывать состав роботов каждого брокерского счёта account-level manifest, а повторяющиеся параметры —
строго типизированными templates. Loader материализует для каждого instance полноценный `RobotConfig`,
валидирует пакет целиком и предоставляет отдельные операции plan/apply.

Manifest управляет конфигурацией и составом, но не является командой resurrect/start. Desired runtime
state принадлежит t-57 и меняется только явным control-plane действием.

## Целевой формат

```yaml
# config/accounts/1993176.yaml
account_id: "1993176"
robots:
  - name: futures-615-1050
    template: futures_universal_classic
    symbol: CRU6@RTSX
    strategy:
      entry: 615
      take_profit: 1050
```

```yaml
# config/robot_templates/futures_universal_classic.yaml
strategy_type: futures_universal_classic
exchange: finam
timeframe: M1
strategy:
  stop_loss: 605
```

Account-wide risk-policy (`max_leverage`, symbol limits, valuation/FX policy) не хранится в robot template:
она должна иметь единый versioned источник t-36.

## Актуальные архитектурные ограничения

- После t-63 ключ регистрации — `(account_id, name)` с составным UNIQUE; `name` в manifest и
  robots.name — одно и то же локальное имя. UUID `robots.id` сохраняет связи с историей;
  дополнительный независимый ключ регистрации не вводится.
- t-63 добавляет обязательный `robots.account_id` и account-scoped store/supervisor paths.
- БД остаётся runtime registry и историей. Отсутствие instance в одном чтении файлов не доказывает, что
  строку/историю нужно удалить.
- `stopped/error` — observed/legacy states, а не разрешение автоматически запустить робота.

## Требования

### R1. Account manifest и identity

- Один manifest описывает ровно один непустой `account_id` и список robot instances этого счёта.
- Instance использует обязательный локальный `name`; ключ передаётся двумя полями — account manifest
  и этим именем. Префикс не добавляется; подпись account_id:name служит только для отображения.
- Локальные имена уникальны внутри account package; одинаковые имена на разных счетах допустимы.
  Lookup/upsert используют оба поля и не выбирают/не обновляют чужую строку по одному name.
- Активный процесс читает только явно выбранный manifest своего `FINAM_ACCOUNT_ID`; path traversal и
  произвольное сканирование чужих пакетов исключены.
- Перестановка элементов YAML не меняет identity или materialized config.

### R2. Strict typed materialization

- Template не назначает account или robot identity; instance не может override эти поля скрытым merge.
- Схема merge документирована по типам: scalar replace, map по разрешённым ключам; неявный merge списков
  и произвольных JSON/YAML полей запрещён.
- Unknown fields, unknown template, type mismatch, duplicate name и несовместимая strategy version делают
  весь plan invalid до apply.
- Результат — обычный полностью валидированный `RobotConfig` с `Name` и `AccountID`; runtime не читает
  templates повторно.
- Эффективная конфигурация и её hash/schema version сохраняются в `robots.config` для аудита.

### R3. Plan/apply

- `plan` не меняет БД и показывает `add/change/remove/unchanged`, materialized diff, warnings и ошибки.
- `apply` принимает hash/version именно проверенного plan либо повторно валидирует snapshot, чтобы файлы
  не изменились между plan и commit.
- Все изменения одного account package применяются транзакционно либо с явно восстанавливаемым журналом.
- Повтор apply того же package version идемпотентен.
- Ошибка одного instance не оставляет частично применённый пакет.

### R4. Состав и lifecycle

- Add регистрирует/обновляет конфигурацию, но не устанавливает `desired=running` неявно.
- Change не сбрасывает ручной stop и не перезапускает runner без отдельной policy/operation t-55/t-57.
- Remove означает отсутствие в desired config set, но не удаляет `robots`, runs, positions, orders или
  reservations. Дальнейшая терминальная политика оформляется отдельно и требует достоверного полного plan.
- Изменение account при том же локальном name означает новую пару и новый UUID по t-63;
  история старой строки не переносится. Подтверждённое отсутствие старой identity в полном наборе
  её счёта обрабатывает [t-61](../t-61.%20missing-config-terminal-state/proposal.md): config_missing,
  отмена рестартов и остановка runner. Apply пакета B не получает права менять робота счёта A.
  По принятому D4 t-63 package apply не выполняет межсчётный перенос: при фактическом переносе
  оператор сначала останавливает старого робота и проверяет состояние, затем запускает нового.
- Временная ошибка чтения/парсинга файлов не трактуется как remove всех роботов.

### R5. Миграция legacy

- Конвертер старых `config/robot/*.yaml` строит manifest/templates и сравнивает materialized configs
  field-by-field с исходными.
- В переходный период форматы не смешиваются для одного account в одном apply.
- Legacy удаляется только после успешного dry-run, apply, rollback rehearsal и сохранения identity/hash.

## Проверки и критерий приёмки

- Пакет из 10 instances создаёт 10 configs с одним account и стабильными парами `(account_id, name)`.
- Процесс счёта A не читает, не планирует и не обновляет пакет B.
- Unknown override/type mismatch/duplicate local name внутри пакета/конфликт пары account/name
  отклоняют весь plan без side effects. Одинаковый local name в разных accounts не является конфликтом.
- Изменение template даёт детерминированный diff только его consumers.
- Файл меняется между plan/apply: stale plan отклоняется.
- Add/change/remove не меняют desired state и не запускают robot в обход Supervisor/t-57.
- Remove не удаляет историю и не освобождает reservations.
- Повтор apply одной версии является no-op.
- Конвертер сохраняет эффективные strategy config, symbol, exchange, timeframe, name и account.
- Конвертер переиспользует identity t-63: локальное имя одинаково в YAML и БД, UUID
  существующего робота сохраняется. Новый account создаёт другого робота, не меняя старую историю.

## Зависимости и границы

- Нужна [t-63 — account identity/scoping](../../t-63.%20account-identity-scoping/proposal.md); manifests не блокируют risk math t-36.
- t-57 владеет desired/observed state; t-55 может вызывать plan/apply и lifecycle operations раздельно.
- В задачу не входят risk-policy, формула капитала, автоматическое удаление/запуск роботов и multi-account
  runtime одного процесса.

## Сложность

Средняя: основной риск — не YAML, а сохранение identity, строгая типизация merge и безопасная семантика
plan/apply без неожиданных lifecycle side effects.
