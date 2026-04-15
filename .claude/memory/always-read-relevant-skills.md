---
name: always-read-relevant-skills
description: Читать релевантные скилы перед работой с доменом
type: feedback
---
<!--
Типы памяти:
- feedback: правила поведения, guidance от пользователя
- user: информация о роли, уровне пользователя
- project: текущая работа, цели, дедлайны (быстро устаревает)
- reference: ссылки на внешние системы
-->

Перед любой работой с доменными сущностями (domain) или репозиториями (repository) — читай все скилы из `.claude/skills/domain/` и `.claude/skills/core/`.

**Почему:** нарушал структуру скилла repository.md, не читал его перед работой

**Как применять:**
- При создании сущности → прочитать domain/*.md
- При создании репозитория → прочитать domain/repository.md, domain/change-data-capturer.md
- При работе с тестами → прочитать core/testing.md
