# Контракт метрик отчётов торговых систем

<!-- T80 ownership pointer -->
## Источник постоянных обязательств

Подготовленные контракты: [report-metrics/r01](../../spec/contracts/report-metrics/r01.md).
Статус публикации и покрытие определяет [карта доменов](../../spec/contracts/README.md).
До включения полного пакета `t80-contracts-20261009-01` прежние нормативные положения
этого документа сохраняют силу. После включения только обязанности, явно описанные
в REQ/AC/CON указанных контрактов, имеют нормативного владельца там; соответствующие
описания ниже служат справкой об устройстве и истории, а не второй нормой.
Неперенесённые обязанности, будущие изменения и эксплуатационные инструкции сохраняются.
Расхождение справочного примера с опубликованным контрактом решается по контракту
с учётом его области и ограничений; кандидат до публикации такого приоритета не имеет.
<!-- /T80 ownership pointer -->

Версия формул: `t67-v1`. Этот документ фиксирует единицы, правила неизвестных значений и границы
совместимости для сохранённых отчётов, API, CSV и Matador. Исходные требования и точные граничные
оракулы находятся в `spec/t-67. report-metrics-correctness/requirements.md`, §7.1.

## Общие правила

- Денежные значения выражены в валюте отчёта (обычно RUB); коэффициенты безразмерны.
- Доли хранятся как fractions: `0.5` означает `50%`. Умножение на 100 выполняется только при
  отображении или CSV export. Для UI `0.5 → 50.00%`, `0 → 0.00%`, NULL → `—`.
- NULL означает «неизвестно/не определено», а не ноль. Явный numeric zero сохраняется при JSON,
  SQL mapping, filtering, sorting и presentation.
- При наличии канонического поля его presence имеет приоритет над alias, даже когда canonical равно
  NULL или 0. Provenance/context объясняют происхождение и доступность значения.
- `metrics_contract_version` сообщает формулу; текущая версия — `t67-v1`. Контекст исполнения
  включает годовую ставку, начальный капитал, границы дат, календарь торговых дней и полноту фактов.

## Поля, смысл и единицы

| Поля | Смысл / формула | Единица |
|---|---|---|
| `total_profit`, `total_commission`, `total_slippage`, `total_mfe`, `total_mae` | Сумма соответствующего факта по сделкам | Деньги |
| `profit_percent`, `total_commission_percent`, `total_slippage_percent`, `total_mfe_percent`, `total_mae_percent` | Соответствующая сумма / `start_capital` | Доля |
| `annual_return`, `monthly_return` | `(1 + total_profit/start_capital)^(365/T)-1` и степень `30/T`; `T` — точные сутки периода | Доля |
| `deal_count`, `win_count`, `lose_count`, `break_even_count` | Общее число сделок; `Profit > 0`, `< 0`, `== 0` | Целое |
| `win_percent`, `lose_percent`, `break_even_percent` | Соответствующий count / `deal_count` | Доля |
| `avg_profit`, `avg_win_profit`, `avg_loss`, `avg_mfe`, `avg_mae` | Среднее исходной денежной метрики по выборке | Деньги |
| `avg_profit_percent`, `avg_win_percent`, `avg_loss_percent` | Среднее относительной доходности сделки | Доля |
| `total_win_profit`, `total_loss` | Сумма прибыли выигрышных / убыточных сделок; убыток отрицателен | Деньги |
| `avg_bars`, `median_bars`, `min_bars`, `max_bars`, `avg_win_bars`, `avg_loss_bars` | Число уникальных торговых дат между датами сделки включительно; средние/медиана дробные | Торговые дни |
| `max_consecutive_wins`, `max_consecutive_losses` | Максимальная длина серии по `OutDate ASC`, затем ordinal; `Profit == 0` прерывает обе | Целое |
| `max_drawdown`, `max_drawdown_percent`, `max_drawdown_date` | Независимые максимумы `peak-equity` и `(peak-equity)/peak`; дата первого денежного максимума | Деньги / доля / дата |
| `fixed_max_drawdown`, `fixed_max_drawdown_percent`, `fixed_max_drawdown_date` | Наибольший убыток одной сделки; процент от начального капитала | Деньги / доля / дата |
| `max_drawdown_period_days/start/end` | Длина периода от peak до восстановления; равный peak восстанавливает, незавершённый заканчивается последней датой; при равной длине первый период | Календарные сутки / даты |
| `consecutive_loss_drag` | Денежный убыток худшей непрерывной серии / положительный `total_profit` | Доля; может быть больше 1 |
| `profit_factor` | `total_win_profit / abs(total_loss)` | Коэффициент |
| `recovery_factor`, `fixed_recovery_factor` | `total_profit` / соответствующая денежная просадка | Коэффициент |
| `payoff_ratio` | `abs(avg_win_profit / avg_loss)` | Коэффициент |
| `win_loss_ratio` | `win_count / lose_count` | Коэффициент |
| `max_win_to_avg_win` | Наибольший положительный Profit / `avg_win_profit` | Коэффициент |
| `sharpe_ratio` | `sqrt(252) * mean(r-q) / sampleSD(r-q)`, `N≥2`; `q=(1+risk_free_rate)^(1/252)-1`; SD=0 → NULL | Годовой коэффициент |
| `sortino_ratio` | `sqrt(252) * mean(r-q) / sqrt(sum(min(r-q,0)^2)/N)`; N≥1, нулевой знаменатель → NULL | Годовой коэффициент |
| `calmar_ratio` | `annual_return / max_drawdown_percent`; NULL при неизвестных операндах или нулевой просадке | Годовой коэффициент |
| `std_dev` | Sample SD всех дневных returns; минимум 2 наблюдения | Дневная доля |
| `std_negative_dev` | Sample SD только returns `<0`; минимум 2 отрицательных наблюдения | Дневная доля |
| `semideviation` | `sqrt(sum(min(r-mean(r),0)^2)/N)` | Дневная доля |
| `upside_semideviation` | `sqrt(sum((r-mean(r where r>0))^2 for r>0)/N)`; при N>0 и без положительных returns — 0 | Дневная доля |
| `downside_semideviation` | `sqrt(sum(min(r-q,0)^2)/N)`; `q` — daily MAR | Дневная доля |
| `deviation_stability` | `upside_semideviation / downside_semideviation`; нулевой/unknown знаменатель → NULL | Коэффициент |
| execution `profit_fraction` | `total_profit / start_capital`; SQL column исторически называется `profit_rel` | Доля |
| capital `profit_rub`, `profit_percent` | `E_i-E_(i-1)`; денежная разница / предыдущее equity | Деньги / доля |
| deal `profit_rel`, `mfe_rel`, `mae_rel`, `slippage_rel` | Готовые относительные значения сделки | Доля |
| deal `daily_mfe`, `daily_mae` | Исходные дневные денежные значения; процент в UI — значение / `in_price` | Деньги |

