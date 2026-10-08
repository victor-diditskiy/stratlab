# Требования: Корректность и воспроизводимость отчётных метрик (t-67)

Статус: ГОТОВО К ИСПОЛНЕНИЮ
Ревизия: 3
Изменения ревизии: REQ-ERR-004 по решению пользователя 2026-10-07; REQ-CONF-003 по решению пользователя 2026-10-07: каждый поддерживаемый execution config обязан реализовать GenerateKey, а executor не обходит вызов генератора.
Дата: 2026-10-03

## 1. Резюме

Сервис обязан рассчитывать, сохранять и выдавать метрики одного прогона в согласованных единицах
с воспроизводимыми формулами, календарём и effective risk-free rate. Исправляются дневные риск-метрики,
относительная просадка, Calmar, payoff naming, bars и loss streak; нулевые сделки получают отдельную
категорию. Исторические данные без доказанного происхождения не объявляются каноническими.
Scope охватывает finam-downloader, включая его frontend; production-данные не изменяются в ходе задачи.

## 2. Подтверждённая проблема и baseline

Пути evidence ниже считаются от корня репозитория `finam-downloader`; этот файл расположен в `spec/t-67. report-metrics-correctness/`.
Baseline: HEAD `8b33c2a919ace850ff9c8b3f11db318e8d4e3ffb`; исходники исследованы статически,
тесты и БД на этапе 00 не запускались. Скопированные proposal/plan/skills — входные материалы,
а не evidence завершённой реализации.

| Evidence ID | Подтверждённый факт | Источник | Ограничения |
|---|---|---|---|
| EVD-001 | Execution profit и capital profit умножаются на 100; general profit — доля | `internal/trading_system/executor.go:19`, `report/capital_report.go:44`, `report/general_report.go:45` (последние два внутри trading_system) | Происхождение production-строк не доказано |
| EVD-002 | Executor передаёт 0.15; параметры берутся из GenerateKey; lookup предшествует расчёту | `internal/trading_system/executor.go:69`, `:85`, `:188`, `:227` | Поле в одном config не доказывает сохранение effective rate |
| EVD-003 | DailyReturns пропускает первую точку; Sharpe не annualized; downside считается относительно среднего отрицательных | `internal/trading_system/statistic/{returns,risk_ratios,semivariance}.go` | Существующие тесты закрепляют часть ошибочного поведения |
| EVD-004 | Calmar делится на деньги; relative drawdown использует последний peak | `internal/trading_system/report/general_report.go:163`, `internal/trading_system/statistic/drawdown.go:54` | Ручной SQL-ремонт не исправляет генератор |
| EVD-005 | WinRate — abs(avgWin/avgLoss); drag использует средний убыток и sentinel -0.00001 | `internal/trading_system/report/general_report.go:89`, `:114` | Формулы расходятся с названиями |
| EVD-006 | Bars имеют конфликт JSON-тегов и не заполняются; math_expectation есть в модели/allowlist/schema | `internal/store/report.go:152`, `:201`, `internal/store/report_store.go:521` | Старый CSV/документ не доказывает сквозную поддержку |
| EVD-007 | MaxConsecutive сбрасывает серии на Profit==0, но идёт в порядке массива | `internal/trading_system/statistic/consecutive.go:7` | Порядок выхода не обеспечен |
| EVD-008 | BarsPerDeal считает торговые даты включительно; ошибочно возвращает 0 при одном дне календаря | `internal/trading_system/statistic/bars.go:10`, `bars_test.go` | Helper не включён в general report |
| EVD-009 | Execution UI ожидает points; общий formatter умножает на 100; win_rate используется в каталоге | `frontend/src/pages/ExecutionsPage.tsx:241`, `src/utils/{formatting,metrics}.ts` | В текущем checkout отсутствует импортируемый `src/components/reports/` |
| EVD-010 | Distribution/filters читают числа непосредственно из reports_general; execution profit имеет scale 2 | `internal/store/report_store.go:478`, `execution_store.go:311`, `migrations/20260529120000_create_trading_system_executions.sql:12` | Нельзя заменить только отображение |
| EVD-011 | Batch report вызывает general без капитала, периода, rate и календаря | `internal/trading_system/report/general_batch_report.go:32` | Требует общего metric context |
| EVD-012 | Сохранение execution/deals/reports объединено транзакцией; генерация CSV — отдельная ветка | `internal/trading_system/executor.go:127`, `report/generator.go:134` | Не обещать атомарность файловой системы с БД |
| EVD-013 | t-13 задаёт realised equity, календарные bars, дни без сделок и CSV; t-16 — сохранение/идемпотентность | `spec/archive/t-13. trading-system-reports/requirements.md`, `spec/archive/t-16. save-deals/requirements.md`, `CHANGELOG.md:2309` | Старые формулы/zero fallbacks явно заменяются t-67 |

## 3. Термины, участники и владельцы

