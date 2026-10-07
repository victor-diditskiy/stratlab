# Runbook: контракт метрик отчётов

## Область и запреты

T-67 добавляет nullable canonical metrics, context/provenance и новую проекцию отчётов. Это руководство
описывает будущую операторскую процедуру; его выполнение и production rollout не входят в задачу.
Не применять миграции, normalization или cleanup к основной БД без отдельного управляемого rollout.
Для T-67 все проверки выполняются только на изолированных БД с суффиксом `_test`. Не запускать live
broker/robot.

## Подготовка и окно обслуживания

1. Зафиксировать точный release/schema revision и сделать проверенный backup с rehearsal восстановления
   в отдельную disposable БД. Убедиться, что rehearsal читает восстановленную копию независимо.
2. Запланировать окно без параллельных writers. Остановить report-producing processes и убедиться,
   что старые и новые writers одновременно не работают.
3. Проверить наличие обязательных migration files и доступность forward recovery. Не удалять старые
   отчёты и не переписывать исходные deal facts.
4. Проверить метрики и примеры до включения нового reader. В частности: fractions, explicit NULL/0,
   context version, provenance, ordinal и availability reasons.

## Порядок rollout

Рекомендуемый порядок управляемого развёртывания:

1. В maintenance window выполнить schema migrations `20261003000101_t67_metric_context_identity.sql`,
   `20261003000102_t67_report_fields.sql`, `20261003000103_t67_canonical_views.sql` штатным migration
   runner в согласованном порядке. Для каждой стадии проверить schema и rollback preconditions.
2. Развернуть writer, который создаёт execution identity и публикует execution, context, provenance,
   deals, general и capital report атомарно. Проверить один synthetic/test execution до открытия writers.
3. Развернуть API projection и фильтры. Canonical whitelist должен отвечать 400 для неизвестных metric
   keys; `payoff_ratio` и legacy `win_rate` обращаются к одной canonical метрике.
4. Перед legacy normalization определить field-specific manifest/evidence: writer, источник, версия
   формулы и единицы. Нормализовать только bounded batches через
   `LegacyNormalizer.NormalizeBatchWithContext`.
   Обычные API reads и новая запись не запускают normalization.
5. Развернуть frontend, который использует own-property semantics: canonical absent допускает alias;
   canonical NULL/zero имеет приоритет. Проверить production build и synthetic response.
6. Возобновить writers и наблюдать ошибки записи, unknown/provenance, batch cursor и API 4xx/5xx.
   При расхождении остановить rollout и собирать evidence; не исправлять историю вручную.

## Normalization: restart и повтор

Normalizer обрабатывает ограниченный размер batch внутри транзакции и блокирует выбранные строки.
Продолжение задаётся committed cursor; новый процесс создаёт новый normalizer и продолжает после
последнего committed cursor. Повтор уже обработанного batch идемпотентен. Ошибка расчёта/записи
откатывает batch целиком. Сохранять cursor и manifest вне процесса оператора; не поднимать limit
сверх настроенного max batch size. Не выполнять normalization на read path.

Без достаточного context, persisted facts, calendar, conversion manifest или исходного order значения
остаются unknown с причиной; оператор не выводит данные из величины числа и не заполняет NULL нулём.

## Откат и irreversible data

- До новых canonical writes и до normalization допустимый rollback выполняется только по проверенному
  backup и процедуре миграционного владельца.
- Down migrations t-67 имеют guards: они отказываются от удаления/потери identity, provenance,
  ordinal или новых facts при расхождении со snapshot. Не обходить guard и не редактировать migration.
- `math_expectation` удалён. Migration snapshot исключает это поле; восстановление старой колонки
  создаёт пустое/default значение и не восстанавливает прежние значения. Это необратимая потеря.
- После canonical writes/normalization не запускать DOWN автоматически. Остановить writers/readers и
  выбрать forward-fix либо восстановление проверенной копии с владельцем БД. Не смешивать старые и
  новые writers, не выполнять DML repair/backfill вручную.
- T-67 не предоставляет production operator command или разрешение на rollout. Команды миграции и
  живой normalization в рамках разработки не выполняются.

## Проверки после развёртывания

Сверить известные synthetic cases: `0.5 → 50%` один раз, `0 → 0%`, NULL → unknown, payoff alias,
bars как дробные trading days, money vs relative drawdown, context/version/provenance и отсутствие
`math_expectation`. Проверить выборки и distributions: unknown не входит, пустой набор имеет NULL
extrema. Сверить результаты API, CSV и frontend на одной identity. Хранить release/schema revision,
cursor и validation evidence в операторском журнале.