Annual/monthly return используют compounding и точную продолжительность периода. Equity return
`r_i=(E_i-E_(i-1))/E_(i-1)`, `E_0=start_capital`; первый день включает прибыль этого дня, пустой
торговый день имеет return 0. Если previous equity неположителен, весь risk series недоступен.
Risk deviations не annualize; Sharpe/Sortino annualize коэффициент через `sqrt(252)`.

Пустые суммы и counts равны 0; пустые средние, коэффициенты с нулевым знаменателем, неизвестные
операнды, отсутствующий необходимый календарь/порядок и недостаточная выборка дают NULL. Если
предыдущий equity неположителен, риск-метрики недоступны, но независимые метрики остаются доступными.
`fixed_max_drawdown` — максимальный убыток одной сделки, не просадка equity. `math_expectation` удалён;
для средней прибыли используется `avg_profit`.

## API и совместимость

- `GET /api/v2/reports/general`: report metrics — JSON number или `null`; присутствуют
  `metrics_contract_version`, `metrics_context`, `metrics_provenance`, `unavailable_reasons`.
- `GET /api/v1/executions`: `profit_fraction` — каноническая доля; историческое `profit_rel`
  сохраняется как compatibility alias. Дополнительные report metrics nullable.
- `win_rate` — временный deprecated alias для `payoff_ratio`, всегда коэффициент; это не частота побед.
  Частота побед называется `win_percent`.
- Legacy execution `profit_rel` в percentage points преобразуется в долю только если canonical
  `profit_fraction` отсутствует и migration evidence подтверждает legacy provenance. Эвристика по
  величине запрещена. Canonical NULL не восстанавливается из alias.
- CSV использует `;`, decimal comma и русский формат процентов. Fraction умножается на 100 ровно один
  раз; деньги/коэффициенты/bars не получают `%`; неизвестное печатается `N/A`.

Примеры: `{ "profit_percent": 0.5, "payoff_ratio": 2.0, "avg_bars": 1.5 }` означает `50%`,
коэффициент `2` и полтора торговых дня. `{ "profit_percent": null, "profit_fraction": 0 }` сохраняет
неизвестную долю отчёта и известный нулевой execution result раздельно.