| Термин/участник | Определение | Владеет чем |
|---|---|---|
| Execution | Один offline-прогон ТС | Конфигурация, result identity и metric context |
| Сделка | Закрытая сделка с окончательным Deal.Profit | Экономические факты; комиссии повторно не вычитаются |
| Доля | 0.5 означает 50%; не процентные пункты | Расчёт, каноническое хранение/API |
| Календарь | Полный набор торговых дат требуемого интервала | Источник торговых дат сервиса |
| Equity E_i | StartCapital + накопленный реализованный Profit на конец торгового дня | Генератор отчётов; открытые позиции не переоцениваются |
| Исходный ordinal | Позиция сделки в исходном результате execution до сортировок представления | Execution и сохранённый набор сделок |
| Metric context | StartCapital, from/to, календарь, annual risk_free_rate, metrics_contract_version | Execution; общий для individual/batch/save/CSV |
| Канонический результат | Значения по текущему контракту либо явно NULL с причиной недоступности | Store/API |
| Legacy unknown | Не доказаны единицы, формула, rate, календарь или порядок для конкретной метрики | Legacy normalization; неизвестность не означает ноль |
| Потребители | API lists/detail/filters/distributions; CSV/batch; таблицы, сравнение, кубы, графики frontend | Преобразование для человека и сохранённые предпочтения |

## 4. Принятые решения и допущения

| ID | Решение | Источник/статус | Следствие |
|---|---|---|---|
| DEC-001 | Канонические fractions, доказательная legacy normalization | Proposal + review DEC-03; принято | REQ-INV-001, REQ-DATA-004 |
| DEC-002 | Annualized Sharpe/Sortino, 252, effective annual rate→daily; undefined=NULL | Review DEC-01/02; принято | REQ-FUNC-002…004 |
| DEC-003 | Обязательная явная rate, включая 0; без default; rate/version участвуют в identity | Review SCR-003; принято | REQ-CONF-001, REQ-DATA-002 |
| DEC-004 | Отдельная максимальная relative DD и Calmar от неё | Review SCR-004; принято | REQ-FUNC-005/006 |
| DEC-005 | payoff_ratio с временным win_rate alias; удалить math_expectation и его данные | Proposal/review SCR-005/006; принято | REQ-FUNC-007, REQ-DATA-006 |
| DEC-006 | Bars, break-even, исправление drag входят в текущую задачу | Пользователь: «включи в требования и обнови proposal», 2026-10-03 | REQ-FUNC-008…011 |
| DEC-007 | Drag = худший денежный убыток серии / положительный net profit, иначе NULL | Пользователь: «да» на предложенную формулу, 2026-10-03 | REQ-FUNC-011 |
| DEC-008 | Сохранять UTC day convention и inclusive bars; ties выхода сохраняют исходный ordinal | Уточнение по EVD-007/008 и требованию воспроизводимости | Не зависит от timezone хоста/порядка SQL |
| DEC-009 | Любой отсутствующий MultiStrategy input execution ID отклоняет весь запуск до cache lookup/side effects; partial result запрещён | Пользователь: «завершай ошибков», 2026-10-07 | REQ-ERR-004; AC-ERR-004 |

Неподтверждённых допущений, выдаваемых за production-факты, нет. Неизвестный исторический provenance
обрабатывается как данные unknown, а не как предположение о writer.

## 5. Область задачи

Входит: общая математика отчётов, metric context всех execution config types, persistence/миграции,
legacy normalization, API/filter/distribution contracts, individual/batch CSV, in-repository frontend,
документация и воспроизводимые offline-проверки. Bars включают шесть перечисленных полей;
добавление нового показателя «доход за бар» не требуется.

Не входит: изменение сигналов/комиссий/сделок стратегий, mark-to-market equity, live robot/broker,
production SQL/migration/backfill execution, аудит неизвестных внешних клиентов, удаление transition aliases.
Владелец production rollout и внешних клиентов — оператор сервиса; removal aliases — будущая согласованная версия API.

| Риск | До какого события | Mitigation | Владелец |
|---|---|---|---|
| RISK-001: часть legacy останется unknown | До получения достаточных исходных фактов | NULL + provenance, исключение из числовых агрегатов | Оператор данных |
| RISK-002: внешний клиент рассчитывает на старые числа/default rate | До обновления клиента/конфига | Aliases, version, nullable docs, явный отказ отсутствующей rate | Владелец клиента |
| RISK-003: DROP math_expectation необратим для значений | После rollout | Документированная потеря; down возвращает только пустую колонку/default | Оператор rollout |
| RISK-004: текущий checkout не содержит импортируемые frontend report components | До восстановления/реализации change surface в этапе 02/04 | Не считать отсутствующие компоненты проверенным baseline | Владелец frontend t-67 |

## 6. Инварианты

