# Критерии приёмки: Отчётные метрики (t-67)

Статус: ГОТОВО К ИСПОЛНЕНИЮ
Ревизия: 4
Основано на requirements revision: 3
Изменения ревизии: AC-ERR-004 уточнён, AC-DATA-007 добавлен по finding SCR-009; AC-CONF-003 добавлен по решению пользователя 2026-10-07 о обязательном GenerateKey у каждого поддерживаемого config.

## 1. Стратегия приёмки

Математика проверяется unit-сценариями с ручными oracle; SQL/NULL/precision/rollback — настоящим
PostgreSQL только *_test; API и frontend — contract/component без брокера. Одни fixtures должны
проходить через расчёт → сохранение → чтение → API → отображение: сопоставление независимых
несвязанных mock-значений не заменяет доказательство маппинга.
Все описанные проверки — будущая приёмка, не отчёт о выполненных тестах.

Числовой oracle: unit absolute tolerance 1e-12 для приведённых малых fixtures; после БД — не более
половины шага объявленного numeric scale; API равен прочитанному значению без дополнительного rounding.
Display проверяется точной строкой. NULL/0/counts/aliases/markers сравниваются точно.
Expected выводится из формул ниже, не из вызова production-функции в тесте.
Даты/ID/ordinals фиксированы, конкурентные пересечения управляются barriers, не sleep.

## 2. Матрица покрытия требований
| Requirement | Acceptance criteria | Роль и уровень |
|---|---|---|
| REQ-COMP-001 | AC-DATA-005, AC-COMP-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-COMP-002 | AC-COMP-002, AC-COMP-006 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-COMP-003 | AC-COMP-003 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-COMP-004 | AC-COMP-004, AC-DOC-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-COMP-005 | AC-COMP-002, AC-COMP-005, AC-COMP-006 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-CONC-001 | AC-CONC-001, AC-CONC-002 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-CONC-002 | AC-DATA-004, AC-CONC-003 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-CONF-001 | AC-HAPPY-003, AC-CONF-001, AC-CONF-002 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-CONF-002 | AC-CONF-002 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-CONF-003 | AC-CONF-003 | Генерация ключа, порядок вызова, nil params и отказ при отсутствии метода |
| REQ-DATA-001 | AC-DATA-001, AC-OBS-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-DATA-002 | AC-DATA-001, AC-DATA-007, AC-CONC-001, AC-CONC-002, AC-REC-001, AC-CONF-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-DATA-003 | AC-DATA-002, AC-CONC-001, AC-REC-001, AC-ERR-001, AC-ERR-002 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-DATA-004 | AC-DATA-003, AC-DATA-004 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-DATA-005 | AC-HAPPY-001, AC-DATA-003, AC-DATA-006, AC-REC-002 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-DATA-006 | AC-DATA-005, AC-COMP-001, AC-DOC-002 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-DOC-001 | AC-DOC-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-DOC-002 | AC-DOC-002 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-ERR-001 | AC-ERR-003, AC-CONF-001, AC-CONF-002 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-ERR-002 | AC-ERR-001, AC-ERR-002 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-ERR-003 | AC-DATA-004, AC-EDGE-005 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-ERR-004 | AC-ERR-004, AC-DATA-007 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-FUNC-001 | AC-HAPPY-002, AC-EDGE-005, AC-TIME-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-FUNC-002 | AC-HAPPY-002, AC-HAPPY-003, AC-EDGE-001, AC-EDGE-002, AC-EDGE-003, AC-EDGE-004 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-FUNC-003 | AC-HAPPY-002, AC-HAPPY-003, AC-EDGE-001, AC-EDGE-002, AC-EDGE-003, AC-EDGE-004 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-FUNC-004 | AC-HAPPY-002, AC-EDGE-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-FUNC-005 | AC-HAPPY-004 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-FUNC-006 | AC-HAPPY-004, AC-HAPPY-005, AC-EDGE-005, AC-TIME-002 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-FUNC-007 | AC-HAPPY-006, AC-EDGE-006 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-FUNC-008 | AC-HAPPY-006, AC-EDGE-001, AC-EDGE-006 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-FUNC-009 | AC-HAPPY-007, AC-EDGE-001, AC-EDGE-002, AC-EDGE-006, AC-EDGE-008, AC-ERR-003, AC-TIME-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-FUNC-010 | AC-HAPPY-008, AC-EDGE-007, AC-CONC-003 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-FUNC-011 | AC-HAPPY-008, AC-EDGE-007 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-FUNC-012 | AC-HAPPY-006, AC-HAPPY-009, AC-EDGE-006, AC-TIME-002 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-FUNC-013 | AC-HAPPY-010, AC-EDGE-001, AC-ERR-003 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-FUNC-014 | AC-HAPPY-001, AC-HAPPY-007, AC-COMP-004, AC-COMP-005 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-INV-001 | AC-HAPPY-001, AC-HAPPY-009, AC-COMP-004, AC-COMP-005 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-INV-002 | AC-HAPPY-002, AC-EDGE-001, AC-EDGE-003, AC-EDGE-004, AC-EDGE-005, AC-EDGE-006, AC-EDGE-007, AC-OBS-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-INV-003 | AC-HAPPY-001, AC-HAPPY-010, AC-CONC-002 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-INV-004 | AC-HAPPY-008, AC-DATA-002, AC-CONC-003 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-NFR-001 | AC-NFR-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-OBS-001 | AC-DATA-001, AC-OBS-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-REC-001 | AC-REC-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-REC-002 | AC-DATA-003, AC-REC-002, AC-NFR-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-SEC-001 | AC-SEC-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-STATE-001 | AC-DATA-003, AC-DATA-004, AC-REC-002 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-TIME-001 | AC-ERR-003, AC-TIME-001 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |
| REQ-TIME-002 | AC-HAPPY-005, AC-EDGE-001, AC-EDGE-002, AC-TIME-002 | Сценарии ниже: positive/boundary/error/recovery/compatibility; уровень указан у каждого AC |

