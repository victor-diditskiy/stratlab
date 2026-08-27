package trading_system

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

// EnsureRunning выполняет саморегистрацию робота (find-or-create по name) и переводит его
// в статус running, синхронизируя стратегию/символ/биржу/конфиг. Повторный запуск того же
// name не создаёт дубликат (AC-HAPPY.2). Конфиг применяется из уже валидированного RobotConfig —
// невалидный конфиг не доходит сюда (AC-EDGE.8, AC-ERR.5).
func (s *RobotService) EnsureRunning(ctx context.Context, rc *RobotConfig) (*store.Robot, error) {
	configJSON, err := rc.ConfigJSON()
	if err != nil {
		return nil, errors.Wrap(err, "failed to marshal robot strategy config")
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

// MarkError переводит робота в статус error с текстом ошибки (R1.3, AC-ERR.1/4/5/...).
func (s *RobotService) MarkError(ctx context.Context, robotID, message string) error {
	if err := s.robots.UpdateStatus(ctx, robotID, store.RobotStatusError, &message); err != nil {
		return errors.Wrapf(err, "failed to mark robot %s error", robotID)
	}
	return nil
}

// MarkStopped переводит робота в статус stopped (штатный выход).
func (s *RobotService) MarkStopped(ctx context.Context, robotID string) error {
	if err := s.robots.UpdateStatus(ctx, robotID, store.RobotStatusStopped, nil); err != nil {
		return errors.Wrapf(err, "failed to mark robot %s stopped", robotID)
	}
	return nil
}
