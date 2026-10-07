# Документация Frontend — Matador

## Контекст

Подготовка пакета документации для проекта finam-downloader (frontend). Приложение называется **Matador**.

---

# Часть 1: Документация Frontend

## 1. Общее описание

**Matador** — веб-приложение для анализа результатов торговых стратегий. Позволяет:
- Просматривать прогон (execution) торговых систем
- Фильтровать отчёты по меткам, названию ТС, execution ID
- Сравнивать метрики нескольких отчётов
- Строить 3D-кубы данных (аналитика)
- Просматривать графики (цена/капитал)

**Стек:** React + TypeScript + Vite + react-router-dom

**Точка входа:** `src/main.tsx`

---

## 2. Структура проекта

```
frontend/src/
├── main.tsx              # Точка входа, BrowserRouter
├── App.tsx               # Основной компонент, маршрутизация, страницы
├── App.css / index.css   # Стили
├── config.ts             # Конфигурация (apiBaseUrl)
├── types.ts              # Основные типы данных
├── components/           # Переиспользуемые компоненты
├── modules/              # Бизнес-логика (hooks, утилиты)
├── pages/                # Отдельные страницы
└── utils/                # Вспомогательные функции
```

---

## 3. Страницы

### 3.1 Главная (`/`)

Простой шаблон без фильтра. Точка входа в приложение.

### 3.2 Прогоны (`/executions`)

Страница для работы с прогонами торговых систем.

**Функциональные возможности:**
- Загрузка и отображение списка прогонов
- Фильтрация прогонов по меткам (labels)
- Фильтрация по значениям меток (label_values)
- Фильтрация по названию торговой системы (ts_name)
- Выбор個別ного прогона через чекбокс
- Функция "Выбрать все" / "Снять выбор"
- Массовое удаление выбранных прогонов
- Отображение базовых данных: id, ts_name, даты, количество сделок, прибыль
- Пагинация с выбором лимита (50-1000)
- Синхронизация состояния фильтров с URL

### 3.3 Отчёты (`/reports`)

Основная страница для работы с отчётами прогонов.

**Функциональные возможности:**
- Загрузка и отображение списка отчётов
- Фильтрация по меткам (labels)
- Фильтрация по значениям меток (label_values)
- Фильтрация по названию торговой системы (ts_name)
- Фильтрация по execution ID (id прогона)
- Поиск отчётов по списку ID (параметр `ids`)
- Выбор типа отчёта: general, deals_list, capital, div_dispersion
- Пагинация с выбором лимита
- Таблица отчётов с колонками: ID, Execution ID, Название ТС, Тип отчёта, Дата создания
- Копирование ID отчёта в буфер обмена (иконка)
- Копирование Execution ID в буфер обмена (иконка)
- Открытие модального окна с данными отчёта (JSON)
- Открытие модального окна с конфигом (idempotency_key)
- Добавление отчёта в список сравнения
- Синхронизация состояния фильтров с URL

### 3.4 Сравнение отчётов (`/analytics/comparison`)

Страница для сравнения метрик нескольких отчётов в табличном виде.

**Функциональные возможности:**
- Загрузка списка отчётов с фильтрацией
- Выбор типа отчёта для сравнения (general)
- Переключение источника данных: All / Long / Short
- Таблица сравнения метрик (41 метрика)
- Цветовая индикация положительных (зелёный) и отрицательных (красный) значений
- Группировка метрик по категориям (7 групп)
- Регулировка масштаба таблицы (slider 10-200%)
- Сохранение масштаба в localStorage
- Удаление колонок из сравнения
- Просмотр конфига (idempotency_key) для каждого отчёта
- Кнопка "Выбрано для сравнения" — загрузка отчётов из localStorage