### REQ-INV-001 — Единицы
Все новые числовые относительные величины execution/general/capital/deal отчётов ОБЯЗАНЫ храниться
и выдаваться каноническим API как доли. Деньги, counts, даты, длительности и безразмерные коэффициенты
НЕ ДОЛЖНЫ масштабироваться как проценты. Legacy API alias points — только явно описанное исключение §17.

### REQ-INV-002 — Неопределённость
Математически неопределённое значение и значение с недостаточным provenance ОБЯЗАНЫ отличаться от
числового нуля: nullable storage/JSON NULL, UI «—», CSV `N/A`. NaN/Inf и числовые sentinel запрещены.
Конечный определённый ноль ОБЯЗАН оставаться числом 0. Причина unknown не должна теряться в metadata.

### REQ-INV-003 — Воспроизводимость
Одинаковые экономические факты, исходные ordinals и metric context ОБЯЗАНЫ давать одинаковые метрики
во всех представлениях и после restart; изменение ставки или версии не может молча вернуть прежние метрики.

### REQ-INV-004 — Сохранение экономических фактов
Исправление отчётов НЕ ДОЛЖНО менять состав/цены/Profit сделок, торговые сигналы и правила комиссий.
Сортировка для отчёта не меняет исходный ordinal и не приписывает новые факты историческим сделкам.

## 7. Функциональные требования

### REQ-FUNC-001 — Дневной ряд
Для календаря периода отчёт ОБЯЗАН использовать по одному наблюдению на каждую уникальную торговую
дату в хронологическом порядке: `r_i=(E_i-E_(i-1))/E_(i-1)`, `E_0=StartCapital`.
День без закрытых сделок имеет нулевую доходность, первый день включает его Profit.
При неположительном предыдущем equity весь ряд для риск-метрик считается недоступным;
выкидывать неудобные наблюдения и выдавать коэффициент по укороченной выборке запрещено.

### REQ-FUNC-002 — Sharpe
Для N≥2 допустимых наблюдений `q=(1+R)^(1/252)-1`, `x_i=r_i-q`.
Sharpe ОБЯЗАН равняться `sqrt(252)*mean(x)/sampleSD(x)` (делитель variance N−1).
При sampleSD=0 либо N<2 результат NULL; при нулевом mean и ненулевом SD результат 0.

### REQ-FUNC-003 — Sortino и downside
Для N≥1 допустимых наблюдений `D=sqrt(sum(min(r_i-q,0)^2)/N)`.
`downside_semideviation` ОБЯЗАН равняться дневному D, Sortino — `sqrt(252)*mean(r_i-q)/D`.
При D=0 Sortino=NULL, D=0 остаётся определённым нулём; при N=0 оба NULL.
MAR равен q; деление только на количество отрицательных дней запрещено.

### REQ-FUNC-004 — Прочие отклонения
`std_dev` ОБЯЗАН быть sampleSD(r), `std_negative_dev` — sampleSD только r<0 (NULL при <2 элементах).
`semideviation=sqrt(sum(min(r_i-mean(r),0)^2)/N)`.
`upside_semideviation=sqrt(sum((r_i-mean(r>0))^2 для r_i>0)/N)`; при N>0 и отсутствии r>0 — 0.
`deviation_stability=upside_semideviation/downside_semideviation`, NULL при нулевом/неизвестном знаменателе.
Эти дневные величины НЕ ДОЛЖНЫ получать множитель sqrt(252); при пустом/недопустимом ряде — NULL.

### REQ-FUNC-005 — Просадка
Для equity с начальным E_0>0 `H_i=max(E_0,…,E_i)`.
`max_drawdown=max(H_i-E_i)` в деньгах; `max_drawdown_percent=max((H_i-E_i)/H_i)` в долях
ОБЯЗАНЫ максимизироваться независимо. `max_drawdown_date` относится к первому денежному максимуму;
при отсутствии просадки дата отсутствует. Масштаб капитала не меняет относительную просадку.

### REQ-FUNC-006 — Annual/monthly return и Calmar
При `P=total_profit/StartCapital`, `T=(to-from)` в точных сутках по 24 часа:
`annual_return=(1+P)^(365/T)-1`, `monthly_return=(1+P)^(30/T)-1`.
При T>0 и 1+P≥0 эти величины ОБЯЗАНЫ использовать compounding; при отрицательном основании — NULL.
Calmar ОБЯЗАН равняться annual_return/max_drawdown_percent; нулевая/неизвестная просадка либо
неизвестная annual_return даёт NULL. Calendar annualization не заменяется множителем 252.

### REQ-FUNC-007 — Payoff и коэффициенты
`payoff_ratio=abs(avg_win_profit/avg_loss)` ОБЯЗАН обозначать отношение средних выигрыша и убытка.
`win_percent` остаётся частотой побед. Для остальных коэффициентов действует таблица §7.1;
отсутствующая выборка, неизвестный операнд и нулевой знаменатель дают NULL, а не условный count/0.

