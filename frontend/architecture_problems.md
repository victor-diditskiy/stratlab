# Архитектурные проблемы frontend

## 1. Нет API-слоя — `fetch()` размазан по всем страницам

Каждая страница самостоятельно создаёт `fetch()`, обрабатывает ошибки, парсит JSON. Один и тот же паттерн повторяется в 6+ местах:

- `ExecutionsPage.tsx:143,178,331,364`
- `ComparisonPage.tsx:171`
- `CubePage.tsx:340`
- `ReportsPage.tsx:140`
- `Scatter3DPage.tsx:79`
- `App.tsx:28`
- `hooks/useLabels.ts:34-36`

Нет централизованной обработки ошибок, таймаутов, ретраев, единого формата ответа.

## 2. MultiFilter — God Component (1013 строк)

Компонент пытается делать всё:
- Выбор меток (label) с автокомплитом
- Выбор значений с чекбоксами
- Выбор дат (date_from/date_to) с отдельным UI
- Выбор TS (trading system) с автокомплитом
- Ввод Execution ID
- Сохранённые фильтры
- maxLabels для CubePage
- CubeLabels

Нарушает Single Responsibility. Любое изменение в любой фиче рискует сломать остальное.

## 3. `formatDatesForBackend` — копипаста

Одна и та же функция форматирования дат перед отправкой на API существует в двух местах:
- `pages/CubePage.tsx:6-16`
- `pages/ComparisonPage.tsx:7-17`

## 4. URL как единственное хранилище состояния

Состояние фильтров (`parameters`, `tsName`, `executionIDs`) сериализуется в URL search params. Каждая страница на mount читает URL, при изменении — пишет в URL. Это создаёт:

- Жёсткую связку URL ↔ состояние
- Необходимость парсить и форматировать даты (RFC) на каждой странице
- Потерю состояния при навигации без URL-синхронизации

## 5. Типы-дубликаты

- `GeneralReportItem` (v2 flat response, 230 полей) и `GeneralReportData` (v1 data field, 42 поля) — почти одно и то же
- `DealItem` (18 полей) и `DealReportItem` (20 полей) — дублирование
- `ComparisonSource` (`'all' | 'long' | 'short'`) определён в `types.ts`, мог быть локальным

## 6. ReportComparisonModule — гибрид хука и утилит

- `useComparisonReportIds` — хук (читает localStorage)
- `addToComparison`, `removeFromComparison`, `openReport` — функции, которые снова читают localStorage напрямую и принимают `ids`/`setIds` как параметры
- Двойной источник истины: и React state, и localStorage

## 7. LabelFilter и MultiFilter — два параллельных компонента

`LabelFilter.tsx` — старый простой фильтр. `MultiFilter.tsx` — новый, который его заменил. Но `LabelFilter` по-прежнему существует и экспортируется из `components/index.ts`. Создаёт путаницу.

## 8. Нет изоляции API-эндпоинтов

Эндпоинты разбросаны по коду строковыми литералами:

```
/api/v1/reports
/api/v2/reports/general
/api/v1/executions
/api/v1/health
/api/v1/execution_labels
/api/v1/available-trading-systems
/api/v1/label_values
/api/v1/scenario-filters
```

Нет единого места, где можно увидеть все доступные эндпоинты или сменить base URL.