## 3. Основные сценарии
### AC-HAPPY-001 — Сквозные fractions
Требования: `REQ-INV-001`, `REQ-INV-003`, `REQ-DATA-005`, `REQ-FUNC-014`
Уровень: component + store-integration

ДАНО StartCapital=100, одна закрытая сделка Profit=50, явный R=0, валидные from/to и полный календарь.
КОГДА сгенерирован, сохранён и заново прочитан отчёт с API.
ТОГДА результат ДОЛЖЕН удовлетворять: ProfitPercent и canonical execution profit_fraction равны 0.5; stored execution profit_rel=0.5; capital первого дня=150 и profit_percent=0.5. Исходные monetary Profit=50 сохраняются.
НЕ ДОЛЖЕН нарушаться запрет: API не содержит 50 в canonical поле и не выдаёт 0.005 после второго чтения.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-DATA-007 — Переиспользование snapshot входных executions
Требования: `REQ-ERR-004`, `REQ-DATA-002`
Уровень: component

ДАНО MultiStrategy config с двумя существующими input IDs. Preflight fake store возвращает две записи;
после завершения preflight его последующие ответы для этих IDs изменяются на nil/другие данные.
КОГДА TradingSystemExecutor продолжает запуск.
ТОГДА результат ДОЛЖЕН удовлетворять: вложенная MultiStrategy использует обе записи из preflight
snapshot; каждый ID прочитан ровно один раз; fingerprint/cache lookup и результат соответствуют
исходному набору IDs и данных.
НЕ ДОЛЖЕН нарушаться запрет: Нельзя повторно читать источник после начала операции и получить
расходящиеся данные, пропуск ID или частичный результат.

Оракул/evidence: fake store call counts, переданные source execution IDs/content и fingerprint
сопоставляются с неизменяемым preflight snapshot.

### AC-HAPPY-002 — Sharpe/Sortino на независимом ряде
Требования: `REQ-FUNC-001`, `REQ-FUNC-002`, `REQ-FUNC-003`, `REQ-FUNC-004`, `REQ-INV-002`
Уровень: unit

ДАНО E0=100; три последовательные trading dates с Profit [-10,0,18], R=0.
КОГДА рассчитываются метрики.
ТОГДА результат ДОЛЖЕН удовлетворять: r=[-0.1,0,0.2], mean=1/30, sampleSD=sqrt(7/300), Sharpe=sqrt(12), D=sqrt(1/300), Sortino=sqrt(84); semideviation=sqrt(17/2700), upside=0, deviation_stability=0, std_negative_dev=NULL.
НЕ ДОЛЖЕН нарушаться запрет: Первый убыток не пропускается; D не считается вокруг среднего отрицательных.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-HAPPY-003 — Effective annual rate
Требования: `REQ-FUNC-002`, `REQ-FUNC-003`, `REQ-CONF-001`
Уровень: unit

ДАНО Дневной ряд [-0.1,0,0.2]; R=(1.01^252)-1, конечный и >−1.
КОГДА рассчитываются риск-метрики.
ТОГДА результат ДОЛЖЕН удовлетворять: q=0.01, mean excess=7/300, SD=sqrt(7/300), D=sqrt(0.0122/3); Sharpe=sqrt(252)*(7/300)/sqrt(7/300), Sortino=sqrt(252)*(7/300)/sqrt(0.0122/3).
НЕ ДОЛЖЕН нарушаться запрет: R/365 и делитель downside=2 вместо N=3 не используются.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-HAPPY-004 — Разные денежный и относительный максимумы
Требования: `REQ-FUNC-005`, `REQ-FUNC-006`
Уровень: unit

ДАНО E0=100; E=[80,200,170]; T=365 суток, P=0.7; второй набор — все деньги умножены на 10.
КОГДА рассчитываются drawdown и Calmar.
ТОГДА результат ДОЛЖЕН удовлетворять: Денежный maxDD=30 на третьей дате, relative maxDD=0.2 на первой; annualReturn=0.7, Calmar=3.5; во втором наборе maxDD=300 и те же relative DD/Calmar.
НЕ ДОЛЖЕН нарушаться запрет: Не выдаётся relative 30/200=0.15 и Calmar 0.7/30.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-HAPPY-005 — Compounding и точный период
Требования: `REQ-FUNC-006`, `REQ-TIME-002`
Уровень: unit

ДАНО P=0.5, T=182.5 суток; отдельно точная длительность 30 суток.
КОГДА вычисляется доходность.
ТОГДА результат ДОЛЖЕН удовлетворять: Annual=(1.5^2)-1=1.25 в первом случае; monthly=0.5 во втором; длина интервала берётся с половиной суток.
НЕ ДОЛЖЕН нарушаться запрет: Длительность не округляется до 182/183 и проценты не умножаются на 100 в расчёте.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-HAPPY-006 — Break-even и payoff
Требования: `REQ-FUNC-007`, `REQ-FUNC-008`, `REQ-FUNC-012`
Уровень: unit

