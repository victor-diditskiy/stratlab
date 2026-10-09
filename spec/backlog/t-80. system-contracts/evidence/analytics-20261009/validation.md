# EV-ANALYTICS-001 / VAL-DOMAIN-ANALYTICS

PASS static на B `1e9c1c06e7c9b95c90ac09337fd9351e0919fcc8`, проверка исполнителем.
Область: persisted SMA/momentum, общий SMA helper, dividend loader/parser/planner/store,
legacy views и реальные consumers TUI/live/offline/scenarios. 8 REQ/AC,1 CON,8 ограничений,
11 GAP RECORDED; MIG-015 содержит прямую/обратную карту; semantic-review.md — смысловой разбор.

Команда: `python3 'spec/backlog/t-80. system-contracts/evidence/analytics-20261009/check_analytics.py'`.
81 вход сверяется manifest/archive/Git B; IDs/GAP/reverse map/links — structure-result.json.
Проверенные тексты сохранены checked.zip/checked-manifest.json. Структурная проверка отдельно
от смысловой; исторические тесты не новый PASS, расхождения их oracle не скрыты.
Runtime tests/build/БД/HTTP NOT_RUN. Кандидат не опубликован; B..T и общий пакет — ST-FINAL.
