# fixes-and-updates — t-43. bugfix-fix-closing (Шаг 7)

Задачи из `final-verification.md` (2 минорных замечания, НЕ блокеры):
- **F.1** — Warn-лог близ-retry не выводит поле `backoff` (AC-EDGE.8 требует «попыткой (i/N), backoff и reason»).
- **F.2** — `placeCloseWithRetry` при критической эскалации близ-retry НЕ снимает `pending[symbol]`
  (AC-ERR.1/7 требуют снятие pending фасадом на уровне не-успеха).

Статусы задач обновляются по мере выполнения.

## Статус (2026-09-15)
- F.1 — DONE.
- F.2 — DONE.

---



## Задача: F.1 — backoff-поле в Warn-логе близ-retry

- **Проблема**: `logCloseRetry` (facade.go) пишет Warn с полями attempt/max_attempts/reason/symbol/run_id +
  robot_id/robot_name (via derived logger), но задержка `backoff` перед следующей попыткой не выводится.
  AC-EDGE.8 явно требует поле `backoff`.
- **Изменение**: в `logCloseRetry` добавить `zap.Duration("backoff", nice)` — задержку до следующей попытки
  (backoff0/backoff1 по номеру попытки), согласованную с `waitCloseBackoff`.
- **Принадлежность к требованиям**: реализация уже существующего AC-EDGE.8; изменения requirements/AC НЕ требуются.
- **Тест**: `facade_test.go: TestFacade_CloseRetry_WarnLogOnRetry` — дополнить проверкой поля `backoff` в записи.

## Задача: F.2 — снятие pending на критической эскалации близ-retry

- **Проблема**: `placeCloseWithRetry` при всех не-успешных исходах (Critical, исчерпание retry по err /
  по `!Success`) возвращает ошибку → воркер эскалирует критически, но `pending[symbol]` остаётся в сегменте.
  AC-ERR.1/7 требуют, чтобы фасад снимал pending на своём уровне.
- **Изменение**: в `placeCloseWithRetry` перед каждым критическим `return` удалять `pending[symbol]`
  (helper `clearPending` на фасаде). Не конфликтует с AC-EDGE.4 (снятие только ПОСЛЕ исчерпания/эскалации,
  гейт удерживается весь retry).
- **Принадлежность к требованиям**: реализация уже существующего AC-ERR.1/7; изменения requirements/AC НЕ требуются.
- **Тест**: `facade_test.go: TestFacade_CloseRetry_ExhaustEscalates` — после эскалации проверить
  `f.seg.hasPending/s.pending` пуст для символа.