### REQ-FUNC-008 — Break-even
По конечному Deal.Profit система ОБЯЗАНА разделять сделки на Profit>0, Profit<0, Profit==0 без epsilon.
Добавляются `break_even_count` и `break_even_percent`; сумма трёх counts равна deal_count.
Доли вычисляются с одним знаменателем deal_count; при deal_count=0 все counts=0, все три доли=NULL.

### REQ-FUNC-009 — Bars
Для сделки число bars ОБЯЗАНО равняться числу уникальных торговых дат между днями входа и выхода
включительно. Внутридневная сделка в торговый день имеет 1 bar, даже если весь календарь состоит из 1 даты.
`avg_bars`, `median_bars`, `min_bars`, `max_bars` вычисляются по всем сделкам, `avg_win_bars` и
`avg_loss_bars` — по соответствующим категориям Profit. Средние/медиана допускают дроби;
медиана чётной выборки — среднее двух центральных значений. Для пустой выборки агрегат=NULL.
Отсутствующий календарь НЕ ДОЛЖЕН превращаться в измеренный 0.

### REQ-FUNC-010 — Серии
Для series-метрик сделки ОБЯЗАНЫ упорядочиваться по OutDate ASC, при равенстве — по исходному ordinal.
`max_consecutive_wins/losses` измеряют длины серий; Profit==0 прерывает обе.
Худшая убыточная серия определяется максимальной суммой `-Profit` одной непрерывной серии Profit<0;
её длина может отличаться от самой длинной серии. При отсутствии убытков сумма худшей серии=0.

### REQ-FUNC-011 — Consecutive loss drag
`consecutive_loss_drag` ОБЯЗАН равняться сумме убытка худшей серии из REQ-FUNC-010 / total_profit,
если total_profit>0 и порядок известен; иначе NULL. Значение неотрицательное, может превышать 1;
при положительном total_profit без убытков — 0. Значение отображается как доля в процентах.

### REQ-FUNC-012 — Остальная статистика
Все поддерживаемые поля ОБЯЗАНЫ иметь значения и единицы из §7.1; суммы пустой выборки/counts равны 0,
средние пустой выборки NULL. `fixed_max_drawdown` сохраняет фактический смысл максимального
денежного убытка одной сделки; интерфейсы/документация НЕ ДОЛЖНЫ называть его equity drawdown.
Период просадки определяется от достигнутого peak до восстановления (равенство считается восстановлением),
незавершённый — до последней даты; при равной длительности берётся первый период, при отсутствии — 0 дней/нет дат.
Исходный peak периода — E_0 на from; новый равный peak вне просадки начинает отсчёт заново.

### REQ-FUNC-013 — Общий контекст генерации
Individual, batch, CSV и сохранение отчётов ОБЯЗАНЫ применять один metric context для одного execution.
Batch item без требуемого контекста НЕ ДОЛЖЕН выдавать вымышленные нулевые метрики.
Отсутствие сделок не отменяет валидность конфига: counts/суммы=0, средние/bars=NULL;
дневной ряд строится по календарю, риск-метрики следуют своим формулам.

### REQ-FUNC-014 — Полнота представлений
Все поля §7.1 ОБЯЗАНЫ иметь явно определённый путь через расчёт, store, API и frontend.
General/batch CSV ОБЯЗАНЫ включать риск-метрики, payoff, break-even, bars и drag вместе с существующими
поддерживаемыми показателями. CSV percentages умножаются на 100 один раз; decimal separator `,`,
CSV separator `;` сохраняются. DailyMFE/MAE в сделках остаются денежными массивами;
их процентное отображение вычисляется от InPrice, без повторного умножения на 100.

### 7.1. Матрица полей (часть нормативного контракта)

