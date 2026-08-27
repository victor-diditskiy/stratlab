# SDD Flow — Полная инструкция

Spec-Driven Development для одного микросервиса с AI-агентами.

---

## Часть 1 — Структура файлов в репозитории

После настройки репозиторий выглядит так:

```
/                           ← корень микросервиса
├── CLAUDE.md               ← контекст проекта (заполняешь при первом входе)
├── AGENTS.md               ← симлинк или копия AGENTS.md (для Claude Code)
├── .claude/
│   ├── prompts/            ← промпты для запуска агентов
│   │   ├── 00-proposal-to-requirements.md
│   │   ├── 01-requirements-to-acceptance-criteria.md
│   │   ├── 02-architect-constraints.md
│   │   ├── 03-verification.md
│   │   ├── 04-task-list.md
│   │   └── skill-builders/
│   │       ├── sb-init.md
│   │       ├── sb-core-code-style.md
│   │       ├── sb-core-skeleton.md
│   │       ├── sb-core-testing.md
│   │       ├── sb-core-build-infra.md
│   │       ├── sb-domain.md
│   │       └── sb-update.md
│   └── skills/             ← создаётся агентом при первом входе
│       ├── core/
│       │   ├── code-style.md
│       │   ├── skeleton.md
│       │   ├── testing.md
│       │   └── build-infra.md
│       └── domain/
│           ├── billing.md
│           └── ...
└── spec/MKK-xxxx           ← 
    ├── proposal.md         ← ТЫ пишешь (описание задачи)
    ├── requirements.md     ← шаг 00
    ├── acceptance_criteria.md ← шаг 01
    ├── constraints.md      ← шаг 02
    ├── verification.md     ← шаг 03
    ├── plan.yaml           ← шаг 04
    └── status.md           ← impl-агент (AGENTS программисты)
```

---

## Часть 2 — Первый вход в новый легаси-сервис

Делается один раз. Цель: создать CLAUDE.md и всю директорию `.claude/skills/`.

### Шаг 0. Разложи промпты в репозиторий

Скопируй все файлы из этого набора в репозиторий сервиса:
```
CLAUDE.md                        → /CLAUDE.md  (в корень, пока не заполняй)
AGENTS.md                        → /AGENTS.md  (в корень — Claude Code читает этот файл)
00-proposal-to-requirements.md   → /.claude/prompts/
01-requirements-to-acceptance-criteria.md → /.claude/prompts/
02-architect-constraints.md      → /.claude/prompts/
03-verification.md               → /.claude/prompts/
04-task-list.md                  → /.claude/prompts/
sb-init.md                       → /.claude/prompts/skill-builders/
sb-core-code-style.md            → /.claude/prompts/skill-builders/
sb-core-skeleton.md              → /.claude/prompts/skill-builders/
sb-core-testing.md               → /.claude/prompts/skill-builders/
sb-core-build-infra.md           → /.claude/prompts/skill-builders/
sb-domain.md                     → /.claude/prompts/skill-builders/
sb-update.md                     → /.claude/prompts/skill-builders/
```

Создай пустые директории:
```bash
mkdir -p .claude/skills/core
mkdir -p .claude/skills/domain
mkdir -p spec
```

### Шаг 1. Запусти sb-init (bootstrap сессия)

Открой Claude Code в корне репозитория сервиса.
Запусти новую сессию. В первом сообщении напиши:

```
Выполни инструкции из файла .claude/prompts/skill-builders/sb-init.md
```

Агент:
1. Исследует проект самостоятельно (~5 минут без вопросов)
2. Спросит про приоритеты доменов — ответь по одному
3. Создаст core skills по одному, каждый раз показывая результат
4. Создаст domain skills для приоритетных доменов
5. Заполнит CLAUDE.md реальными данными из кода

**Твоя роль:** отвечать на вопросы агента и апрувить каждый skill-файл.
Не торопи — это инвестиция которая окупится на каждой следующей задаче.

### Шаг 2. Закоммить

```bash
git add CLAUDE.md AGENTS.md .claude/
git commit -m "chore: добавить SDD инфраструктуру и knowledge base"
```

Skills — часть репозитория. Они версионируются вместе с кодом.

---

## Часть 3 — Флоу для каждой задачи

### Подготовка (ты, ~5 минут)

Создай директорию и файл с номером задачи, над которой хочешь работать:
```bash
# Начинаешь новую задачу
mkdir spec/MKK-123
cp spec/proposal_depr.md spec/MKK-123/proposal_depr.md
# заполняешь proposal_depr.md
echo "MKK-123" > .claude/current-task.md

```