**Метрики для сравнения:**
- Проценты: profit%, commission%, slippage%, MFE%, MAE%
- Абсолютные: profit, commission, slippage, MFE, MAE, annual/monthly return
- Сделки: deal_count, avg_profit, avg_profit%
- Выигрыши: win_count, win%, total_win_profit, avg_win_profit, avg_win%, max_consecutive_wins
- Убытки: lose_count, lose%, total_loss, avg_loss, avg_loss%, max_consecutive_losses
- Просадка: max_drawdown, max_drawdown_date, max_drawdown%, fixed_max_drawdown
- Коэффициенты: profit_factor, recovery_factor, win_rate, sharpe_ratio, sortino_ratio

### 3.5 3D-Куб (`/analytics/cube`)

Интерактивный куб для анализа данных по трём измерениям.

**Функциональные возможности:**
- Выбор метки для оси X (параметры)
- Выбор метки для оси Y (параметры)
- Выбор метки для оси Z (параметры)
- Выбор метрик для отображения в ячейках
- Построение матрицы данных
- Тепловая карта с цветовой шкалой (красный → белый → зелёный)
- Фильтрация данных по меткам
- Сохранение конфигурации фильтров
- Загрузка сохранённых фильтров
- Контекстное меню по клику на ячейку
- Интерактивная навигация по кубу

### 3.6 Графики (`/graph_example`)

Демонстрационная страница с примерами графиков.

**Функциональные возможности:**
- График цены (LightweightChart)
- График кривой капитала (CapitalChart)
- Интерактивность графиков (zoom, pan)
- Загрузка данных из отчётов

---

## 4. Компоненты

### 4.1 Фильтры

| Компонент | Файл | Описание |
|-----------|------|----------|
| LabelFilter | `components/LabelFilter.tsx` | **[DEPRECATED]** Базовый UI для выбора меток |
| MultiFilter | `components/MultiFilter.tsx` | Расширенный фильтр: метки, значения, TS name, execution ID, сохранение/загрузка фильтров, куб |

### 4.2 Модальные окна

| Компонент | Файл | Описание |
|-----------|------|----------|
| ReportModal | `components/ReportModal.tsx` | Показывает JSON-данные отчёта |
| ConfigModal | `components/ConfigModal.tsx` | Показывает разобранный idempotency_key |

### 4.3 Графики

| Компонент | Файл | Описание |
|-----------|------|----------|
| LightweightChart | `components/charts/LightweightChart.tsx` | Обёртка над lightweight-charts |
| CapitalChart | `components/charts/CapitalChart.tsx` | График кривой капитала |
| GraphExample | `pages/GraphExample.tsx` | Пример использования графиков |

---

## 5. Модули

### 5.1 ReportComparisonModule (`modules/ReportComparisonModule.ts`)

Управление списком отчётов для сравнения (localStorage).

**Функции:**
- `useComparisonReportIds()` — хук для работы с ID в localStorage
- `addToComparison(ids, setIds, newId)` — добавить ID
- `removeFromComparison(ids, setIds, id)` — удалить ID
- `addAndGoToComparison(ids, setIds, newId, search)` — добавить и перейти
- `isInComparison(ids, id)` — проверить наличие
- `openReport(id, baseUrl)` — открыть отчёт

### 5.2 savedFilters (`utils/savedFilters.ts`)

CRUD для сохранённых фильтров в localStorage.

**Функции:**
- `getSavedFilters()` — получить все фильтры
- `getSavedFiltersForKey(key)` — фильтры по ключу
- `saveFilter(key, name, filter, cubeLabels)` — сохранить фильтр
- `updateFilterName(id, name)` — обновить имя
- `deleteFilter(id)` — удалить фильтр

---

## 6. Типы данных (types.ts)

| Тип | Описание |
|-----|----------|
| `LabelFilterState` | Состояние фильтра: labels, labelValues, tsName, executionID |
| `ExecutionLabel` | Метка: id, name, created_at |
| `SavedFilter` | Сохранённый фильтр |
| `Report` | Отчёт: id, execution_id, ts_name, report_type, data |
| `Execution` | Прогон: id, ts_name, from_date, to_date, total_deals, profit_rel |
| `GeneralReportData` | Метрики: profit, commission, drawdown, sharpe, sortino и др. |
| `DealReportItem` / `DealListReportData` | Данные о сделках |
| `CapitalReportData` / `CapitalPoint` | Кривая капитала |

