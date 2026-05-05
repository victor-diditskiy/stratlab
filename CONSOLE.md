# Консольное приложение Matador

TUI-приложение на BubbleTea для загрузки цен акций и расчёта SMA.

## Экраны

```
ScreenMainMenu ──────────────────────────────┐
    │                                        │
    ├── CommandPriceLoad ──► ScreenTickers ──┤
    │                           │            │
    │                           ├──► ScreenDates ───────────────────────┐
    │                           │            │                         │
    │                           │            └──► ScreenManualDates    │
    │                           │                         │            │
    │                           ▼                         │            │
    │                    ScreenPriceLoadingConfirm ◄─────┘            │
    │                           │                                     │
    │                           ▼                                     │
    │                    ScreenProgress ──► ScreenResult ────────────┤
    │                                                             │    │
    ├── CommandSMA ──► ScreenSMA ◄────────────────────────────────┘    │
    │                                                                     │
    ├── CommandMomentum ──► ScreenMomentum ◄────────────────────────────┤
    │                                                                        │
    ├── CommandTradingDates ──► ScreenTradingDates ───────────────────────┤
    │                                                                        │
    └── CommandTradingSystems ──► ScreenTradingSystems ────────────────────┤
                                      │                                    │
                                      ▼                                    │
                              ScreenTradingSystemsConfirm ────────────────┘
```

| Экран | Описание |
|-------|----------|
| `ScreenMainMenu` | Главное меню с выбором команды |
| `ScreenTickers` | Выбор: все тикеры / ручной выбор / торговые даты |
| `ScreenManualTickers` | Ручной выбор тикеров из списка |
| `ScreenDates` | Выбор пресета дат |
| `ScreenManualDates` | Ручной ввод диапазона дат |
| `ScreenTradingDates` | Расчёт торговых дат |
| `ScreenSMA` | Расчёт SMA |
| `ScreenMomentum` | Расчёт Momentum |
| `ScreenPriceLoadingConfirm` | Подтверждение запуска загрузки |
| `ScreenProgress` | Отображение прогресса загрузки |
| `ScreenResult` | Результаты загрузки |
| `ScreenTradingSystems` | Выбор торговой системы (MomentumTS, SimpleTS) |
| `ScreenTradingSystemsConfirm` | Подтверждение запуска ТС с датами и тикерами |

## Логика переходов

### Главное меню → Экран тикеров

```go
// menu/menu.go:67
case key.Matches(msg, Keys.Enter):
    selectedCommand := m.items[m.selected].Command
    setter.SetCommand(selectedCommand)

    switch selectedCommand {
    case common.CommandPriceLoad:
        setter.SetScreen(common.ScreenTickers)
    case common.CommandSMA:
        return func() tea.Msg { return sma.SMASelectedMsg{} }
    case common.CommandMomentum:
        setter.SetScreen(common.ScreenMomentum)
    case common.CommandTradingDates:
        setter.SetScreen(common.ScreenTradingDates)
    }
```

### Экран тикеров

```go
// matador/tickers.go:50
func (s *TickerScreen) handleEnter() (tea.Model, tea.Cmd) {
    switch s.selected {
    case 0: // Все тикеры
        tickers, _ := s.model.LoadAllTickers()
        s.model.SelectedTickers = tickers
        s.model.Screen = common.ScreenDates
    case 1: // Ручной выбор
        s.model.Screen = common.ScreenManualTickers
    case 2: // Торговые даты
        s.model.Screen = common.ScreenTradingDates
    }
    return s.model, nil
}
```

### Экран дат → Подтверждение

После выбора дат происходит проверка текущей команды (`m.Command`) для определения следующего шага:

```go
// matador/dates.go:69
func (s *DatesScreen) proceedToConfirmation() (tea.Model, tea.Cmd) {
    from, to := s.getDateRange()
    s.model.From = &from
    s.model.To = &to

    // Если выбрана команда ТС - переходим на экран подтверждения ТС
    if s.model.Command == common.CommandTradingSystems {
        s.model.SetScreen(common.ScreenTradingSystemsConfirm)
        return s.model, nil
    }

    // Иначе - стандартный поток загрузки цен
    s.model.SetScreen(common.ScreenPriceLoadingConfirm)
    return s.model, nil
}
```

## Механика переключения экранов

### 1. Нажатие клавиши

Пользователь нажимает клавишу → BubbleTea отправляет `tea.KeyMsg` в `Model.Update()`:

```go
// model.go:131
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        switch m.Screen {
        case common.ScreenMainMenu:
            cmd := m.MainMenu.Update(msg, m)
            return m, cmd
        case common.ScreenTickers:
            return m.TickerScreen.Update(msg)
        // ...
        }
    }
}
```

### 2. Экран обрабатывает событие

Экран меняет `model.Screen` — это и есть переключение:

```go
s.model.Screen = common.ScreenDates  // Одинокая строка — и экран переключён
```

### 3. View() рендерит текущий экран

BubbleTea автоматически вызывает `View()` после каждого `Update()`:

```go
// model.go:201
func (m *Model) View() string {
    switch m.Screen {
    case common.ScreenMainMenu:
        content = m.MainMenu.View()
    case common.ScreenTickers:
        content = m.TickerScreen.View()
    // ...
    }
    return content
}
```

### Диаграмма последовательности

```
Пользователь
    │
    ▼
tea.Model.Update(tea.KeyMsg)
    │
    ├──► Экран.Update(tea.KeyMsg)
    │         │
    │         ▼
    │    m.Screen = NEW_SCREEN  ← Переключение
    │         │
    │         ▼
    │    return m, tea.Cmd
    │
    ▼
tea.Model.View()  ← BubbleTea вызывает автоматически
    │
    ▼
Рендерится новый экран (по m.Screen)
```

### Ключевой вывод

**Переключение экрана = одна строка `m.Screen = newScreen`.** Вся магия BubbleTea — в автоматическом перерендере после каждого Update.

## Как добавить новый экран

### 1. Добавить константу в common.Screen

```go
// internal/console/common/types.go
const (
    ScreenMainMenu Screen = iota
    // ...
    ScreenMyNew  // Добавить новый экран
)
```

### 2. Добавить команду в common.Command (опционально)

Если нужен особый поток после экрана дат, добавляем команду:

```go
// internal/console/common/types.go
type Command int

const (
    CommandNone Command = iota
    CommandPriceLoad
    // ...
    CommandMyNew  // Новая команда
)
```

Команда используется для определения下一步 после выбора дат:

### 2. Создать файл экрана

Экран должен реализовать интерфейс `tea.Model`:

```go
// internal/console/matador/my_new_screen.go
package matador

import tea "github.com/charmbracelet/bubbletea"

type MyNewScreen struct {
    model    *Model
    selected int
    options  []string
}

func NewMyNewScreen(m *Model) *MyNewScreen {
    return &MyNewScreen{
        model:    m,
        selected: 0,
        options:  []string{"Опция 1", "Опция 2"},
    }
}

// Init реализует tea.Model
func (s *MyNewScreen) Init() tea.Cmd {
    return nil
}

// Update реализует tea.Model (важно: tea.Msg, не tea.KeyMsg!)
func (s *MyNewScreen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case tea.KeyMsg:
        switch {
        case key.Matches(msg, common.Keys.Up):
            s.selected = max(0, s.selected-1)
        case key.Matches(msg, common.Keys.Down):
            s.selected = min(len(s.options)-1, s.selected+1)
        case key.Matches(msg, common.Keys.Enter):
            return s.handleEnter()
        case key.Matches(msg, common.Keys.Back):
            s.model.Screen = common.ScreenMainMenu  // Возврат
            return s, nil  // ✅ Возвращаем s, не s.model
        }
    }
    return s, nil  // ✅ Всегда возвращаем s
}

func (s *MyNewScreen) handleEnter() (tea.Model, tea.Cmd) {
    switch s.selected {
    case 0:
        s.model.Screen = common.ScreenNextScreen  // Переход
    case 1:
        s.model.Screen = common.ScreenMainMenu    // Возврат
    }
    return s.model, nil
}

func (s *MyNewScreen) View() string {
    header := lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("86")).Render("Новый экран")
    help := lipgloss.NewStyle().Foreground(lipgloss.Color("240")).Render("↑↓ выбор, Enter подтвердить, B/Q назад")

    var options []string
    for i, opt := range s.options {
        if i == s.selected {
            options = append(options, common.SelectedStyle.Render(fmt.Sprintf("▶ %s", opt)))
        } else {
            options = append(options, common.InactiveStyle.Render(fmt.Sprintf("  %s", opt)))
        }
    }

    return fmt.Sprintf("%s\n\n%s\n\n%s", header, joinLines(options), help)
}
```

### 3. Добавить поле в Model

```go
// internal/console/matador/model.go
type Model struct {
    // ...
    MyNewScreen *MyNewScreen
}
```

### 4. Инициализировать в NewModel

```go
// internal/console/matador/model.go
func NewModel(...) *Model {
    m := &Model{
        // ...
    }
    m.MyNewScreen = NewMyNewScreen(m)
    return m
}
```