ДАНО Закрытые Profit [20,40,-10,0]; все факты finite, StartCapital>0.
КОГДА строится general report.
ТОГДА результат ДОЛЖЕН удовлетворять: deal_count=4, win_count=2, lose_count=1, break_even_count=1; доли 0.5/0.25/0.25; avg_win=30, avg_loss=-10, payoff_ratio=3, profit_factor=6, win_loss_ratio=2, max_win_to_avg_win=4/3.
НЕ ДОЛЖЕН нарушаться запрет: Нулевая сделка не теряется и не включается в wins; payoff не равен win_percent.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-HAPPY-007 — Полный набор bars
Требования: `REQ-FUNC-009`, `REQ-FUNC-014`
Уровень: unit + contract

ДАНО Полный календарь 2024-01-01,02,05; сделки win с In/Out=01/01 и loss с In/Out=02/05.
КОГДА генерируется и сериализуется general report.
ТОГДА результат ДОЛЖЕН удовлетворять: bars сделок=[1,2]; avg_bars=median_bars=1.5, min=1, max=2, avg_win=1, avg_loss=2; шесть разных API ключей.
НЕ ДОЛЖЕН нарушаться запрет: Дробные средние не округляются до int, avg_bars не исчезает из-за дублированного тега.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-HAPPY-008 — Худшая серия отличается от самой длинной
Требования: `REQ-FUNC-010`, `REQ-FUNC-011`, `REQ-INV-004`
Уровень: unit

ДАНО По OutDate/ordinal Profit=[-1,-1,-1,10,-8,20,0,-2]; total_profit=17.
КОГДА вычисляются series-метрики.
ТОГДА результат ДОЛЖЕН удовлетворять: max_consecutive_losses=3, худший денежный убыток серии=8, drag=8/17; нулевая сделка прерывает серии.
НЕ ДОЛЖЕН нарушаться запрет: Числитель не равен 3×средний убыток всех loss; исходный массив экономических фактов/ordinals не меняется.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-HAPPY-009 — Остальные поля и период просадки
Требования: `REQ-FUNC-012`, `REQ-INV-001`
Уровень: unit

ДАНО Фиксированный полный набор сделок с заданными commission/slippage/MFE/MAE и equity E0=100 на t0, [90,100,90,100] через сутки.
КОГДА формируется general report.
ТОГДА результат ДОЛЖЕН удовлетворять: Каждая сумма и среднее совпадает с ручной таблицей по §7.1 requirements; fixedDD — максимальный -Profit одной сделки; первый из равных drawdown periods выбран, start=t0/end=t2/days=2, восстановление при равенстве peak.
НЕ ДОЛЖЕН нарушаться запрет: FixedDD не подменяется equity DD; даты/деньги не становятся процентами.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-HAPPY-010 — Единый context во всех генераторах
Требования: `REQ-FUNC-013`, `REQ-INV-003`
Уровень: component

ДАНО Одинаковый полный metric context и один набор сделок переданы individual, batch, save и CSV путям.
КОГДА генерируются представления.
ТОГДА результат ДОЛЖЕН удовлетворять: Все определённые числовые метрики совпадают до display rounding; provenance содержит один effective R/version.
НЕ ДОЛЖЕН нарушаться запрет: Batch не использует неявный капитал=0 или R=0.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.


## 4. Состояния и переходы
Классификация known/unknown/canonical покрывается AC-DATA-003/004 и AC-REC-002.
Новая live state machine отсутствует.

## 5. Данные и persistence
### AC-DATA-001 — Context независимо от GenerateKey
Требования: `REQ-DATA-001`, `REQ-DATA-002`, `REQ-OBS-001`
Уровень: component + store-integration

ДАНО Конфиг с R=0, current version, периодом/капиталом/календарём; GenerateKey вернул ключ и nil params; save deals включён.
КОГДА выполняется сохранение.
ТОГДА результат ДОЛЖЕН удовлетворять: После нового соединения видны effective R=0, version, воспроизводимый context, исходные ordinals; параметры не зависят от списка полей ключа.
НЕ ДОЛЖЕН нарушаться запрет: Отсутствующий map не теряет метаданные; nil rate не выдается за 0.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-DATA-002 — Атомарный успешный результат
Требования: `REQ-DATA-003`, `REQ-INV-004`
Уровень: store-integration

ДАНО Новый result identity, исходные сделки и три связанные группы данных execution/context/deals/reports.
КОГДА операция завершается commit.
ТОГДА результат ДОЛЖЕН удовлетворять: Все связанные факты видны независимому reader и имеют одну version/context; до commit читатель не видит новый результат.
НЕ ДОЛЖЕН нарушаться запрет: Не появляется current marker при legacy values; экономические поля сделок не меняются.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-DATA-003 — Доказательная legacy conversion
Требования: `REQ-STATE-001`, `REQ-DATA-004`, `REQ-DATA-005`, `REQ-REC-002`
Уровень: store-integration

ДАНО Fixture содержит явно атрибутированный legacy writer points с execution profit=50, capital profit=50 и исходный provenance; отдельную current строку 0.5.
КОГДА запускается normalization.
ТОГДА результат ДОЛЖЕН удовлетворять: Legacy становится canonical 0.5 с источником conversion; current остаётся 0.5; повтор даёт те же значения и markers.
НЕ ДОЛЖЕН нарушаться запрет: Нельзя вторично делить current на 100 или доказать writer лишь датой строки.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-DATA-004 — Unknown и достаточный пересчёт
Требования: `REQ-STATE-001`, `REQ-DATA-004`, `REQ-CONC-002`, `REQ-ERR-003`
Уровень: component + store-integration