| Поля | Смысл / формула | Единица |
|---|---|---|
| total_profit, total_commission, total_slippage, total_mfe, total_mae | Сумма соответствующего поля всех сделок | Деньги |
| profit_percent, total_commission_percent, total_slippage_percent, total_mfe_percent, total_mae_percent | Соответствующая сумма / StartCapital | Доля |
| annual_return, monthly_return | REQ-FUNC-006 | Доля |
| deal_count, win_count, lose_count, break_even_count | Counts всех/P>0/P<0/P=0 | Целое |
| win_percent, lose_percent, break_even_percent | Count / deal_count | Доля |
| avg_profit, avg_win_profit, avg_loss, avg_mfe, avg_mae | Среднее исходных денег по применимой выборке | Деньги |
| avg_profit_percent, avg_win_percent, avg_loss_percent | Среднее Deal.ProfitRel применимой выборки; НЕ сумма/StartCapital | Доля |
| total_win_profit, total_loss | Суммы P>0 и P<0 соответственно; total_loss отрицателен | Деньги |
| avg_bars, median_bars, min_bars, max_bars, avg_win_bars, avg_loss_bars | REQ-FUNC-009; средние/медиана дробные | Торговые дни |
| max_consecutive_wins, max_consecutive_losses | REQ-FUNC-010 | Целое |
| max_drawdown, max_drawdown_percent, max_drawdown_date | REQ-FUNC-005 | Деньги / доля / дата |
| fixed_max_drawdown, fixed_max_drawdown_percent, fixed_max_drawdown_date | Наибольший -Profit убыточной сделки / StartCapital; первая по хронологии при равенстве | Деньги / доля / дата |
| max_drawdown_period_days/start/end | REQ-FUNC-012 | Календарные сутки / даты |
| consecutive_loss_drag | REQ-FUNC-011 | Доля |
| profit_factor | total_win_profit / abs(total_loss) | Коэффициент |
| recovery_factor, fixed_recovery_factor | total_profit / соответствующий денежный drawdown | Коэффициент |
| payoff_ratio; win_rate | REQ-FUNC-007; win_rate только deprecated alias | Коэффициент |
| win_loss_ratio | win_count / lose_count; без legacy подстановки win_count при lose_count=0 | Коэффициент |
| max_win_to_avg_win | Наибольший положительный Profit / avg_win_profit | Коэффициент |
| sharpe_ratio, sortino_ratio, calmar_ratio | REQ-FUNC-002/003/006 | Годовой коэффициент |
| std_dev, std_negative_dev, semideviation, upside_semideviation, downside_semideviation | REQ-FUNC-003/004 | Дневная доля |
| deviation_stability | REQ-FUNC-004 | Коэффициент |
| math_expectation | Удалено; avg_profit — действующий показатель | Не выдаётся |
| execution profit_fraction; stored profit_rel | total_profit / StartCapital; внешний profit_rel — alias §17 | Доля |
| capital profit_rub/profit_percent | E_i−E_(i-1); отношение к E_(i-1), NULL при неположительном знаменателе | Деньги / доля |
| deal profit_rel/mfe_rel/mae_rel/slippage_rel | Уже рассчитанные относительные значения сделки | Доля |
| deal daily_mfe/daily_mae | Исходные дневные денежные значения; процент только в представлении | Деньги |

Пустая убыточная выборка даёт fixed_max_drawdown=0 и отсутствующую дату. Отсутствующая relative
метрика не подменяется денежной с похожим именем. Div-dispersion строки с `%` — готовое представление,
их формат сохраняется; они не становятся повторно нормализуемыми numeric fields.

## 8. Состояния и переходы

### REQ-STATE-001 — Классификация legacy
Для каждой затронутой legacy-метрики состояние ОБЯЗАНО быть известным canonical, известным legacy
с подтверждённой конверсией, пересчитанным из достаточных фактов либо unknown. Только подтверждённая
конверсия/пересчёт переводит значение в canonical; отсутствие evidence запрещает такой переход.
Один исправленный показатель не делает остальные метрики execution автоматически current.

## 9. Конкурентность и порядок событий

### REQ-CONC-001 — Изоляция результатов
Одновременные повторы одного result identity НЕ ДОЛЖНЫ создавать расходящиеся наборы execution/report
или частично заменять опубликованный результат. Независимые executions НЕ ДОЛЖНЫ смешивать contexts/deals.

### REQ-CONC-002 — Порядок сделок
Перестановка прочитанных сделок при сохранённых OutDate/ordinal НЕ ДОЛЖНА менять серии и drag.
Новый ordinal ОБЯЗАН сохраняться при persistence; при недоказуемом legacy-порядке только зависимые
series-метрики становятся unknown, а независимые суммы/дневная equity остаются вычислимыми.

## 10. Данные, persistence и atomicity

### REQ-DATA-001 — Metric provenance
Каждый новый сохранённый execution ОБЯЗАН сохранять effective annual risk_free_rate и
metrics_contract_version независимо от выбранных полей GenerateKey, включая пустой map параметров.
Контекст, достаточный для воспроизведения выпущенных метрик, и исходный порядок сохраняются вместе с фактами;
если сохранение сделок отключено, отсутствие фактов для будущего пересчёта явно отражается в provenance.

### REQ-DATA-002 — Result identity
Rate и metrics_contract_version ОБЯЗАНЫ участвовать в идентичности результата даже при том же пользовательском
idempotency key. Повтор с тем же полным context переиспользует завершённый результат; другая rate/version
не считается этим результатом. Генерация ключа и сравнение должны различать missing и explicit zero.

### REQ-DATA-003 — Атомарная публикация
При сохранении execution, его version/context, выбранных к сохранению сделок и отчётов публикация ОБЯЗАНА
быть атомарной. При ошибке до commit новый частичный результат не виден; прежний завершённый результат
не повреждается. Файлы CSV не входят в эту атомарность и не доказывают успешный commit БД.

