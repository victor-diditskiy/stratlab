# Этап 1: API-слой с TanStack Query

> Цель: убрать размазанные по страницам `fetch()`/AbortController/ручное управление loading → перейти на декларативные хуки TanStack Query.

## Прогресс

- [x] **Шаг 1:** Установить `@tanstack/react-query`, добавить `QueryClientProvider` в `main.tsx`
  - [x] `npm install @tanstack/react-query`
  - [x] Создать `QueryClient` с `defaultOptions` (retry: 1, staleTime: 30s, refetchOnWindowFocus: false)
  - [x] Обернуть `<App>` в `<QueryClientProvider>`
- [x] **Шаг 2:** Создать `src/api/hooks.ts` + `src/api/hooks.test.ts`
  - [x] Реализовать: `useGeneralReports`, `useReports`, `useExecutions`, `useReportByExecution`, `useCapitalReport`, `useDeleteExecutions`, `queryKeys`
  - [x] Тесты: успешный ответ, пустой ответ, HTTP-ошибка для каждого хука
  - [x] `useReportByExecution` / `useCapitalReport` — null → нет запроса, есть ID → запрос
  - [x] `useDeleteExecutions` — DELETE + инвалидация кэша
  - [x] `queryKeys` — структура ключей кэша
- [x] **Шаг 3:** Создать `src/api/errors.ts` — класс `ApiError`
  - [x] Класс с полями `status: number`, `message: string`
- [x] **Шаг 4:** Перевести `ComparisonPage` на хуки
  - [x] Убраны `useState<reports>`, `useState<loading>`, `useAbortController`, `fetchReports`, `AbortError` check
  - [x] Добавлен `useGeneralReports(activeParamsString)` — авто-запрос при непустой строке
  - [x] `activeParamsString` обновляется при клике на кнопки поиска
- [x] **Шаг 5:** Перевести `CubePage` на хуки
  - [x] Ручной fetch + `loading`/`abortControllerRef` заменены на `useGeneralReports(activeParamsString)`
  - [x] `formatDatesForBackend` перенесена внутрь `CubePage` (inline-функция)
  - [x] `cachedReports` заменён на `fetchedReports` из хука
  - [x] `useEffect` на `fetchedReports` строит куб при получении данных
  - [x] Лоадер использует `isFetching` вместо `loading`
- [x] **Шаг 6:** Перевести `ReportsPage` на хуки
  - [x] `useState<reports>`, `useState<loading>`, `useAbortController` + `fetchReports` → `useReports(activeParamsString)`
  - [x] Синхронизация `fetchedReports` → локальный `reports` через `useEffect` (для совместимости с модалками)
  - [x] `isFetching` вместо `loading`
  - [x] Лоадер через `global-loader-overlay`
  - [x] `ReportsPage.test.tsx` обновлён: мок `useReports` вместо `global.fetch` + `QueryClientProvider`
- [x] **Шаг 7:** Перевести `ExecutionsPage` на хуки
  - [x] Основной список прогонов — `useExecutions(params)`
  - [x] Кнопка «Общий отчёт» — `useReportByExecution(execId)`
  - [x] Кнопка «Equity» — `useCapitalReport(execId)`
  - [x] Кнопка «Удалить» — `useDeleteExecutions()`
  - [x] Убрать 4 ручных `fetch()`
  - [x] Обновить `src/pages/ExecutionsPage.test.tsx`: заменить мок `useAbortController` на `QueryClientProvider`, замокать API-хуки
- [x] **Шаг 8:** Перевести `Scatter3DPage` на хуки
  - [x] Заменить ручной fetch на `useGeneralReports`
  - [x] Создать `src/pages/Scatter3DPage.test.tsx` с тестами
- [x] **Шаг 9:** Удалить `useAbortController` (больше не нужен)
  - [x] Удалить `src/hooks/useAbortController.ts`
  - [x] Удалить `src/hooks/useAbortController.test.ts`
  - [x] Убрать экспорт из `src/hooks/index.ts`
