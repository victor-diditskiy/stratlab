# Архитектурные проблемы frontend/ (v2)

**Прогресс:** 🔴 7/7 исправлено | 🟡 13/13 исправлено | 🟢 6/6 исправлено | **Всего 26/26**

---

## 🔴 HIGH — приводят к потере данных, сломанному UX или падению

### 1. ✅ Двойное форматирование дат (Data Corruption Bug) ⚠️

**Статус:** 🔧 **Исправлено**

**Фикс:** `formatDatesForBackend` стал идемпотентным — проверяет, не оканчивается ли дата на `00:00:00 +0000 UTC`, и не добавляет суффикс повторно. Добавлено 9 тестов в `utils/api.test.ts`.

---

### 2. ✅ `CubePage.handleFilterChange` — double-write URL с потерей cube_labels

**Статус:** 🔧 **Исправлено**

**Фикс:** `cubeLabels` добавлено в `LabelFilterState`, `writeToURL` в `useFilterState` сам пишет `cube_labels` в URL. Из CubePage удалены `useSearchParams`, ручной `setSearchParams`, `setCubeLabels`. Оба хендлера (handleFilterChange, handleCubeLabelChange) вызывают только `setLabelFilter`.

---

### 3. ✅ Три разных кодера `LabelFilterState → params`

**Статус:** 🔧 **Исправлено**

**Фикс:** CubePage inline encoder удалён при фиксе #2. `filterToSearch` удалён вместе с `filterTransfer` при фиксе #5. Осталось 2 кодера с разным назначением: `buildSearchParams` (API) и `writeToURL` (URL).

---

### 4. ✅ `openReport` открывает `/reports?ids=...`, но ReportsPage игнорировал параметр (Dead Feature)

**Статус:** 🔧 **Исправлено**

**Фикс:** ReportsPage теперь читает `ids` из URL через `useSearchParams()` и передаёт их в API-запрос при инициализации. Если URL содержит `?ids=["report-id"]`, ReportsPage автоматически загружает отчёт по этому ID. При нажатии «Найти» переключается на фильтр.

**Где:** `modules/ReportComparisonModule.ts:81-83` (openReport) → `pages/ReportsPage.tsx` (теперь читает ids)

**Что было:** `openReport(reportId)` вызывал `window.open('/reports?ids=' + reportId)`, но ReportsPage никогда не читал параметр `ids` из URL.

**Влияние:** Функция `openReport` есть в контекстном меню CubePage, но при клике открывалась пустая страница.

---

### 5. ✅ `filterTransfer` — overengineering

**Статус:** 🔧 **Исправлено**

**Фикс:** `filterTransfer.ts` удалён. NavMenu переведён на `useLocation()`. `useFilterState` больше не вызывает `setCurrentFilter`. Добавлено 9 тестов в `NavMenu.test.tsx`.

---

### 6. ✅ Отсутствие error boundaries

**Статус:** 🔧 **Исправлено**

**Фикс:** Добавлены Error Boundaries через `react-error-boundary`:
- Глобальный (весь App) — `FullPageErrorFallback` с кнопками «Попробовать снова» и «На главную»
- Страничные (CubePage, Scatter3DPage) — `ToastErrorFallback`: toast с ошибкой + кнопка «Показать trace» + копирование trace + закрытие
- Sidebar (NavMenu) остаётся жив при падении страницы
- Файлы: `components/ErrorFallback.tsx`, обновлены `App.tsx` и `App.css`

---

### 7. ✅ Встроенный fetch в DealsModal vs useDeals хук

**Статус:** 🔧 **Исправлено**

**Фикс:** Добавлен хук `useDeals` в `api/hooks.ts` — использует `apiFetch<T>` (единая обработка ошибок, AbortSignal), нормализует `deal_type → type`, кэширует с `staleTime: Infinity` (данные сделок неизменны). DealsModal переведён с ручного `useEffect` + `fetch()` на `useDeals(executionId)`. Удалены лишние `useState` (deals, loading, error) — состояние управляется React Query.

---

## 🟡 MIDDLE — сложность поддержки, неконсистентное поведение

### 1. ✅ `filterKey` коллизия — ComparisonPage и Scatter3DPage пишут в одно хранилище

**Статус:** 🔧 **Исправлено**

**Фикс:** Пропс `filterKey` переименован в `storageKey` во всех страницах:

| Page | useFilterState | storageKey | Результат |
|------|---------------|------------|-----------|
| ExecutionsPage | `'executions'` | `"executions"` | ✅ совпадает |
| ReportsPage | `'reports'` | `"reports"` | ✅ совпадает |
| ComparisonPage | `'comparison'` | `"comparison"` | ✅ совпадает |
| CubePage | `'cube'` | `"cube"` | ✅ совпадает |
| Scatter3DPage | `'scatter'` | `"scatter"` | ✅ совпадает |

Каждая страница теперь использует уникальный ключ, совпадающий с `useFilterState`. Коллизия устранена.

---

### 2. ✅ `useLabels` — не использует React Query (5 страниц × 3 запроса = 15 лишних запросов при навигации)

**Статус:** 🔧 **Исправлено**

**Фикс:** `useLabels` переписан с `useEffect` + `fetch()` на композицию 3 React Query хуков: `useExecutionLabels`, `useTradingSystems`, `useLabelValues`. Каждый с `staleTime: 5 * 60 * 1000`. При навигации между страницами запросы выполняются только один раз — React Query кэширует данные глобально.

---

### 3. ✅ `MaxLabels` enforcement — неполный

**Статус:** 🔧 **Исправлено**

**Фикс:** Добавлена проверка `maxLabels` в `handleApplySavedFilter` и `handleApplyStandardFilter` — при превышении лимита параметры обрезаются (slice первых N). `maxLabels={3}` передаётся только с CubePage, где требуется строго 3 оси.

---

### 4. ✅ Корневой компонент всё ещё God-компонент

**Статус:** 🔧 **Исправлено**

**Фикс:** Вся бизнес-логика вынесена в специализированные хуки:

| Хук | Что вынесено |
|-----|-------------|
| `useLabelAutocomplete` | Логика автокомплита меток (6 useState, inline onLabelSearchChange, handleSelectLabel, handleToggleLabelValue) |
| `useDateMultiselect` | Логика дат (6 useState, 2 useEffect, 2 useMemo, handleSelectDate, handleApplyDate) |
| `useSavedFilters` | Логика кастомных фильтров (7 useState, useMemo, useEffect, 6 хендлеров) |
| `useTsAutocomplete` | Логика автокомплита ТС (showTsDropdown, tsSearch, handleSelectTS, handleRemoveTS) |
| `useExecutionId` | Логика Execution ID (executionIDSearch, handleRemoveExecutionID) |
| `useEnterHandler` | Глобальный Enter handler (useEffect) |

`handleAddFilter` разбит на 3 чистые функции по ответственности: `handleAddTsFilter`, `handleAddExecutionIdFilter`, `handleAddLabelFilter`. MultiFilter уменьшен с ~520 до ~350 строк, из которых ~200 — JSX.

---

### 5. ✅ `buildSearchParams` vs `filterToSearch` — дублирование

**Статус:** 🔧 **Исправлено**