### REQ-DATA-004 — Legacy normalization
Пересчёт/конверсия ОБЯЗАНЫ использовать документированный provenance конкретного writer/набора строк
или достаточные сделки, капитал, период, календарь, rate и порядок для соответствующей формулы.
Масштаб числа/дата строки/современный код сами по себе не доказывают старые единицы. Unknown canonical
поля выдаются NULL; raw evidence и причины unknown сохраняются, кроме явно удаляемого math_expectation.
Историческую rate=0.15 можно указать лишь при доказанном writer path.

### REQ-DATA-005 — Precision и повторная конверсия
Fractional persistence ОБЯЗАНА сохранять минимум прежнюю точность: шаг execution points 0.01
соответствует fraction 0.0001; деление не должно округляться обратно до двух fraction-знаков.
Повторные чтения/нормализация НЕ ДОЛЖНЫ снова делить на 100; marker и значение меняются согласованно.
Точность остальных полей — не хуже существующей, без display rounding до сохранения.

### REQ-DATA-006 — Миграции и удаление поля
Новый schema transition ОБЯЗАН удалить math_expectation из действующих модели, API, фильтрации и схемы,
переименовать payoff column с сохранением значений и обеспечить nullable/new fields контракта.
Исторические миграции сохраняются. DOWN math_expectation восстанавливает только колонку с прежним
default, не её удалённые значения. Для остальных переходов обратимость/явный отказ несовместимого
downgrade ОБЯЗАНЫ быть описаны; молчаливая потеря неизвестного provenance запрещена.

## 11. Restart, recovery, replay и late events

### REQ-REC-001 — Перезапуск
После restart повтор полного result identity ОБЯЗАН возвращать один согласованный сохранённый результат.
При неопределённом исходе commit повтор сначала устанавливает факт публикации по identity;
повторный успешный execution не должен создавать двойные отчёты.

### REQ-REC-002 — Восстановление пересчёта
Повтор normalization/backfill после прерывания ОБЯЗАН сохранять уже подтверждённые canonical значения
и независимо обрабатывать оставшиеся unknown. Отсутствие календаря/rate/ordinal не компенсируется default.
Late broker events — N/A: отчёт работает с закрытым offline-набором, live reconciliation вне scope.

## 12. Ошибки, retry, cancellation и escalation

### REQ-ERR-001 — Невалидный новый контекст
При missing/invalid rate, невалидном капитале/периоде или недоступном необходимом календаре новый
расчёт ОБЯЗАН завершиться диагностируемой ошибкой без публикации результата. Missing/invalid rate
отклоняется до исполнения ТС и создания execution; caller не должен трактовать её как cache hit/успех.

### REQ-ERR-002 — Ошибка сохранения и отмена
Ошибка persistence либо cancellation до commit ОБЯЗАНА завершать операцию без публикации её частей.
Причина возвращается вызывающему; configuration/domain errors не повторяются автоматически.
Новая retry-policy не вводится; оператор может повторить валидный запрос по правилам identity/recovery.

### REQ-ERR-003 — Undefined не является сбоем всего отчёта
Математически неопределённые коэффициенты либо недостаточные legacy-факты ОБЯЗАНЫ сохранять
доступные независимые метрики; ошибка сериализации NaN/Inf и подстановка нуля запрещены.

### REQ-ERR-004 — Отсутствующий вход MultiStrategy
Каждый `execution_id`, указанный в `MultiStrategyConfig`, ОБЯЗАН быть разрешён в сохранённый execution
до idempotency cache lookup и до повторного исполнения/пересчёта любого входного execution. Если хотя бы один ID отсутствует,
MultiStrategy ОБЯЗАН вернуть диагностируемую ошибку, содержащую отсутствующий ID; молча пропускать его
или продолжать с неполным набором запрещено. Предварительная проверка всего списка должна завершиться
до запуска вложенных TS, сохранения сделок и публикации execution/report; исполнение использует
разрешённые входные записи этого preflight, а не выполняет поэлементный lookup с побочными эффектами.
Результат с отсутствующим входом не создаётся и не возвращается как успешный/cache hit.

## 13. Конфигурация и граничные значения

### REQ-CONF-001 — Ставка
Все поддерживаемые типы execution config ОБЯЗАНЫ задавать annual effective risk_free_rate явно:
finite R>−1, explicit 0 разрешён, missing/null/NaN/±Inf/R≤−1 отклоняются.
Неявные defaults, в том числе 0 и 0.15, запрещены; отсутствие ставки в старом config требует его обновления.

### REQ-CONF-002 — Остальные входы
StartCapital ОБЯЗАН быть finite и >0, from/to — определены, to>from; денежные/относительные факты
сделок — finite, OutDate≥InDate. Ошибки не дают успешно опубликованный новый отчёт.
Для deal percent от InPrice=0 результат недоступен, а не бесконечность.