ДАНО Независимые legacy строки: (a) raw 0.5 без evidence; (b) raw 50 без evidence; (c) полный набор сделок/капитала/календаря/rate/ordinals; (d) факты без rate или tie ordinals.
КОГДА нормализуются метрики.
ТОГДА результат ДОЛЖЕН удовлетворять: (a/b) canonical percentages=NULL при сохранённом raw; (c) формулы пересчитаны из фактов; (d) независимые суммы доступны, risk без rate и series с неизвестными ties=NULL с причинами.
НЕ ДОЛЖЕН нарушаться запрет: Нельзя угадать единицы по величине или приписать всем historical R=0.15.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-DATA-005 — Schema transition и DOWN
Требования: `REQ-DATA-006`, `REQ-COMP-001`
Уровень: store-integration

ДАНО Чистая *_test схема до t-67; заполненные win_rate/math_expectation и legacy/current fixtures.
КОГДА исполняются forward и предусмотренная обратная последовательность миграций.
ТОГДА результат ДОЛЖЕН удовлетворять: После UP есть payoff_ratio с прежним value, nullable поля, bars/break-even/context, math_expectation отсутствует; после разрешённого DOWN math_expectation восстановлен только с default, не прежним value; несовместимый DOWN отказывает до изменений.
НЕ ДОЛЖЕН нарушаться запрет: Исторические migrations не переписываются; unknown/provenance не теряются молча.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-DATA-006 — Точность fractional persistence
Требования: `REQ-DATA-005`
Уровень: store-integration

ДАНО Execution legacy points=0.01 с доказанным origin и новый fraction=0.0001.
КОГДА значения сохраняются и читаются повторно.
ТОГДА результат ДОЛЖЕН удовлетворять: Оба canonical=0.0001; ошибка не больше половины объявленного storage шага, scale не ниже 4.
НЕ ДОЛЖЕН нарушаться запрет: Недопустимо сохранить fraction как 0.00.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.


## 6. Граничные случаи
### AC-EDGE-001 — Пустой набор наблюдений
Требования: `REQ-INV-002`, `REQ-FUNC-002`, `REQ-FUNC-003`, `REQ-FUNC-004`, `REQ-FUNC-008`, `REQ-FUNC-009`, `REQ-FUNC-013`, `REQ-TIME-002`
Уровень: unit

ДАНО Валидный context с подтверждённо пустым календарём и без сделок, N=0.
КОГДА создаётся отчёт.
ТОГДА результат ДОЛЖЕН удовлетворять: Суммы/counts=0; доли категорий, means, bars, deviations и risk ratios=NULL; нет NaN/Inf.
НЕ ДОЛЖЕН нарушаться запрет: Empty-set means не выдаются как измеренный 0.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-EDGE-002 — Одно наблюдение и один bar
Требования: `REQ-FUNC-002`, `REQ-FUNC-003`, `REQ-FUNC-009`, `REQ-TIME-002`
Уровень: unit

ДАНО E0=100, один торговый день и loss -10 с InDate=OutDate в этот день, R=0.
КОГДА создаётся отчёт.
ТОГДА результат ДОЛЖЕН удовлетворять: N=1, Sharpe=NULL, D=0.1, Sortino=-sqrt(252); все применимые bars=1, avg_win_bars=NULL.
НЕ ДОЛЖЕН нарушаться запрет: Общий guard N<2 не обнуляет Sortino/bars.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-EDGE-003 — Постоянные отрицательные доходности
Требования: `REQ-FUNC-002`, `REQ-FUNC-003`, `REQ-INV-002`
Уровень: unit

ДАНО Два наблюдения r=[-0.1,-0.1], R=0.
КОГДА считаются ratios.
ТОГДА результат ДОЛЖЕН удовлетворять: Sharpe=NULL при SD=0, D=0.1, Sortino=-sqrt(252).
НЕ ДОЛЖЕН нарушаться запрет: Downside не считается вокруг meanNeg и не становится 0.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-EDGE-004 — Нет downside и определённый ноль
Требования: `REQ-FUNC-002`, `REQ-FUNC-003`, `REQ-INV-002`
Уровень: unit

ДАНО Ряды [0.1,0.2] и [-0.1,0.1], R=0, по отдельности.
КОГДА рассчитываются ratios.
ТОГДА результат ДОЛЖЕН удовлетворять: Первый: D=0, Sortino=NULL; второй: ненулевой SD/D, Sharpe=0 и Sortino=0.
НЕ ДОЛЖЕН нарушаться запрет: NULL не заменяется 0, а действительный ноль не теряется.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-EDGE-005 — Неположительный equity
Требования: `REQ-FUNC-001`, `REQ-FUNC-006`, `REQ-INV-002`, `REQ-ERR-003`
Уровень: unit

ДАНО E0=100, затем E=0, затем E=10; отдельный исход с конечным E=-10; контекст исходно валиден.
КОГДА вычисляются метрики.
ТОГДА результат ДОЛЖЕН удовлетворять: Риск-ряд с неположительным предыдущим equity недоступен целиком; sums/counts остаются; при конечном P<-1 CAGR/Calmar=NULL, при P=-1 и T>0 CAGR=-1.
НЕ ДОЛЖЕН нарушаться запрет: Нельзя пропустить недопустимый интервал и выдать ratio по остатку.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-EDGE-006 — Пустые подвыборки и знаменатели
Требования: `REQ-FUNC-007`, `REQ-FUNC-008`, `REQ-FUNC-009`, `REQ-FUNC-012`, `REQ-INV-002`
Уровень: unit