### 5. Добавить обработку в Update и View

```go
// model.go Update()
case common.ScreenMyNew:
    return m.MyNewScreen.Update(msg)

// model.go View()
case common.ScreenMyNew:
    content = m.MyNewScreen.View()
```

### 6. Добавить переход из другого экрана

```go
// В каком-то другом экране
s.model.Screen = common.ScreenMyNew
```

## Обработка Escape

Глобальный обработчик в `Model.Update`:

```go
// model.go:155
if msg.Type == tea.KeyEscape && m.Screen != common.ScreenMainMenu &&
   m.Screen != common.ScreenProgress && m.Screen != common.ScreenResult {
    m.resetForNewLoad()
    m.Screen = common.ScreenMainMenu
}
```

Escape работает на всех экранах кроме MainMenu, Progress, Result — там нужно использовать B/Q.

## Асинхронные переходы

Некоторые переходы происходят после завершения фоновой операции:

```go
// model.go:269
func (m *Model) updateProgress(msg loader.LoaderProgress) (tea.Model, tea.Cmd) {
    if m.ProgressScreen != nil && m.ProgressScreen.IsComplete() {
        m.Screen = common.ScreenResult  // Автопереход после загрузки
        m.createResultScreen()
    }
    return m, m.watchProgress()
}
```

## Структура файлов

```
internal/console/
├── common/
│   └── types.go                 # Screen, Command, Keys
├── menu/
│   └── menu.go                  # Главное меню
├── matador/
│   ├── model.go                 # Главная модель
│   ├── tickers.go               # Экран тикеров
│   ├── manual_tickers.go        # Ручной выбор тикеров
│   ├── dates.go                 # Экран дат
│   ├── manual_dates.go          # Ручной ввод дат
│   ├── trading_dates.go         # Торговые даты
│   ├── sma_screen.go            # Расчёт SMA
│   ├── confirm.go               # Подтверждение загрузки
│   ├── progress.go              # Прогресс
│   └── result.go                # Результат
├── momentum/
│   └── screen.go                # Расчёт Momentum
└── trading_systems/
    ├── screen.go                # Экран выбора ТС (TradingSystemScreen)
    └── confirm_screen.go        # Экран подтверждения (TradingSystemConfirmScreen)
```

## Клавиши

| Клавиша | Действие |
|---------|----------|
| ↑/↓ или k/j | Перемещение по списку |
| Enter | Подтверждение выбора |
| B/Q | Назад |
| X/S | Выбрать/снять выбор |
| Escape | Выход (из меню) / возврат (из экрана) |

## Асинхронные операции с результатом

Некоторые экраны выполняют фоновые операции (загрузка данных, расчёты) и должны отобразить результат после завершения. Есть два подхода:

### Подход 1: Через поле модели (как SMA, Momentum)

Результат сохраняется в поле главной Model, экран читает его при рендеринге.

```go
// model.go
type Model struct {
    // ...
    SMAScreen      *SMAScreen
    SMACalcResult  *SMACalcResult  // Поле для результата
}

// model.go Update()
case SMACalcResult:
    m.SMACalcResult = &msg  // Сохраняем результат
    return m, nil
```

Экран читает результат из `m.model.SMACalcResult`:

```go
// sma_screen.go View()
if s.isCalculated && s.calcResult != nil {
    return s.viewResult(header)
}
// ...
func (s *SMAScreen) viewResult(header string) string {
    result := s.model.SMACalcResult  // Читаем из модели
    // ...
}
```

### Подход 2: Через возврат Screen (как дивиденды)

Экран хранит своё состояние и возвращает себя в Update().

**Критически важно:** Screen должен возвращать `s` (себя), а не `s.model`!

```go
// dividends/screen.go
type Screen struct {
    model        *Model
    isLoading    bool
    isCalculated bool
    result       *Result
}

func (s *Screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case Result:
        s.isLoading = false
        s.isCalculated = true
        s.result = &msg
        return s, nil  // ❌ НЕ s.model — потеряете состояние!
    case tea.KeyMsg:
        // обработка
    }
    return s, nil  // ❌ НЕ s.model
}
```

## Распространённые ошибки

### 1. Возврат s.model вместо s

**Ошибка:**
```go
func (s *Screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    s.isLoading = true
    return s.model, nil  // ❌ Изменения в s потеряны
}
```

**Как надо:**
```go
func (s *Screen) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    s.isLoading = true
    return s, nil  // ✅ Возвращаем Screen
}
```