### REQ-CONF-003 — Генератор пользовательского ключа
Каждый поддерживаемый execution config ОБЯЗАН реализовывать `GenerateKey`; executor ОБЯЗАН вызвать его
до cache lookup и до вызова торговой системы. Отсутствие метода либо ошибка генератора отклоняет запуск
до этих действий; executor НЕ ДОЛЖЕН обходить генератор, подставлять ключ или продолжать без результата.
Возвращённый пользователем ключ сохраняется без изменения. Метаданные метрик добавляются к возвращённым
parameters после вызова, в том числе когда map равен nil или не содержит выбранные поля; это не заменяет
сохранение отдельного metric context/version и не меняет состав пользовательского ключа.

### REQ-TIME-001 — Календарь и границы
Дни ОБЯЗАНЫ нормализоваться в UTC (существующая 24h convention), независимо от timezone хоста.
Календарь daily equity включает дни from и to, bars — дни InDate/OutDate включительно;
дубликаты дат удаляются, неторговые дни не становятся дополнительными наблюдениями.
Для bars источник покрывает весь интервал удержания, даже если он шире отчётного окна.
Полнота календаря проверяется источником; fallback на одни даты закрытия не считается полным календарём.

### REQ-TIME-002 — Границы выборки
N=0, N=1 и N=2 ОБЯЗАНЫ следовать независимым определениям Sharpe/Sortino/bars, без общего early return
«все метрики = 0». Годовая/месячная доходность использует точную длительность from/to, без округления суток.

## 14. Наблюдаемость

### REQ-OBS-001 — Понятная provenance
API/документация и экран контекста execution ОБЯЗАНЫ позволять отличить current метрики от unknown legacy
и увидеть использованную rate/version. Причина unavailable должна различать математическую
неопределённость и недостающие legacy-факты. Новые Prometheus counters/readiness — N/A.

## 15. Security, trust boundaries и account isolation

### REQ-SEC-001 — Offline-граница
Разработка/приёмка/скрипты t-67 НЕ ДОЛЖНЫ выполнять production SQL, broker calls или real trading.
DB-проверки используют только подтверждённую *_test БД; неизвестный/production адрес отклоняется до записи.
Секреты не включаются в fixtures, docs и ошибки. Новая account/auth модель — N/A.

## 16. Производительность, backpressure и ресурсы

### REQ-NFR-001 — Ограниченная работа запроса
Чтение API НЕ ДОЛЖНО запускать неограниченный пересчёт истории/внешний запрос календаря на каждый result.
Legacy normalization должна допускать обработку ограниченными порциями и продолжение после остановки.
Новых фоновых workers/таймеров t-67 не требует; числовой SLA без источника не вводится.

## 17. Совместимость и влияние на потребителей

### REQ-COMP-001 — Переходные aliases
Canonical execution API ОБЯЗАН добавлять profit_fraction; profit_rel временно остаётся deprecated
alias в points (=100*profit_fraction для известного значения). Payoff API ОБЯЗАН выдавать payoff_ratio
и deprecated win_rate с равными значениями/NULL; legacy имя фильтра/распределения перенаправляется
на payoff_ratio. Удаление aliases в текущей задаче запрещено.

### REQ-COMP-002 — Frontend fallback
Frontend ОБЯЗАН предпочитать canonical поля, а alias читать только при отсутствии поля, не при явном NULL
и не при 0. Legacy execution profit_rel points переводится в долю один раз; win_rate остаётся коэффициентом.
Выбранные метрики/URL/localStorage с win_rate сохраняют смысл после перехода; остальные настройки не теряются.

### REQ-COMP-003 — Фильтрация и аналитика
Фильтры, сортировка, distributions, сравнение и кубы ОБЯЗАНЫ работать с canonical единицами.
Unknown/undefined НЕ ДОЛЖНЫ попадать в числовую выборку как 0, в extrema/percentiles — как действительные числа.
При отсутствии известных чисел distribution count=0, min/max/percentiles=NULL; числовой фильтр не принимает NULL.
Запрос удалённой math_expectation даёт явную ошибку unsupported metric.

### REQ-COMP-004 — Устаревшие контракты и потребители
Новая версия ОБЯЗАНА явно заменять старые t-13 формулы/zero fallback и недостаточную result identity t-16.
Остальные guarantees этих задач сохраняются. Все имеющиеся API surfaces (включая report detail/raw
и execution enrichment) ОБЯЗАНЫ использовать заявленные version/units/nullability; обход normalization запрещён.
Отсутствующие в этом checkout frontend modules требуется восстановить или реализовать в scope t-67,
а не вычеркнуть их потребителей из проверки.

### REQ-COMP-005 — Представление без ложных процентов
UI ОБЯЗАН показывать fraction 0.5 как 50%, 0 как 0%, NULL как «—», ratios без `%`, bars как торговые дни.
Денежная max_drawdown НЕ ДОЛЖНА отображаться как процентная; если нужен процент, используется
max_drawdown_percent. Подписи payoff/fixed_max_drawdown ОБЯЗАНЫ соответствовать §7.1.

## 18. Документация и эксплуатация