ДАНО Отдельные наборы all-win, all-loss, all-zero и empty; полный календарь и valid context.
КОГДА считается general report.
ТОГДА результат ДОЛЖЕН удовлетворять: Means пустых категорий/bars=NULL; нулевые denominators profit_factor/recovery/fixed_recovery/payoff/win_loss/max_win_to_avg_win/deviation_stability дают NULL; nonempty counts/доли соответствуют §7.1.
НЕ ДОЛЖЕН нарушаться запрет: Legacy условный win_loss_ratio=win_count при отсутствии losses запрещён.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-EDGE-007 — Drag: нулевая и отрицательная прибыль
Требования: `REQ-FUNC-010`, `REQ-FUNC-011`, `REQ-INV-002`
Уровень: unit

ДАНО Последовательности [-10,10], [-10,5], [10,0,5], [-20,21] с известными ordinals.
КОГДА рассчитывается drag.
ТОГДА результат ДОЛЖЕН удовлетворять: Соответственно NULL, NULL, 0, 20; последний отображается как 2000%.
НЕ ДОЛЖЕН нарушаться запрет: Отрицательный sentinel, деление на abs(netProfit) и ограничение результата единицей запрещены.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-EDGE-008 — Пустая категория bars и чётная медиана
Требования: `REQ-FUNC-009`
Уровень: unit

ДАНО Две winning сделки с bars 1 и 4, losers отсутствуют; календарь полный.
КОГДА строятся bars-агрегаты.
ТОГДА результат ДОЛЖЕН удовлетворять: avg=median=2.5, min=1, max=4, avg_win=2.5, avg_loss=NULL.
НЕ ДОЛЖЕН нарушаться запрет: NULL не превращается в 0, median не выбирает только нижний элемент.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.


## 7. Конкурентность и isolation
### AC-CONC-001 — Одновременные повторы identity
Требования: `REQ-CONC-001`, `REQ-DATA-002`, `REQ-DATA-003`
Уровень: store-integration

ДАНО Два workers с одним полным result identity и одинаковыми facts; barrier перед публикацией.
КОГДА workers конкурентно сохраняют результат.
ТОГДА результат ДОЛЖЕН удовлетворять: После обоих исходов виден ровно один согласованный набор; повтор получает его либо диагностируемый contention с последующим чтением, без второго набора.
НЕ ДОЛЖЕН нарушаться запрет: Race не должен оставлять смешанные reports/context или два execution.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-CONC-002 — Изоляция двух contexts
Требования: `REQ-CONC-001`, `REQ-DATA-002`, `REQ-INV-003`
Уровень: component + store-integration

ДАНО Один пользовательский ключ, разные R (0/0.15) либо versions; отдельные execution contexts.
КОГДА запуски пересекаются.
ТОГДА результат ДОЛЖЕН удовлетворять: Результаты имеют разные полные identities и верные R/version каждого; чтение своего identity возвращает свои метрики.
НЕ ДОЛЖЕН нарушаться запрет: Rate/version другого прогона не заимствуются, старый cache hit не считается новым результатом.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-CONC-003 — Равные OutDate и SQL-перестановка
Требования: `REQ-CONC-002`, `REQ-FUNC-010`, `REQ-INV-004`
Уровень: component + store-integration

ДАНО У всех одинаковый OutDate; ordinals 0/1/2 с Profit [-10,20,-5], total=5; reader возвращает обратный порядок.
КОГДА пересчитываются серии после чтения.
ТОГДА результат ДОЛЖЕН удовлетворять: Оба расчёта дают longestLoss=1, worstLoss=10, drag=2; денежные facts/ordinals неизменны.
НЕ ДОЛЖЕН нарушаться запрет: Нельзя случайно объединить -10 и -5 в одну серию из-за порядка чтения.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.


## 8. Restart, recovery и replay
### AC-REC-001 — Restart по обе стороны commit
Требования: `REQ-REC-001`, `REQ-DATA-002`, `REQ-DATA-003`
Уровень: store-integration

ДАНО По отдельности: остановка до commit; commit завершён, но подтверждение caller потеряно.
КОГДА новый процесс повторяет полный identity.
ТОГДА результат ДОЛЖЕН удовлетворять: Первый случай публикует один новый результат; второй возвращает уже опубликованный; в обоих ровно один набор и сохранённые R/version/ordinals.
НЕ ДОЛЖЕН нарушаться запрет: Потеря ответа не создаёт двойной result и не выбирает отчёт с иной rate.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-REC-002 — Прерванная normalization
Требования: `REQ-REC-002`, `REQ-STATE-001`, `REQ-DATA-005`
Уровень: store-integration

ДАНО Две порции legacy: первая закоммичена, обработка второй прервана до commit.
КОГДА нормализация возобновляется.
ТОГДА результат ДОЛЖЕН удовлетворять: Первая порция остаётся byte/value-equivalent canonical, вторая обрабатывается один раз; необработанная unknown не маркируется current заранее.
НЕ ДОЛЖЕН нарушаться запрет: Повторного деления на 100 и ложной отметки завершения нет.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.


## 9. Ошибки, retry, cancellation и escalation
### AC-ERR-001 — Сбой записи зависимого отчёта
Требования: `REQ-ERR-002`, `REQ-DATA-003`
Уровень: store-integration