- [x] **Шаг 10:** Вынести `formatDatesForBackend` в `src/utils/api.ts`
  - [x] Создать единую функцию `buildSearchParams(filter: LabelFilterState): URLSearchParams`
  - [x] Заменить копипасту в `ComparisonPage`, `CubePage`, `ExecutionsPage`, `ReportsPage`, `Scatter3DPage`
  - [x] Включить туда же логику `limit`, `tsName`, `executionIDs`, форматирование дат
- [x] **Шаг 11:** Удалить ручные `setReports([])` / `setLoading` boilerplate
- [x] **Шаг 12:** Прогнать тесты, проверить сборку
  - [x] `npx tsc --noEmit` — без ошибок
  - [x] `npm test` — все тесты проходят (151)
  - [x] `npm run build` — сборка успешна

### Тесты

<details>
<summary>Тесты, которые нужно переписать</summary>

#### `src/hooks/useAbortController.test.ts` — удалить
Хук будет удалён, тест теряет смысл.

#### `src/pages/ExecutionsPage.test.tsx` — модифицировать
- Убрать мок `useAbortController` (хук удалён)
- Добавить обёртку `QueryClientProvider` в `memoryRouterWrapper`
- Мок API-хуков (`useExecutions`, `useReportByExecution`) через `vi.mock`

#### `src/pages/ReportsPage.test.tsx` — модифицировать
- То же самое: убрать мок `useAbortController`, добавить `QueryClientProvider`, замокать `useReports`

#### `src/pages/ComparisonPage.test.tsx` — создать
Текущего теста нет. После рефакторинга добавить минимальный smoke-тест.

</details>

<details>
<summary>Новые тесты</summary>

#### `src/api/hooks.test.ts` — создать
Тесты для API-хуков с моком `fetch`:

- `useGeneralReports` возвращает данные при успешном ответе
- `useGeneralReports` возвращает пустой массив при пустом ответе
- `useGeneralReports` пробрасывает `ApiError` при HTTP-ошибке
- `useExecutions` то же самое
- `useDeleteExecutions` вызывает `fetch` с DELETE-методом и инвалидирует кэш
- `useReportByExecution` не делает запрос при `null`
- `useReportByExecution` делает запрос при переданном ID

Пример структуры:

```typescript
import { renderHook, waitFor } from '@testing-library/react'
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { useGeneralReports } from './hooks'

const mockFetch = vi.fn()
global.fetch = mockFetch

function createWrapper() {
  const qc = new QueryClient({ defaultOptions: { queries: { retry: false } } })
  return ({ children }: { children: React.ReactNode }) =>
    <QueryClientProvider client={qc}>{children}</QueryClientProvider>
}

it('возвращает reports при успешном ответе', async () => {
  mockFetch.mockResolvedValueOnce({
    ok: true,
    json: async () => ({ reports: [{ id: '1', profit_percent: 10 }] }),
  })

  const params = new URLSearchParams()
  const { result } = renderHook(() => useGeneralReports(params), { wrapper: createWrapper() })

  // Запускаем refetch вручную (enabled: false)
  result.current.refetch()

  await waitFor(() => expect(result.current.isSuccess).toBe(true))
  expect(result.current.data).toHaveLength(1)
})
```

</details>

---

## Текущая ситуация

Каждая страница имеет свой boilerplate:

```
useState<Report[]>      → const [reports, setReports] = useState
useState(loading)       → const [loading, setLoading] = useState
useRef(AbortController) → abortControllerRef
fetch + try/catch       → ручной вызов
AbortError check        → if (err.name === 'AbortError') return
Обработка ошибок        → console.error + setReports([])
```

Повторён в: `ReportsPage`, `ExecutionsPage`, `ComparisonPage`, `CubePage`, `Scatter3DPage`.

---

## Целевая архитектура

### Слой 1: Типизированные хуки запросов