**Фикс:** `filterToSearch` удалён вместе с `filterTransfer.ts` (фикс #5). Остался только `buildSearchParams` для API и `writeToURL` для URL — два кодера с разными назначениями.

---

### 6. ✅ `CubePage` filter sync — побочный эффект в onChange

**Статус:** 🔧 **Исправлено**

**Фикс:** Исправлено вместе с проблемой #2. `handleFilterChange` теперь только вызывает `setLabelFilter`. Ручное конструирование URL и `setSearchParams` удалены.

---

### 7. ✅ `StandardFiltersModal` — нестандартный эффект

**Статус:** 🔧 **Исправлено**

**Фикс:** Создан хук `useScenarioFilters(opts?: { enabled?: boolean })` в `api/hooks.ts` с `staleTime: 30_000`. Замена `useEffect` + `fetch()` на React Query. Удалён guard `standardFilters.length > 0`. Убраны 3 `useState` из MultiFilter (standardFilters, setStandardFilters, setStandardFiltersLoading). Запрос только при открытии модалки (через `enabled: showStandardFilters`).

---

### 8. ✅ Дублирование модального UI

**Статус:** 🔧 **Исправлено**

**Фикс:** Создан общий компонент `ModalShell.tsx`, инкапсулирующий overlay, content wrapper, header с close-кнопкой, stopPropagation и закрытие по Escape. Все 8 модальных компонентов переведены на `<ModalShell>`. Удалены дублирующиеся `useEffect` на Escape (4 штуки: DealsModal, ConfigModal, CapitalReportModal, DealsReportModal).

**Решение:** Общий компонент `<ModalHeader>` или `<ModalShell>`.

---

### 9. ✅ Дублирование Health Check

**Статус:** 🔧 **Исправлено**

**Фикс:** Создан хук `useHealth` в `api/hooks.ts` с `refetchInterval: 5000`. App.tsx заменён с ручного `useEffect` + `setInterval` + `fetch()` на `useHealth()`.

---

### 10. ✅ Тип `data: string | object` в Report

**Статус:** 🔧 **Исправлено**

**Фикс:** `data` изменён с `string | object` на `unknown`. Добавлена типобезопасная утилита `parseReportData<T>(data)` в `utils/api.ts`. Дублирующийся парсинг заменён на `parseReportData` в `ReportsPage.tsx` и `api/hooks.ts`.

---

### 11. ✅ `LabelAutocomplete` onChange — бизнес-логика пропсом

**Статус:** 🔧 **Исправлено**

**Фикс:** Создан хук `useLabelAutocomplete` в `hooks/useLabelAutocomplete.ts`, который инкапсулирует всё состояние и обработчики автокомплита (labelSearch, selectedLabel, showLabelDropdown, showLabelValueDropdown, labelValue, selectedValues, handleLabelSearchChange, handleSelectLabel, handleToggleLabelValue, resetLabelState). Inline-функция `onLabelSearchChange` в MultiFilter заменена на `labelAutocomplete.handleLabelSearchChange`. Логика поиска метки и синхронизации selectedValues вынесена из JSX в хук.

---

### 12. ✅ DateMultiselect — props drilling с дублированием в корне

**Статус:** 🔧 **Исправлено**

**Фикс:** Создан хук `useDateMultiselect` в `hooks/useDateMultiselect.ts`, инкапсулирующий всё состояние дат (searchValue, showDropdown, selectedDates, filteredDates, onSearchChange, onShowDropdown, onSelectDate, onApply). Из MultiFilter удалены: 6 useState, 2 useEffect синхронизации, 2 useMemo (dateSorted), handleSelectDate (36 строк), handleApplyDate (18 строк) — всего ~70 строк. Вместо этого 2 вызова хука: `const dateFrom = useDateMultiselect({direction:'from',...})` + `const dateTo = useDateMultiselect({direction:'to',...})`. Также удалён неиспользуемый пропс `labelValuesMap` из `DateMultiselectProps`.

---

### 13. ✅ LabelAutocomplete — massive props drilling (20 пропсов)

**Статус:** 🔧 **Исправлено**

**Фикс:** Все 20 пропсов LabelAutocomplete заменены на один объект `labelAutocomplete`, возвращаемый хуком `useLabelAutocomplete`. MultiFilter.tsx больше не управляет label-состоянием вручную — удалены `selectedLabel`, `labelSearch`, `showLabelDropdown`, `showLabelValueDropdown`, `labelValue`, `selectedValues` (6 useState), встроенные хендлеры `handleSelectLabel`, `handleToggleLabelValue` и inline `onLabelSearchChange` (3 функции). Вместо этого `const labelAutocomplete = useLabelAutocomplete({...})` + `<LabelAutocomplete {...labelAutocomplete} />`.

---

## 🟢 LOW — мёртвый код, косметика, низкое влияние (✅ ВСЁ ИСПРАВЛЕНО)

### 1. ✅ Unused `ExecutionLabel` тип

**Статус:** 🔧 **Исправлено**

**Фикс:** Интерфейс `ExecutionLabel` удалён из `types.ts`.

---

### 2. ✅ `onMaxLabelsError` — мёртвый код на Scatter3DPage

**Статус:** 🔧 **Исправлено**

**Фикс:** Удалён проп `onMaxLabelsError` из `Scatter3DPage.tsx`.

---

### 3. ✅ `ExtendedFilters` — неиспользуемый пропс

**Статус:** 🔧 **Исправлено**

**Фикс:** Интерфейс `LabelFilterProps` удалён из `types.ts` (наследие удалённого `LabelFilter.tsx`).

---

### 4. ✅ Page index.ts — пустой или избыточный

**Статус:** 🔧 **Исправлено**

**Фикс:** `App.tsx` переведён на barrel-импорт из `'./pages'`. Добавлен `GraphExample` в `pages/index.ts`. `NavMenu` и `ErrorFallback` добавлены в `components/index.ts`.

---

### 5. ✅ `console.log` в продакшн-коде

**Статус:** 🔧 **Исправлено**

**Фикс:** `console.log` удалён из `CubePage.tsx` и `Scatter3DPage.tsx` (заменены на `() => {}`).

---

### 6. ✅ Смешанный импорт из `../components` и прямых путей

**Статус:** 🔧 **Исправлено**

**Фикс:** `App.tsx` импортирует все компоненты через barrel (`'./components'`, `'./pages'`). `NavMenu` и `ErrorFallback` добавлены в `components/index.ts`.