ДАНО Новый identity; injected persistence error после записи execution и до завершения reports.
КОГДА операция возвращается с ошибкой.
ТОГДА результат ДОЛЖЕН удовлетворять: Независимый reader не видит ни одной части нового result; существующие executions не изменены, caller видит причину.
НЕ ДОЛЖЕН нарушаться запрет: Одного error assertion без DB rollback oracle недостаточно.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-ERR-002 — Cancellation до commit
Требования: `REQ-ERR-002`, `REQ-DATA-003`
Уровень: component + store-integration

ДАНО Контекст отменяется через barrier после начала записи, до commit.
КОГДА операция обрабатывает cancellation.
ТОГДА результат ДОЛЖЕН удовлетворять: Операция завершается отменой, новых persistent частей нет, нет автоматического повторного запуска ТС.
НЕ ДОЛЖЕН нарушаться запрет: Отмена не регистрируется как успешный result/cache hit.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-ERR-003 — Недоступный необходимый календарь
Требования: `REQ-ERR-001`, `REQ-FUNC-009`, `REQ-FUNC-013`, `REQ-TIME-001`
Уровень: component

ДАНО Сделки требуют holding/daily calendar; источник вернул ошибку/явную неполноту; batch context имеет ту же проблему.
КОГДА вызван новый отчёт.
ТОГДА результат ДОЛЖЕН удовлетворять: Операция отказывает без публикации новых метрик; причина calendar различима caller.
НЕ ДОЛЖЕН нарушаться запрет: Fallback по одним OutDate не выдаётся как полный дневной ряд и bars=0.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-ERR-004 — Отсутствующий execution ID в MultiStrategy
Требования: `REQ-ERR-004`, `REQ-DATA-002`, `REQ-DATA-003`
Уровень: component

ДАНО Вызов через TradingSystemExecutor, MultiStrategy config с двумя input IDs: первый существует и
имеет данные, второй отсутствует; для пользовательского ключа также доступен прежний cache result.
Fake execution store, fake вложенный TS/store учитывают вызовы и записи.
КОГДА запускается MultiStrategy.
ТОГДА результат ДОЛЖЕН удовлетворять: возвращена ошибка с отсутствующим ID; все input IDs проверены
до cache lookup и до вложенного Execute; сделки/execution/reports не записаны и прежний cache hit
не возвращён.
НЕ ДОЛЖЕН нарушаться запрет: Нельзя выполнить первый источник и только затем обнаружить второй
отсутствующий ID; нельзя вернуть успешный частичный набор.

Оракул/evidence: exact call order, error identity, invocation counters и отсутствие публикации; общие требования
к cancellation/rollback см. AC-ERR-001/002.


## 10. Конфигурация и время
### AC-CONF-001 — Missing/invalid rate у каждого config type
Требования: `REQ-CONF-001`, `REQ-ERR-001`, `REQ-DATA-002`
Уровень: component

ДАНО Для каждого поддерживаемого config type по очереди missing/null, NaN, ±Inf, -1 и меньше -1; fake TS фиксирует вызовы.
КОГДА запрошен execution.
ТОГДА результат ДОЛЖЕН удовлетворять: Ошибка до вызова TS и создания execution; старый ключ с cache entry не обходится без валидации.
НЕ ДОЛЖЕН нарушаться запрет: Не подставляются 0/0.15 и не возвращается IsSkipped=true как успех.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-CONF-002 — Допустимая rate и остальные bounds
Требования: `REQ-CONF-001`, `REQ-CONF-002`, `REQ-ERR-001`
Уровень: component

ДАНО Таблица valid R=0,-0.5,0.15 и invalid capital 0/<0/nonfinite, from=to/from>to, invalid OutDate<InDate/nonfinite deal facts.
КОГДА запрошен расчёт.
ТОГДА результат ДОЛЖЕН удовлетворять: Valid rate сохраняется точно; invalid context/facts завершаются без публикации; InPrice=0 даёт недоступный display percent, без Inf.
НЕ ДОЛЖЕН нарушаться запрет: Явный 0 не считается missing, а invalid facts не попадают в новый результат.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-CONF-003 — Обязательный вызов GenerateKey
Требования: `REQ-CONF-003`, `REQ-DATA-001`, `REQ-DATA-002`
Уровень: component

ДАНО Поддерживаемый config с корректным metric context; `GenerateKey` возвращает пользовательский ключ и nil params.
КОГДА executor обрабатывает запрос.
ТОГДА результат ДОЛЖЕН удовлетворять: `GenerateKey` вызван ровно один раз до cache lookup и до TS; пользовательский ключ не изменён; даже при nil params executor передаёт дальше параметры с effective rate и contract version. Отдельное сохранение context/version проверяется AC-DATA-001.
НЕ ДОЛЖЕН нарушаться запрет: Отсутствие `GenerateKey` или ошибка генератора не обходятся; cache hit/TS вызов/создание execution до ошибки отсутствуют.

Оракул/evidence: последовательность вызовов, exact key, параметры после nil map и counters cache/TS; общие требования к ошибкам см. AC-ERR-001/003.

### AC-TIME-001 — UTC и inclusive торговые даты
Требования: `REQ-TIME-001`, `REQ-FUNC-001`, `REQ-FUNC-009`
Уровень: unit

