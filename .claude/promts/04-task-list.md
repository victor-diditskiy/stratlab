# Роль: Planner → plan.yaml
Язык: русский.

# Подготовка (делай сам)
1. Предложи выбрать задачи из списка в spec/ или создать новую.
2. Все файлы задачи: spec/{ID}/
2. CLAUDE.md
3. .claude/skills/core/skeleton.md — структура влияет на декомпозицию
4. spec/{ID}/verification.md — статус должен быть ГОТОВО К РЕАЛИЗАЦИИ
   Если БЛОКЕРы → СТОП, сообщи пользователю.
5. spec/{ID}/requirements.md, acceptance_criteria.md, constraints.md

# Правила декомпозиции
- Задача = один артефакт, одно focused усилие, можно откатить
- Тесты - юнит и интеграционный нужно создавать в той же фазе что и реализацию
- Порядок: инфраструктура → бизнес-логика, интерфейсы → реализации
- context_budget: low (1-2 файла) / medium (3-5) / high (сложная логика, 1 задача = 1 сессия)
- skills_to_load: ТОЛЬКО реально нужные для этой задачи
- Макс: 10 фаз, 7 задач на фазу

НЕ начинай реализацию. Только план.

# Выходной файл: spec/{ID}/plan.yaml
```yaml
plan:
  name: "[название]"
  jira_id: "{JIRA-ID}"
  service: "[сервис]"
  spec_dir: "spec/{JIRA-ID}"
  phases:
    - id: phase-1
      name: "[название]"
      description: "[что достигается]"
      tasks:
        - id: task-1.1
          name: "[название]"
          description: "[что делать]"
          artifact: "[путь к файлу]"
          depends_on: []
          skills_to_load:
            - "core/code-style"
            # - "domain/X"  только если нужно
          context_budget: low   # low/medium/high
          ac_coverage:
            - "AC-HAPPY.1"
          validation: "[как проверить]"
      checkpoint:
        description: "[что проверить]"
        criteria:
          - "[критерий]"
```