**Почему это важно:** BubbleTea использует возвращаемую модель для следующего рендеринга. Если вернуть `s.model`, все изменения `s` (выбор пункта меню, состояние загрузки, результат) будут потеряны.

### 2. Проксирование Result на экран без сохранения в Model

**Ошибка:**
```go
// model.go
case dividendsconsole.Result:
    return m.DividendScreen.Update(msg)  // ❌ Результат не сохраняется
```

**Проблема:** При следующем Update экран создаётся заново (или используется другой инстанс), и результат теряется.

**Как надо (подход 1):**
```go
// model.go
case dividendsconsole.Result:
    m.DividendResult = &msg           // Сохраняем в модель
    if m.DividendScreen != nil {
        m.DividendScreen.SetResult(&msg)  // Обновляем экран
    }
    return m, nil
```

### 3. Асинхронная установка isLoading

**Ошибка:**
```go
func (s *Screen) handleEnter() (tea.Model, tea.Cmd) {
    return s.model, func() tea.Msg {  // ❌ isLoading не установлен синхронно
        s.isLoading = true  // Не сработает — запуск в горутине
        // ...
    }
}
```

**Как надо:**
```go
func (s *Screen) handleEnter() (tea.Model, tea.Cmd) {
    s.isLoading = true  // ✅ Устанавливаем СИНХРОННО перед запуском команды
    return s, s.runLoad()
}
```

### 4. Необработка Result в Model.Update()

**Ошибка:** Result никогда не доходит до экрана, потому что не добавлен в switch в Model.Update().

**Как надо:**
```go
func (m *Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
    switch msg := msg.(type) {
    case dividendsconsole.Result:  // ✅ Добавить case для своего типа Result
        m.DividendResult = &msg
        // ...
    // ...
    }
}
```

### 5. Попытка модифицировать Screen внутри горутины

**Ошибка:**
```go
func (s *Screen) runLoad() tea.Cmd {
    return func() tea.Msg {
        s.isLoading = false  // ❌ Модификация указателя на Screen в горутине
        s.isCalculated = true
        return Result{...}
    }
}
```

**Как надо:** Результат возвращается через tea.Msg, а состояние обновляется в Update() при получении Result (см. подход 2 выше).

### 6. Навигация между пакетами (экран в другом пакете)

Когда Screen находится в другом пакете (например, `dividends/screen.go`), изменение `s.model.Screen` не влияет на главную модель `matador.Model`, потому что `s.model` — это локальная модель пакета dividends.

**Решение:** Использовать сообщения для навигации.

**1. В пакете экрана объявить тип сообщения:**
```go
// dividends/screen.go
type GoToMainMenuMsg struct{}
```

**2. При навигации вернуть сообщение:**
```go
case key.Matches(msg, common.Keys.Back):
    return s, func() tea.Msg { return GoToMainMenuMsg{} }
```

**3. В matador.Model обработать сообщение:**
```go
case dividendsconsole.GoToMainMenuMsg:
    m.Screen = common.ScreenMainMenu
    m.Command = common.CommandNone
    return m, nil
```

### 7. Проксирование экрана из другого пакета

Экран в другом пакете должен возвращать `s` (реализовывать `tea.Model`), а matador.Model должен обновлять ссылку:

```go
// model.go
case common.ScreenDividends:
    updated, cmd := m.DividendScreen.Update(msg)
    if updated != nil {
        m.DividendScreen = updated.(*dividendsconsole.Screen)
    }
    return m, cmd
```

**Важно:** Без обновления `m.DividendScreen = updated.(*Screen)` состояние экрана не сохранится между вызовами Update.

## Диаграмма: Поток сообщений при асинхронной операции

```
Пользователь нажимает Enter
    │
    ▼
Screen.handleEnter()
    │
    ├──► s.isLoading = true    ← Синхронно!
    │
    ▼
return s, runLoad()           ← Возвращаем s, НЕ s.model
    │
    ▼
Model.Update() → Screen.Update(tea.KeyMsg)
    │
    ▼
BubbleTea выполняет команду (runLoad)
    │
    ├──► Фоновая операция (HTTP, расчёт)
    │
    ▼
runLoad возвращает Result как tea.Msg
    │
    ▼
Model.Update(Result)         ← Должен быть case для Result!
    │
    ├──► m.DividendResult = &msg    (подход 1)
    │         ИЛИ
    ├──► m.DividendScreen.Update(Result) → Screen.Update(Result)
    │         └──► s.isLoading = false, s.isCalculated = true, s.result = &msg
    │
    ▼
BubbleTea вызывает View()
    │
    ▼
Экран отображает результат
```