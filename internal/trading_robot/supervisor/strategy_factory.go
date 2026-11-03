package supervisor

import (
	"github.com/pkg/errors"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/engine"
)

// StrategyType — идентификатор типа стратегии робота. Значение — из `RobotConfig.StrategyType` (yaml
// `strategy_type`, напр. "FuturesUniversalClassic").
type StrategyType = trading_robot.StrategyType

// Единственный на текущий момент тип стратегии (config `FuturesUniversalClassicConfig`).
const (
	StrategyFuturesUniversalClassic = trading_robot.StrategyFuturesUniversalClassic
)

// StrategyConstructor создаёт стратегию заданного типа. Принимает per-run контекст:
//   - robot — робот из реестра (robot.Config — JSONB стратегической конфигурации, разбирается через
//     trading_robot.ParseConfigJSON; robot.ID/Symbol — для атрибуции);
//   - runID — идентификатор запуска (атрибуция сигналов, трассировка в логах).
//
// Зависимости (bus/провайдер/ассеты) инжектируются через замыкание при Register на этапе проводки
// (реальная регистрация живёт в runner_wiring.go/wireStrategyFactory; фиксы — в unit-тестах). Контракт
// engine.Strategy.HandleCandle здесь НЕ меняется (constraints «Не трогать»).
type StrategyConstructor func(robot *store.Robot, runID string) (engine.Strategy, error)

// strategyFactory — дешёвый map StrategyType → конструктор (R2.5/R1.4). Дефолтная фабрика ПУСТА:
// конкретные типы регистрируются на этапе проводки (wireStrategyFactory — FuturesUniversalClassic;
// тесты — свои фейки).
type strategyFactory struct {
	registry map[StrategyType]StrategyConstructor
}

// newStrategyFactory создаёт фабрику с пустым реестром. Реальные конструкторы типов регистрируются
// на этапе проводки (Register); unknown-тип остаётся ошибкой (fail-fast, AC-ERR.8).
func newStrategyFactory() *strategyFactory {
	return &strategyFactory{registry: map[StrategyType]StrategyConstructor{}}
}

// Create возвращает стратегию заданного типа для робота/запуска. Незарегистрированный тип — ошибка
// (fail-fast, НЕ паника): супервизор классифицирует её как краш старта робота (AC-ERR.8), а не молча
// строит неверную стратегию.
func (f *strategyFactory) Create(t StrategyType, robot *store.Robot, runID string) (engine.Strategy, error) {
	ctor, ok := f.registry[t]
	if !ok {
		return nil, errors.Errorf("unknown or unregistered strategy type %q", t)
	}
	return ctor(robot, runID)
}

// Register регистрирует конструктор типа стратегии (этап проводки). Повторная регистрация того же
// типа — ошибка (защита от тихой перезаписи).
func (f *strategyFactory) Register(t StrategyType, ctor StrategyConstructor) error {
	if _, dup := f.registry[t]; dup {
		return errors.Errorf("strategy type %q already registered", t)
	}
	f.registry[t] = ctor
	return nil
}

// Types возвращает зарегистрированные типы стратегий (для логирования/observability).
func (f *strategyFactory) Types() []StrategyType {
	out := make([]StrategyType, 0, len(f.registry))
	for t := range f.registry {
		out = append(out, t)
	}
	return out
}