ДАНО Те же instants заданы offsets +03/UTC; календарь содержит дубликаты, gap неторгового дня, даты ровно from/to и InDate/OutDate.
КОГДА строятся daily curve и bars при разных timezone хоста.
ТОГДА результат ДОЛЖЕН удовлетворять: Уникальные UTC дни и inclusive boundaries дают те же counts/returns; не добавляются выходные наблюдения; календарь bars покрывает дату входа раньше report from.
НЕ ДОЛЖЕН нарушаться запрет: Порядок/дубликаты/offset не меняют annual sample count.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-TIME-002 — Точные временные границы
Требования: `REQ-TIME-002`, `REQ-FUNC-006`, `REQ-FUNC-012`
Уровень: unit

ДАНО Интервалы по 365 суток и 365 суток +12 часов; P=0.5; незавершённая просадка до последней даты.
КОГДА рассчитывается annual return и DD duration.
ТОГДА результат ДОЛЖЕН удовлетворять: Первый annual=0.5; второй=1.5^(365/365.5)-1; duration заканчивается последней доступной датой и использует выбранный UTC календарь.
НЕ ДОЛЖЕН нарушаться запрет: Нет округления периода annualization или фиктивного восстановления.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.


## 11. Наблюдаемость
### AC-OBS-001 — Metadata и причины NULL
Требования: `REQ-OBS-001`, `REQ-DATA-001`, `REQ-INV-002`
Уровень: contract + component

ДАНО Current report с denominator=0 и legacy с отсутствующей rate/ordinal.
КОГДА API и экран execution отображают контекст.
ТОГДА результат ДОЛЖЕН удовлетворять: Видны version/effective R либо unknown; причины mathematical undefined и missing provenance различимы; null marker не выглядит как 0%.
НЕ ДОЛЖЕН нарушаться запрет: Не показывается guessed rate=15%.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.


## 12. Совместимость и consumers
### AC-COMP-001 — Aliases и удалённый фильтр
Требования: `REQ-COMP-001`, `REQ-DATA-006`
Уровень: contract

ДАНО Canonical payoff=3, execution fraction=0.5; отдельно NULL; запросы legacy win_rate и math_expectation.
КОГДА API сериализует/принимает фильтр.
ТОГДА результат ДОЛЖЕН удовлетворять: payoff_ratio=win_rate=3, profit_fraction=0.5, profit_rel=50; NULL aliases остаются NULL; win_rate filter/distribution равнозначен payoff_ratio; math_expectation отклонён явно.
НЕ ДОЛЖЕН нарушаться запрет: Alias не выбирает отдельную legacy SQL column.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-COMP-002 — Fallback различает отсутствие/NULL/0
Требования: `REQ-COMP-002`, `REQ-COMP-005`
Уровень: component

ДАНО Payloads: canonical 0.5 + alias50; canonical0 + alias50; canonicalNULL + alias50; только alias50; аналогично payoff.
КОГДА frontend отображает таблицу/модалку.
ТОГДА результат ДОЛЖЕН удовлетворять: Execution: 50.00%, 0.00%, «—», 50.00%; payoff использует canonical при наличии и коэффициент alias лишь при отсутствии.
НЕ ДОЛЖЕН нарушаться запрет: NULL/0 не заменяются alias через truthy/nullish fallback; 5000% не возникает.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-COMP-003 — Числовая аналитика без unknown
Требования: `REQ-COMP-003`
Уровень: store-integration + component

ДАНО Metric rows canonical=[0,0.5,NULL], raw unknown имеет число100; отдельно выборка только NULL.
КОГДА запрошены numeric filter, distribution и frontend aggregation.
ТОГДА результат ДОЛЖЕН удовлетворять: Известная выборка count=2,min=0,max=0.5; NULL не проходит gte=0; percentiles вычислены только по двум известным значениям; empty count=0 и все extrema/percentiles=NULL.
НЕ ДОЛЖЕН нарушаться запрет: Unknown не становится нулём/100 в сортировке, сравнении или кубе.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-COMP-004 — Все API surfaces одного result
Требования: `REQ-COMP-004`, `REQ-FUNC-014`, `REQ-INV-001`
Уровень: contract + store-integration

ДАНО Один persisted current fixture и один unknown legacy fixture.
КОГДА читаются general v1/v2, report detail/raw, execution enrichment и доступные analytics endpoints.
ТОГДА результат ДОЛЖЕН удовлетворять: Каждый surface соблюдает units/version/nullability requirements и отдаёт одинаковые canonical метрики, включая bars/break-even/drag.
НЕ ДОЛЖЕН нарушаться запрет: JSONB/detail не обходят normalization; отсутствие module в checkout не считается SKIP-покрытием UI.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-COMP-005 — CSV и daily excursions
Требования: `REQ-FUNC-014`, `REQ-COMP-005`, `REQ-INV-001`
Уровень: unit + component

ДАНО Fraction=0.5, ratio=3, bars=1.5, money=50, NULL; DailyMFE money=5 при InPrice=100.
КОГДА генерируются individual/batch/deal CSV и UI.
ТОГДА результат ДОЛЖЕН удовлетворять: CSV fraction '+50,000%', daily MFE '+5,000%', NULL 'N/A'; UI 50.00%, ratio без %, bars в торговых днях, money с денежной подписью; все поля матрицы имеют строку/отображение.
НЕ ДОЛЖЕН нарушаться запрет: Ни 0.500%, ни 500%, ни денежная DD×100% не выдаются.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-COMP-006 — Сохранённые предпочтения
Требования: `REQ-COMP-002`, `REQ-COMP-005`
Уровень: component

