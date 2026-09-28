package trading_robot

import (
	"context"

	"github.com/pkg/errors"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

// RobotService — сервис жизненного цикла робота в реестре (R1, AC-HAPPY.1/2/3, AC-EDGE.8).
type RobotService struct {
	robots *store.RobotStore
}

// NewRobotService создаёт RobotService.
func NewRobotService(robots *store.RobotStore) *RobotService {
	return &RobotService{robots: robots}
}

// ListRunning читает ЖЕЛАЕМОЕ состояние реестра целиком (как running, так и stopped/error/
// pending_stop) — супервизор классифицирует по Status (AC-ERR.7, R3). Это мост к RobotStore.List;
// транзиентный сбой чтения супервизор обрабатывает как warn + skip-тик.
func (s *RobotService) ListRunning(ctx context.Context) ([]*store.Robot, error) {
	robots, err := s.robots.List(ctx)
	if err != nil {
		return nil, errors.Wrap(err, "failed to list robots (desired state)")
	}
	return robots, nil
}

// EnsureRunning выполняет саморегистрацию робота (find-or-create по name) и переводит его
// в статус running, синхронизируя стратегию/символ/биржу/конфиг. Повторный запуск того же
// name не создаёт дубликат (AC-HAPPY.2). Конфиг применяется из уже валидированного RobotConfig —
// невалидный конфиг не доходит сюда (AC-EDGE.8, AC-ERR.5).
//
// Уважение ручного стопа (AC-HAPPY.2/17): НЕ перезаписывает статусом running существующего робота со
// статусом stopped/error/pending_stop. Seed (Q1, фаза 5) не должен «воскрешать» робота, остановленного
// через backoffice/БД, — иначе upsert CreateOrGetByName перетёр бы желаемое состояние. Такой робот
// возвращается как есть (статус сохраняется); супервизор сам решит по дезире на реконсиляции.
//
// ИСКЛЮЧЕНИЕ — восстановление terminated (перезапуск рантайма): робот со статусом terminated
// (graceful-остановка ВСЕГО процесса по сигналу) НЕ считается ручным стопом — он ВОССТАНАВЛИВАЕТСЯ.
// terminated не входит в isStopStatus, поэтому выполнение проходит мимо раннего return к
// CreateOrGetByName ниже, чей upsert ставит status=running (robot_store.go): процесс «вернулся» —
// желаемое состояние снова running, супервизор поднимет робота. Состояние stopped/error/pending_stop
// (ручной стоп/сбой) сохраняется и не воскрешается.
func (s *RobotService) EnsureRunning(ctx context.Context, rc *RobotConfig) (*store.Robot, error) {
	configJSON, err := rc.ConfigJSON()
	if err != nil {
		return nil, errors.Wrap(err, "failed to marshal robot strategy config")
	}

	// Робот со стоп-статусом не воскрешается: вернуть существующий как есть. terminated СЮДА НЕ входит —
	// он восстанавливается перезапуском рантайма, см. комментарий на EnsureRunning.
	existing, err := s.robots.GetByName(ctx, rc.Name)
	if err != nil {
		return nil, errors.Wrap(err, "robot lookup failed")
	}
	if existing != nil && isStopStatus(existing.Status) {
		return existing, nil
	}

	robot, err := s.robots.CreateOrGetByName(ctx, &store.Robot{
		Name:         rc.Name,
		StrategyType: rc.StrategyType,
		Symbol:       rc.Symbol,
		Exchange:     rc.DefaultExchange(),
		Status:       store.RobotStatusRunning,
		Config:       configJSON,
	})
	if err != nil {
		return nil, errors.Wrap(err, "robot self-registration failed")
	}
	return robot, nil
}

// isStopStatus — статус, означающий «робота сейчас НЕ следует запускать» (уважение ручного
// стопа/ошибки при seed). running — единственный запускаемый статус желаемого состояния.
// terminated УМЫШЛЕННО НЕ входит: это процессный стоп (graceful по сигналу), который при seed
// восстанавливается в running перезапуском рантайма (см. EnsureRunning). НЕ входит также
// RobotStatusRunning/пустой — они проходят к CreateOrGetByName (идемпотентная регистрация running).
func isStopStatus(st store.RobotStatus) bool {
	switch st {
	case store.RobotStatusStopped, store.RobotStatusError, store.RobotStatusPendingStop:
		return true
	default:
		return false
	}
}

// UpdateLastError обновляет ТОЛЬКО причину последней ошибки, НЕ меняя status (t-37, R6, AC-HAPPY.6/AC-ERR.2).
// Используется супервизором на аварийном терме при остатке бюджета: робот продолжает ретраить с
// желаемым running, а оператор видит причину краха в last_error. Отличается от MarkError (смена status).
func (s *RobotService) UpdateLastError(ctx context.Context, robotID, message string) error {
	if err := s.robots.UpdateLastError(ctx, robotID, message); err != nil {
		return errors.Wrapf(err, "failed to update robot %s last_error", robotID)
	}
	return nil
}

// MarkError переводит робота в статус error с текстом ошибки (R1.3, AC-ERR.1/4/5/...).
func (s *RobotService) MarkError(ctx context.Context, robotID, message string) error {
	if err := s.robots.UpdateStatus(ctx, robotID, store.RobotStatusError, &message); err != nil {
		return errors.Wrapf(err, "failed to mark robot %s error", robotID)
	}
	return nil
}

// MarkStopped переводит робота в статус stopped (штатный выход — ручной стоп/бизнес-стоп; не воскрешается).
func (s *RobotService) MarkStopped(ctx context.Context, robotID string) error {
	if err := s.robots.UpdateStatus(ctx, robotID, store.RobotStatusStopped, nil); err != nil {
		return errors.Wrapf(err, "failed to mark robot %s stopped", robotID)
	}
	return nil
}

// MarkTerminated переводит робота в статус terminated (graceful-остановка ВСЕГО процесса по сигналу).
// В отличие от stopped это ПРОЦЕССНЫЙ стоп, а не ручной — робот восстанавливается в running перезапуском
// рантайма (seed/EnsureRunning → CreateOrGetByName или супервизор при reconcile terminated). Оставляет
// last_error пустым (стоп штатный).
func (s *RobotService) MarkTerminated(ctx context.Context, robotID string) error {
	if err := s.robots.UpdateStatus(ctx, robotID, store.RobotStatusTerminated, nil); err != nil {
		return errors.Wrapf(err, "failed to mark robot %s terminated", robotID)
	}
	return nil
}

// MarkRunning возвращает робота в желаемое состояние running (восстановление terminated супервизором
// при reconcile). Используется только при подъёме робота, завершившегося в terminated: желаемое
// состояние в БД приводится в соответствие с фактом запуска. Оставляет last_error пустым.
func (s *RobotService) MarkRunning(ctx context.Context, robotID string) error {
	if err := s.robots.UpdateStatus(ctx, robotID, store.RobotStatusRunning, nil); err != nil {
		return errors.Wrapf(err, "failed to mark robot %s running", robotID)
	}
	return nil
}