Создай описание задачи:
```bash
# spec/MKK-123/proposal_depr.md — опиши задачу своими словами
# Достаточно 5-10 предложений: что нужно сделать и зачем
# Не нужно быть точным — агент уточнит всё что непонятно
```

### Сессия A — Спецификация (один агент, одна сессия)

**Шаг 1 → requirements.md**
```
Выполни инструкции из .claude/prompts/00-proposal-to-requirements.md
```
Агент задаёт вопросы по одному — отвечай коротко и операционально.
Результат: `spec/requirements.md`

**Шаг 2 → acceptance_criteria.md**
```
Выполни инструкции из .claude/prompts/01-requirements-to-acceptance-criteria.md
```
Результат: `spec/acceptance_criteria.md`

> **Gate 1 — твой апрув**
> Прочитай оба файла. Требования поняты правильно?
> AC покрывают все важные сценарии?
> Правь прямо в файлах или попроси агента исправить.

**Шаг 3 → constraints.md**
```
Выполни инструкции из .claude/prompts/02-architect-constraints.md
```
Результат: `spec/constraints.md`

### Сессия B — Верификация (новая сессия, чистый контекст — обязательно!)

> Почему новая сессия? Агент который создавал requirements и AC будет
> подсознательно подтверждать свои же решения. Свежий агент найдёт
> противоречия которые автор пропустил.

**Шаг 4 → verification.md**
Открой новую сессию Claude Code. В первом сообщении:
```
Выполни инструкции из .claude/prompts/03-verification.md
```
Результат: `spec/verification.md`

Если статус "ТРЕБУЕТ ДОРАБОТКИ" — исправь указанные файлы и перезапусти.
Если "ЗАБЛОКИРОВАНО" — вернись к требованиям.

### Продолжение Сессии B — план

**Шаг 5 → plan.yaml**
В той же сессии B (или новой — не принципиально):
```
Выполни инструкции из .claude/prompts/04-task-list.md
```
Результат: `spec/plan.yaml`

> **Gate 2 — твой апрув плана**
> Проверь plan.yaml:
> - Задачи разумно декомпозированы?
> - `skills_to_load` указаны правильно?
> - `context_budget` адекватен сложности?
> - Нет задач которые трогают другие сервисы?
> Только после апрува переходи к реализации.

### Сессии C, D, ... — Реализация

Каждая фаза — новая сессия. Особенно если есть задачи с `context_budget: high`.

**Шаг 6 — запуск impl-агента**
Открой новую сессию. Агент прочитает AGENTS.md автоматически (Claude Code
подхватывает этот файл при старте). Или явно:
```
Следуй протоколу из AGENTS.md. Начни с инициализации.
```

Агент сам:
- Читает CLAUDE.md
- Загружает нужные skills из plan.yaml
- Находит текущую позицию в status.md
- Выполняет задачи по одной
- Останавливается на checkpoint и ждёт тебя

**Твои ответы на checkpoint:**
```
АПРУВ
АПРУВ С ПРИМЕЧАНИЯМИ: здесь добавь логирование
ДОРАБОТКА: task-1.2 - убрать прямой SQL, использовать usecase
ЗАБЛОКИРОВАНО: не понятно как обрабатывать таймаут внешнего API
```

**Шаг 7 — обновление skills после задачи**
```
Выполни инструкции из .claude/prompts/skill-builders/sb-update.md
```
Запускай после каждой завершённой задачи если обнаружились новые паттерны.
Коммить обновления skills вместе с кодом задачи.

---

## Часть 4 — Восстановление после сброса контекста

Если контекст сбросился в середине задачи, в новой сессии напиши:
```
Следуй протоколу из AGENTS.md. Контекст был сброшен — восстановись из файлов.
```
Агент прочитает CLAUDE.md → skills текущей задачи → plan.yaml → status.md
и продолжит с последней IN_PROGRESS задачи.

---

## Часть 5 — Добавление нового domain skill позже

Если появился новый домен или ты добираешься до следующего по приоритету:
```
Выполни инструкции из .claude/prompts/skill-builders/sb-domain.md
Домен: {название}
```

---

## Правила языка

Все spec-файлы, комментарии в коде, отчёты агентов — **только на русском**.
Имена переменных, функций, пакетов, типов в коде — на английском.

---

## Быстрый справочник

| Ситуация | Действие |
|----------|----------|
| Первый раз в сервисе | sb-init → закоммить |
| Новая задача | proposal.md → сессия A (00→01→gate→02) → сессия B (03→04→gate) → сессии C+ (AGENTS) |
| Контекст сбросился | Новая сессия → "восстановись из файлов" |
| Новый домен | sb-domain.md |
| После задачи | sb-update.md |
| Обновить паттерны | sb-core-*.md для нужного skill |