---

## 7. API-эндпоинты

| Эндпоинт | Описание |
|----------|----------|
| `/api/v1/executions` | Список прогонов |
| `/api/v1/execution_labels` | Доступные метки |
| `/api/v1/label_values` | Значения меток |
| `/api/v1/available-trading-systems` | Доступные ТС |
| `/api/v1/reports` | Отчёты с фильтрами |
| `/api/v1/reports/:id` | Конкретный отчёт |

**Параметры фильтрации отчётов:**
- `labels` — имена меток
- `label_values` — метки со значением (format: `name:value`)
- `ts_name` — название ТС
- `execution_id` — ID прогона
- `ids` — список ID отчётов
- `report_type` — тип отчёта (general, deals_list, capital, div_dispersion)
- `limit` — лимит результатов

## 8. Контракт метрик отчётов (t67-v1)

Числовые метрики в general/execution responses nullable: `null` означает неизвестное или
математически неопределённое значение, а `0` — измеренный ноль. Доли API передаются как fractions:
`0.5` отображается как `50.00%`; UI не определяет единицы по magnitude. Canonical field имеет
приоритет над legacy alias по наличию свойства, в том числе при явном `null`.

Ключевые поля: `profit_fraction` — доля прибыли execution; `profit_percent` — прибыль отчёта /
начальный капитал; `payoff_ratio` — отношение среднего выигрыша к среднему убытку; `win_percent` —
частота побед; `avg_bars`/`median_bars` — торговые дни и допускают дробные значения. `win_rate` остаётся
deprecated alias для `payoff_ratio`, а не частотой побед. `math_expectation` удалён; используйте
`avg_profit`.

Responses содержат `metrics_contract_version`, `metrics_context`, `metrics_provenance` и
`unavailable_reasons` для воспроизводимости и объяснения NULL. Полная матрица формул и единиц:
[`report-metrics-contract.md`](../../docs/trading_system/report-metrics-contract.md); rollout boundary:
[`report-metrics-rollout.md`](../../docs/trading_system/report-metrics-rollout.md).

---

# Версия

Дата: 2026-06-22
Приложение: Matador


{"avg_loss": -34117.87498514675, "win_rate": 1.0874808844419428, "total_mae": -2008570.2028999995, "total_mfe": 3240368.9195, "win_count": 40, "avg_profit": 7776.484926190763, "deal_count": 68, "lose_count": 28, "total_loss": -955300.4995841089, "win_percent": 58.82352941176471, "lose_percent": 41.17647058823529, "max_drawdown": 88718.78051700036, "sharpe_ratio": -0.2977452009350349, "total_profit": 528800.9749809719, "annual_return": 52.36066964709374, "profit_factor": 1.5535441206313472, "sortino_ratio": -0.5441846432505759, "avg_win_profit": 37102.536864127025, "monthly_return": 3.5215216656285575, "profit_percent": 81.35399615091875, "total_slippage": 187221.03379999995, "avg_win_percent": 2.5954362015329853, "recovery_factor": 5.960417533913721, "avg_loss_percent": -2.6706416436459564, "total_commission": 410300.883619028, "total_win_profit": 1484101.474565081, "max_drawdown_date": "2025-01-20T03:00:00+03:00", "total_mae_percent": -309.0108004461538, "total_mfe_percent": 498.5182953076923, "avg_profit_percent": 0.42705120645930394, "fixed_max_drawdown": 13.649043156461593, "max_consecutive_wins": 9, "max_drawdown_percent": 14.116137929267891, "fixed_recovery_factor": 38742.71397043918, "max_consecutive_losses": 10, "total_slippage_percent": 28.803235969230762, "fixed_max_drawdown_date": "2025-01-20T03:00:00+03:00", "total_commission_percent": 63.12321286446585, "max_drawdown_date_percent": "0001-01-01T00:00:00Z"}