### REQ-DOC-001 — Контракт полей
Документация ОБЯЗАНА содержать field-by-field units/formula/nullability/consumers/legacy policy,
примеры canonical/alias API и CSV/UI; определение bars, neutral и drag, effective rate/version,
обновлённые config examples и описание того, что daily equity — realised, не mark-to-market.

### REQ-DOC-002 — Переход и знания
Runbook ОБЯЗАН описывать порядок schema/writer/reader/frontend transition, остановку несовместимых writers,
классификацию legacy, повтор normalization, последствия DOWN и потерю math_expectation.
Затронутые existing skills обновляются по knowledge flow после реализации; исходный review не выдаётся
за current contract. Production rollout выполняется оператором отдельно.

## 19. Зависимости и порядок поставки

Schema/context/writers и читающие API должны быть согласованы до включения нового frontend.
Для mixed writer deployment требуется maintenance boundary: нельзя писать old units под current marker.
Нормативные источники текущего этапа — этот документ и обновлённый proposal; `plan.yml` — только исторический draft.
Этапы 01/02 создают новые документы revision 1, затем независимый 03, затем новый `plan.yaml` на этапе 04.
`status.md` и implementation tasks на этапе 00 не создаются. Прежние задачи не редактируются.

## 20. Трассировка источников

| Источник | Тип | Покрытие | Статус |
|---|---|---|---|
| Proposal/SCR-001 | Дефект units и полный переход | REQ-INV-001, REQ-DATA-004/005, REQ-COMP-001…005 | Покрыто |
| SCR-002/DEC-01 | Sharpe/Sortino/downside/первый день/NULL | REQ-FUNC-001…004, REQ-INV-002, REQ-TIME-002 | Покрыто |
| SCR-003/DEC-02 | Missing/zero/rate identity/provenance | REQ-CONF-001, REQ-DATA-001/002, REQ-ERR-001 | Покрыто |
| SCR-010 | Каждый supported config обязан использовать GenerateKey | REQ-CONF-003, REQ-DATA-001/002 | Уточнено по решению пользователя 2026-10-07 |
| SCR-004 | Relative DD и Calmar, SQL repair не oracle | REQ-FUNC-005/006, REQ-DATA-004 | Покрыто |
| SCR-005 | MathExpectation и bars | REQ-DATA-006, REQ-FUNC-009 | Покрыто; потеря values принята proposal |
| SCR-006/DEC-05 | Payoff, neutral, drag | REQ-FUNC-007/008/010/011 | Покрыто; открытый scope review заменён DEC-006/007 |
| SCR-007 | Draft не implementation-ready | §19; stages 00→04 | Покрыто |
| EVD-009/010/011 | Полный change surface consumers | REQ-FUNC-013/014, REQ-COMP-003/004/005 | Покрыто |
| EVD-012/t-16 | Persistence/replay | REQ-DATA-003, REQ-CONC-001, REQ-REC-001 | Покрыто |
| t-13/CHANGELOG | Исторические формулы/форматы | REQ-COMP-004, §7.1, REQ-TIME-001 | Формулы явно заменены |
| Пользователь «включи…», «да» | Расширение scope, выбор drag | DEC-006/007, REQ-FUNC-008…011 | Принято |

## 21. Профиль полноты

| Аспект | Применимость / покрытие |
|---|---|
| State/lifecycle | Классификация legacy: REQ-STATE-001; отдельная robot lifecycle N/A |
| Границы | REQ-INV-002, REQ-FUNC-001…012, REQ-CONF-001…003, REQ-TIME-001/002 |
| Concurrency/ordering | REQ-CONC-001/002; закрытый offline-набор, broker events N/A |
| Persistence/replay | REQ-DATA-001…006, REQ-REC-001/002 |
| Errors/retry/cancellation | REQ-ERR-001…003; новая retry-policy N/A |
| Config/time | REQ-CONF-001…003, REQ-TIME-001/002 |
| Observability | REQ-OBS-001; metric collector lifecycle N/A — бизнес-отчёты, не Prometheus |
| Security/trust/account | REQ-SEC-001; изменение broker account isolation N/A |
| Performance/resources | REQ-NFR-001; streaming backpressure N/A |
| Consumers/docs/operations | REQ-COMP-001…005, REQ-DOC-001/002 |

## 22. Открытые вопросы

Блокирующих продуктовых вопросов нет. Bars и neutral включены, формула drag подтверждена.
Legacy evidence может отсутствовать — outcome unknown определён и не блокирует authoring.
Точные paths, схема provenance, persistence ordinals и восстановление отсутствующих frontend modules —
решения этапа 02, не скрытые вопросы planner-у.

## 23. Область изменений

Домены: offline trading_system/report/statistic/config, store/schema, API, frontend, documentation/skills.
Внешние сервисы не реализуются. Downstream на момент записи отсутствует; предварительный plan.yml
устарел по scope и не редактируется до нормативного planning.