ДАНО localStorage/URL содержит win_rate как выбранную метрику и независимые пользовательские настройки.
КОГДА frontend загружает настройки после перехода.
ТОГДА результат ДОЛЖЕН удовлетворять: Выбран payoff_ratio с прежним смыслом, подпись сообщает отношение среднего выигрыша к среднему убытку; остальные настройки сохранены.
НЕ ДОЛЖЕН нарушаться запрет: Пользовательская конфигурация не очищается целиком и не выбирает win_percent.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.


## 13. Security, trust boundaries и account isolation
### AC-SEC-001 — Безопасная среда проверки
Требования: `REQ-SEC-001`
Уровень: static + unit

ДАНО DB helper получает пустой адрес либо имя shares_analyzer/без _test, offline fixtures синтетические.
КОГДА инициализируется DB validation.
ТОГДА результат ДОЛЖЕН удовлетворять: Пустой адрес даёт явный SKIP, запрещённый — отказ до подключения; scripts/tests не запускают broker/production SQL; секретов в fixtures/output нет.
НЕ ДОЛЖЕН нарушаться запрет: SKIP не объявляется PASS и data DB не очищается.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.


## 14. Performance, backpressure и ресурсы
### AC-NFR-001 — Bounded normalization и чистое чтение
Требования: `REQ-NFR-001`, `REQ-REC-002`
Уровень: component

ДАНО Несколько порций legacy, задан положительный batch limit B; fake sources считают загрузки.
КОГДА читается API и отдельно запускается одна порция normalization.
ТОГДА результат ДОЛЖЕН удовлетворять: API не вызывает календарный/network/recompute source; normalization обрабатывает не более B executions и возвращает continuation с возможностью остановки.
НЕ ДОЛЖЕН нарушаться запрет: Нет загрузки всей истории для одной страницы и роста глобального state между batches.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.


## 15. Документация и эксплуатация
### AC-DOC-001 — Полнота описания полей и examples
Требования: `REQ-DOC-001`, `REQ-COMP-004`
Уровень: static

ДАНО Матрица requirements §7.1 и список API/CSV/UI consumers.
КОГДА проверяется документация.
ТОГДА результат ДОЛЖЕН удовлетворять: Каждое поле имеет unit/formula/nullability/legacy policy и consumers; examples fraction0.5/alias50, effective rate, bars/neutral/drag согласованы; realised equity указана.
НЕ ДОЛЖЕН нарушаться запрет: Старое слово win_rate не описывается как частота побед; default15% не обещается.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.

### AC-DOC-002 — Rollout, DOWN и knowledge
Требования: `REQ-DOC-002`, `REQ-DATA-006`
Уровень: static

ДАНО Runbook и knowledge impact record.
КОГДА проверяется readiness поставки.
ТОГДА результат ДОЛЖЕН удовлетворять: Есть остановка old writers, schema→writer/API→frontend order, classification/restart normalization, запрет production execution в t-67 и описанная потеря math_expectation; affected existing skills перечислены для post-implementation flow.
НЕ ДОЛЖЕН нарушаться запрет: Нельзя утверждать, что migrations/knowledge update уже выполнены только по наличию документа.

Оракул/evidence: точные значения и наблюдаемые эффекты выше; общие tolerance/детерминизм — §1.


## 16. Требования к тестовой среде и безопасности

Core/testing — нормативный базис; internal/testdb.URL(t) обязателен. Отсутствующая test DB означает
NOT_RUN/SKIP, не PASS. Credentials/production dumps запрещены. Новые DB fixtures изолируются по
execution ID; cleanup ограничен ими. Брокерские конструкторы/запуски команд торговли не используются.
Component API допускает in-process handler и httptest без реального listener/sleep.
Миграции проверяются в выделенной *_test БД; повторное использование рабочей схемы запрещено.

## 17. Deferred scope и ограничения проверки

Production rollout и аудит реальных legacy данных — оператор, не автоматическая проверка t-67.
Synthetic fixtures доказывают алгоритм классификации, но не происхождение произвольной production-строки.
Bars/neutral/drag НЕ deferred. Новые Prometheus/account/broker сценарии N/A: scope не меняет эти системы.
Старые тесты с /365, zero sentinel или points oracle должны быть пересмотрены по requirements;
их прежний PASS не свидетельствует о новом контракте.

## 18. Gaps входных требований

Нет. Дневной Sortino допускает N=1 при D>0; Sharpe требует N≥2. Empty-set means/ratios=NULL,
суммы/counts=0. Drag знаменатель и ties определены. Nullable/unknown проверяются независимо от 0.

## 19. Профиль полноты AC

| Аспект | Покрытие |
|---|---|
| Happy/prohibited effects | AC-HAPPY-001…010, AC-COMP-001…006 |
| State/legacy transition | AC-DATA-003/004, AC-REC-002 |
| Boundaries | AC-EDGE-001…008, AC-CONF-001/002, AC-TIME-001/002 |
| Concurrency/ordering/isolation | AC-CONC-001…003 |
| Persistence/replay/crash | AC-DATA-001…006, AC-REC-001/002, AC-ERR-001/002 |
| Errors/retry/cancellation | AC-ERR-001…003; новый retry budget N/A |
| Observability | AC-OBS-001; Prometheus lifecycle N/A |
| Security/trust | AC-SEC-001; изменение account authorization N/A |
| Resources | AC-NFR-001; streaming backpressure N/A |
| Consumers/docs | AC-COMP-001…006, AC-DOC-001/002 |

Downstream: constraints/verification/plan должны ссылаться на requirements r1 и AC r1.
Существующий plan.yml — draft с provisional AC, он не удовлетворяет этому coverage.
