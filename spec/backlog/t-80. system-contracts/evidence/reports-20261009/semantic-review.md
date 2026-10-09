# Авторский смысловой проход MIG-003 на B

Проверяется качество документарного переноса, не runtime correctness текущей установки.
Источник поведения — только `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`, migration-worktree.
Проверенные тексты и supporting sources сохраняются checker в ZIP; не только hashes.

1. Исходная область задана до норм: current writer, direct/batch, normalization, SQL/JSONB/API,
   CSV/UI/TUI и историческая spec. Дополнена dividend dispersion и CSV filesystem boundary.
2. Математика сверена с calculator bodies и ручными oracle T-67: initial return; sample SD N−1;
   downside относительно daily MAR с делителем N; независимые money/relative DD; дробный T;
   neutral break серии; worst monetary ≠ longest loss; bars с inclusive UTC днями и дробной median.
   Большие фактические oracle сохранены без ослабления; zero denominators не заменены 0.
3. Все 62 general mapper columns сверены с полной матрицей и view; ratios/fractions/money не смешаны.
   Legacy values требуют per-field state; API aliases вычисляются от canonical. Frontend /100 при
   отсутствующем canonical — явный old wire compatibility oracle T-67 AC-COMP-002, не CODE_DIFF.
4. Реальные writers ведут через Executor/Publisher; валидный context и computation до tx, facts копируются,
   ordinal фиксируется до sorting. Duplicate/commit error/cancellation имеют отдельные ветки;
   filesystem после publication не входит в DB atomicity. Прямые store helpers не дают этой гарантии.
5. Normalizer выбирает IDs bounded limit, каждый execution фиксируется отдельно. Runbook batch rollback
   расходится и с кодом, и с CON-PERF-001 T-67. GAP-REPORTS-001 сохраняет точную цитату и partial effects;
   нельзя выдавать PASS описания за устранение ошибки runbook. Operator context не обещан persisted заново.
6. Dividend binning достигается через current generator/publisher; готовые строки — исключение unit
   adapter, не canonical numeric fields. Точная formula отсутствует в найденной spec (GAP-REPORTS-002).
   Прямой helper не валидирует весь config, поэтому finite outputs ограничены предусловиями.
7. T-13/T-16 архив не равен успешной финальной проверке: сохранены реальные stage records и их ограничения.
   Замены T-67/снятие status T-16 отделены от ещё расходящегося CSV naming (GAP-REPORTS-003).
   Требования создавать конкретный файл/skill/test — исторические delivery tasks, не новые runtime REQ.
8. 48 REQ, 50 AC и 25 CON T-67 сопоставлены с кандидатом/историческим результатом. Не все AC становятся
   новыми нормативными ID: rollout/test safety/documentation — старые обязанности процесса/оператора;
   guarded DOWN остаётся фактической границей L-004. По каждому candidate ID есть code source и consumer.
9. Соседи имеют адресные источники/владельцев, но их validations не закрываются этой проверкой.
   Console TS path исследован как запуск; отсутствие report renderer в этом пути не объявлено полным
   аудитом TUI. Supporting tests в ZIP — сохранённые источники, не заявленный повтор их запуска.

Вывод авторского прохода: кандидат сохраняет определённое поведение B и существенные ограничения;
все найденные существенные расхождения записаны, неизвестный runtime/production результат не выдуман.
Независимость review не заявляется. Runtime, DB, migrations, broker, frontend build: NOT_RUN.
Полная актуальность на T и обязательства соседей остаются в последующих стадиях T-80.