```typescript
// src/api/hooks.ts
import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { config } from '../config'
import type { GeneralReportItem, Execution, Report } from '../types'

export const queryKeys = {
  reports: (params: string) => ['reports', params] as const,
  executions: (params: string) => ['executions', params] as const,
  health: ['health'] as const,
}

export function useGeneralReports(params: URLSearchParams) {
  return useQuery({
    queryKey: queryKeys.reports('general:' + params.toString()),
    queryFn: async ({ signal }) => {
      const res = await fetch(`${config.apiBaseUrl}/api/v2/reports/general?${params}`, { signal })
      if (!res.ok) throw new ApiError(res.status, await res.text())
      const data = await res.json()
      return data.reports as GeneralReportItem[]
    },
    enabled: false,
  })
}

export function useExecutions(params: URLSearchParams) {
  return useQuery({
    queryKey: queryKeys.executions(params.toString()),
    queryFn: async ({ signal }) => {
      const res = await fetch(`${config.apiBaseUrl}/api/v1/executions?${params}`, { signal })
      if (!res.ok) throw new ApiError(res.status, await res.text())
      const data = await res.json()
      return data.executions as Execution[]
    },
    enabled: false,
  })
}

export function useDeleteExecutions() {
  const queryClient = useQueryClient()
  return useMutation({
    mutationFn: async (ids: string[]) => {
      const res = await fetch(`${config.apiBaseUrl}/api/v1/executions`, {
        method: 'DELETE',
        headers: { 'Content-Type': 'application/json' },
        body: JSON.stringify({ ids }),
      })
      if (!res.ok) throw new Error('Failed to delete executions')
      return res.json()
    },
    onSuccess: () => {
      queryClient.invalidateQueries({ queryKey: ['executions'] })
    },
  })
}
```

### Слой 2: QueryClientProvider в корне

```typescript
// src/main.tsx — добавляется
import { QueryClient, QueryClientProvider } from '@tanstack/react-query'

const queryClient = new QueryClient({
  defaultOptions: {
    queries: {
      retry: 1,
      staleTime: 30_000,
      refetchOnWindowFocus: false,
    },
  },
})

createRoot(document.getElementById('root')!).render(
  <QueryClientProvider client={queryClient}>
    <App />
  </QueryClientProvider>
)
```

### Слой 3: ApiError

```typescript
// src/api/errors.ts
export class ApiError extends Error {
  constructor(public status: number, message: string) {
    super(message)
    this.name = 'ApiError'
  }
}
```

---

## Что изменится на каждой странице

### ComparisonPage → хуки

```
Убирается:
  useState<GeneralReportItem[]> reports
  useState loading
  useAbortController
  fetchReports() целиком
  AbortError check
  ручной setReports([])

Добавляется:
  useGeneralReports(params) → { data, isLoading, refetch }
  refetch() вместо fetch()
  isLoading вместо loading
```

### ExecutionsPage → хуки

```
Убирается:
  4 ручных fetch() (executions + 3 отчёта по кнопке)
  useState<Execution[]> executions
  useState loading, generalReportLoading, capitalReportLoading
  
Добавляется:
  useExecutions(params) → { data, isLoading, refetch }
  useReportByExecution(execId) → { data, isLoading }
  useCapitalReport(execId) → { data, isLoading }
  useDeleteExecutions() → { mutate, isPending }
```

### CubePage → хуки

```
Убирается:
  loading state
  useAbortController
  ручной fetch + AbortError
  
Добавляется:
  useGeneralReports(params) → { data, isLoading }
  или useQuery с enabled, который запускается при нажатии "Построить куб"
```

### ReportsPage → хуки

```
Убирается:
  useAbortController
  useState(reports, loading)
  fetchReports целиком
  AbortError check

Добавляется:
  useReports(params) → { data, isLoading, refetch }
```

---

## Плюсы

- Убирает ~30% boilerplate кода с каждой страницы
- Кэширование + dedup одновременных запросов
- Автоматическая ревалидация после мутации
- AbortController под капотом
- DevTools для отладки кэша
- `staleTime` — не перезапрашивать актуальные данные

## Минусы

- Новая зависимость: `@tanstack/react-query` ~12kB gzipped
- Нужен `QueryClientProvider` в корне
- Рефакторинг 5+ страниц (лучше делать последовательно)
- Для запросов по кнопке — `enabled: false` + `refetch()`
