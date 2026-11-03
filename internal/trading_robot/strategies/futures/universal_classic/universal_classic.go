// Package universal_classic — стратегия FuturesUniversalClassic (T-21, треб. 13–16, gap_1).
// Стратегия НЕ владеет позицией и НЕ размещает ордера напрямую: она получает текущую позицию
// (из PositionManager через движок) в HandleCandle, принимает решения и публикует единое событие
// StrategySignal с Intent (open/close) на шину (треб. 14/16). Владелец позиции/исполнения — PM и
// Executor. Сторона закрытия определяется по position.Side (треб. 15, AC-EDGE.12). Логирование —
// через zap (треб. 29a/29b).
package universal_classic

import (
	"context"
	"time"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	assets "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1/assets"
	"github.com/google/uuid"
	"github.com/pkg/errors"
	"github.com/samber/lo"
	"go.uber.org/zap"

	"github.com/victor-diditskiy/finam-downloader/internal/events"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/engine"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_robot/helper"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system"
	"github.com/victor-diditskiy/finam-downloader/internal/trading_system/indicators"
)

const name = "FuturesUniversalClassic"

const signalDelayErrorThresholdMinutes = 5

// bus — узкая шина публикации событий (реализуется *events.AsyncBus в живом роботе, T-22;
// *events.InMemoryBus — в бектесте/сравнении стратегий).
type bus interface {
	Publish(ctx context.Context, ev events.Event) error
}

// securitiesStore — узкая зависимость поиска security по TradeCode (реализуется
// *store.SecuritiesStore). Нужна для блокировки открытия в последний день обращения фьючерса.
type securitiesStore interface {
	FindBy(ctx context.Context, filter store.SecurityFilter) ([]*store.Security, error)
}

// scheduleProvider — источник торгового расписания (метод AssetsService/Schedule).
// Стратегия зависит только от этого интерфейса, поэтому реализацию можно подменять:
// в проде — адаптер над finam-клиентом, в бектестах/тестах — stub с фиксированным расписанием.
type scheduleProvider interface {
	GetSchedule(ctx context.Context, symbol string) (*assets.ScheduleResponse, error)
}

// FuturesUniversalClassic — стратегия классического фьючерсного входа по SMA-коэффициенту.
type FuturesUniversalClassic struct {
	bus        bus
	securities securitiesStore
	assets     scheduleProvider // торговое расписание (раннее закрытие перед неторговым днём)
	config     *trading_system.FuturesUniversalClassicConfig
	robotID    string // N1/треб. 6: атрибуция сигналов роботу (Q5) — заполняет StrategySignal.RobotID
	robotName  string // человеко-читаемое имя робота (атрибуция логов/сигналов)
	runID      string // N1/треб. 6/12: идентификатор запуска (трассировка в логах сигналов)
	logger     *zap.Logger

	// state — только вычислительное состояние (окна SMA и koef). Позицию стратегия НЕ хранит:
	// она приходит в HandleCandle извне (треб. 14).
	state *state
}

// state — вычислительное состояние стратегии (SMA-окна и коэффициент входа).
type state struct {
	startWindowSMA *float64
	endWindowSMA   *float64
	startWindowIdx *int
	endWindowIdx   *int
	koef           *float64
	security       *store.Security
	// lastDayAnnounced — одноразовое «last day of appeal matched» (t-46): не флудить на каждый вызов.
	lastDayAnnounced bool
	// forceCloseSent — one-shot форс-закрытия ОТКРЫТОЙ позиции в последний день (t-46):
	// ровно один IntentClose на 15:00, без дублей на последующих свечах.
	forceCloseSent bool
}

// NewFuturesUniversalClassic создаёт стратегию поверх шины событий (треб. 13). securities — источник
// поиска security по TradeCode (блокировка открытия в последний день обращения) — ОБЯЗАТЕЛЬНАЯ
// зависимость: при nil возвращается ошибка сборки (t-41, верификация; nil-стор невозможен). assets —
// источник торгового расписания (метод AssetsService/Schedule); зависимость ОБЯЗАТЕЛЬНА: нужен для
// раннего закрытия перед неторговым днём, nil = ошибка сборки стратегии.
// robotID/runID/robotName (N1, треб. 6/12) — атрибуция сигналов роботу из EnsureRunning/run;
// robotID заполняется в StrategySignal.RobotID (Q5), robotName — в StrategySignal.RobotName,
// runID — трассировка. logger необязателен.
func NewFuturesUniversalClassic(bus bus, securities securitiesStore, assets scheduleProvider, config *trading_system.FuturesUniversalClassicConfig, robotID, robotName, runID string, logger *zap.Logger) (*FuturesUniversalClassic, error) {
	if securities == nil {
		return nil, errors.New("securities store is mandatory")
	}
	if logger == nil {
		logger = zap.NewNop()
	}
	// Единый журнал (П4): per-робот производный логгер — все записи стратегии несут robot_id/robot_name/run_id
	// без добавления полей к каждому вызову. Символ добавляется per-запись (из обрабатываемой свечи).
	logger = logger.With(
		zap.String("robot_id", robotID),
		zap.String("robot_name", robotName),
		zap.String("run_id", runID),
	)
	return &FuturesUniversalClassic{
		bus:        bus,
		securities: securities,
		assets:     assets,
		config:     config,
		robotID:    robotID,
		robotName:  robotName,
		runID:      runID,
		logger:     logger,
		state:      &state{},
	}, nil
}

// Name возвращает имя стратегии.
func (f *FuturesUniversalClassic) Name() string {
	return name
}

// WarmUp греет вычислительный стейт стратегии (окна SMA, koef) из истории до прихода live-свечей
// (t-41, треб. 4). Фильтр актуального дня: целевой день = дата последней свечи; если он != дате
// брокерского времени now — утренний старт, чужим днём не греем (не протащить stale-koef) → no-op.
// Иначе считаем только свечи целевого дня. Окно не найдено (мёртвая зона/частичный прогрев) →
// startWindowSMA восстанавливается, koef остаётся nil и досчитается live на EndWindow. Значения SMA
// совпадают с on-arrival веткой HandleCandle (:141/:158) — те же 5 предшествующих свечей (треб. 4.7).
func (f *FuturesUniversalClassic) WarmUp(ctx context.Context, history *engine.PriceHistory, now time.Time) error {
	if history == nil || len(history.Slice) == 0 {
		return nil // треб. 4.1
	}

	// треб. 4.2: целевой день — дата последней свечи, нормализованная по UTC (защита от
	// TZ-рассогласования ~ночной сессии). Другие дни слайса отбрасываем.
	day := history.Slice[len(history.Slice)-1].Datetime.UTC().Truncate(24 * time.Hour)
	if !day.Equal(now.UTC().Truncate(24 * time.Hour)) {
		return nil // утренний старт: последняя свеча вчера — чужим днём не греем
	}

	filtered := make([]*store.PriceCandle, 0, len(history.Slice))
	var ticker string
	for _, p := range history.Slice {
		if !p.Datetime.UTC().Truncate(24 * time.Hour).Equal(day) {
			continue
		}
		if ticker == "" {
			ticker = p.Ticker
		}
		filtered = append(filtered, p)
	}
	if len(filtered) == 0 {
		return nil
	}

	symbol := helper.CreateSymbolByTicker(ticker, helper.Futures)
	// треб. 4.3: security по ticker первой свечи отфильтрованного слайса (ошибку вернуть).
	if f.state.security == nil {
		if err := f.setSecurityBy(ctx, ticker); err != nil {
			return errors.Wrapf(err, "warmup: failed to set security by ticker %s", ticker)
		}
	}

	// треб. 4.4/4.5: окна SMA и индексы по свечам целевого дня.
	for i, p := range filtered {
		timeInMinutes := helper.GetPriceTimeInMinutes(p)
		if timeInMinutes == f.config.StartWindowTime {
			f.state.startWindowSMA = indicators.CalculateSMA(filtered, i, 5)
			f.state.startWindowIdx = lo.ToPtr(i)

			f.logger.Info("start window sma",
				zap.String("symbol", symbol),
				zap.Int("time_min", timeInMinutes),
				zap.Int("idx", *f.state.startWindowIdx),
				zap.Float64("sma", *f.state.startWindowSMA))
		}
		if timeInMinutes == f.config.EndWindowTime {
			f.state.endWindowSMA = indicators.CalculateSMA(filtered, i, 5)
			f.state.endWindowIdx = lo.ToPtr(i)

			f.logger.Info("end window sma",
				zap.String("symbol", symbol),
				zap.Int("time_min", timeInMinutes),
				zap.Int("idx", *f.state.endWindowIdx),
				zap.Float64("sma", *f.state.endWindowSMA))
		}
	}

	// треб. 4.6: koef только при обеих ненулевых SMA; иначе — частичный прогрев (koef остаётся nil,
	// EndWindow live досчитает koef до OpenDealTime).
	if f.state.startWindowSMA != nil && f.state.endWindowSMA != nil {
		f.state.koef = lo.ToPtr((*f.state.endWindowSMA - *f.state.startWindowSMA) / *f.state.startWindowSMA)

		f.logger.Info("koef computed",
			zap.String("symbol", symbol),
			zap.Float64("koef", *f.state.koef))
	}

	return nil
}

// HandleCandle обрабатывает свечу с учётом текущей позиции (треб. 14/15, gap_1).
// position == nil — позиция отсутствует/в draft; position != nil (open или pending по 26g) —
// есть позиция/активная заявка. Открытие — при position == nil; закрытие — ТОЛЬКО для
// position.Status == open (26g, треб. 14/15): по pending (активная неисполненная заявка) и
// draft закрытие не генерируется. Сторона закрытия — обратная position.Side (треб. 15, AC-EDGE.12).
func (f *FuturesUniversalClassic) HandleCandle(
	ctx context.Context,
	history *engine.PriceHistory,
	latestCandle *store.PriceCandle,
	position *store.FinamPosition,
	cachedCandle bool) error {
	// Быстрый выход при остановке движка (ctx.Done): не начинаем длинные операции.
	if err := ctx.Err(); err != nil {
		return err
	}

	if f.state.security == nil {
		err := f.setSecurityBy(ctx, latestCandle.Ticker)
		if err != nil {
			return errors.Wrapf(err, "failed to set security by ticker %s", latestCandle.Ticker)
		}
	}

	symbol := helper.CreateSymbolByTicker(latestCandle.Ticker, helper.Futures)
	curTimeInMinutes := helper.GetPriceTimeInMinutes(latestCandle)

	if curTimeInMinutes == f.config.StartWindowTime {
		f.state.startWindowSMA = indicators.CalculateSMA(history.Slice, len(history.Slice)-1, 5)
		f.state.startWindowIdx = lo.ToPtr(len(history.Slice) - 1)
		f.logger.Info("start window sma",
			zap.String("symbol", symbol),
			zap.Int("time_min", curTimeInMinutes),
			zap.Int("idx", *f.state.startWindowIdx),
			zap.Float64("sma", *f.state.startWindowSMA))
	}

	if curTimeInMinutes == f.config.EndWindowTime {
		f.state.endWindowSMA = indicators.CalculateSMA(history.Slice, len(history.Slice)-1, 5)
		f.state.endWindowIdx = lo.ToPtr(len(history.Slice) - 1)
		f.logger.Info("end window sma",
			zap.String("symbol", symbol),
			zap.Int("time_min", curTimeInMinutes),
			zap.Int("idx", *f.state.endWindowIdx),
			zap.Float64("sma", *f.state.endWindowSMA))

		// koef считаем только если есть оба SMA: если StartWindow-свеча была пропущена
		// (startWindowSMA == nil), коэффициент не вычисляем — сделка не откроется.
		if f.state.endWindowSMA != nil && f.state.startWindowSMA != nil {
			f.state.koef = lo.ToPtr((*f.state.endWindowSMA - *f.state.startWindowSMA) / (*f.state.startWindowSMA))
			f.logger.Info("koef computed",
				zap.String("symbol", symbol), zap.Int("time_min", curTimeInMinutes),
				zap.Float64("koef", *f.state.koef))
		}
	}

	// Открытие сделки: нет позиции и есть валидный koef.
	if curTimeInMinutes >= f.config.OpenDealTime && f.state.koef != nil && position == nil {
		if cachedCandle {
			f.logger.Warn("opening skipped: got cached candle",
				zap.String("symbol", symbol), zap.Int("time_min", curTimeInMinutes),
				zap.Float64("koef", *f.state.koef))
			return nil
		}

		openSide := f.getOpenSide()
		if openSide == v1.Side_SIDE_UNSPECIFIED {
			f.logger.Error("open skipped: koef outside thresholds",
				zap.String("symbol", symbol), zap.Int("time_min", curTimeInMinutes),
				zap.Float64("koef", *f.state.koef))
			return nil
		}

		// В последний день обращения фьючерса (LastDayOfAppeal) позицию не открываем: её нельзя
		// штатно закрыть после прекращения торгов. Как прецедент cachedCandle — state не сбрасываем.
		lastDay, err := f.isLastDayOfAppeal(latestCandle.Ticker, latestCandle.Datetime)
		if err != nil {
			return err
		}
		if lastDay {
			f.logger.Warn("open skipped: last day of appeal",
				zap.String("symbol", symbol), zap.Int("time_min", curTimeInMinutes),
				zap.String("trade_code", latestCandle.Ticker))
			return nil
		}

		if err := f.publishSignal(ctx, events.IntentOpen, symbol, openSide, latestCandle.Close, nil); err != nil {
			return err
		}
		f.logSignalDelay("open", symbol, curTimeInMinutes, f.config.OpenDealTime)
		// Как в исходной логике: после открытия окна SMA сбрасываются (коэффициент отыгран).
		f.state.startWindowSMA = nil
		f.state.endWindowSMA = nil
		return nil
	}

	// Раннее закрытие перед неторговым днём: если на следующий календарный день торгов по
	// инструменту нет, не держим открытую позицию до CloseDealTime, а закрываем заранее
	// (в CloseBeforeNonTradingDayTime, напр. 22:30) — не тащим позицию вриск на неторговый день.
	if f.config.CloseBeforeNonTradingDayTime > 0 &&
		position != nil && position.Status == store.PositionStatusOpen &&
		curTimeInMinutes == f.config.CloseBeforeNonTradingDayTime {

		tradingTomorrow, err := f.hasTradingTomorrow(ctx, symbol, latestCandle.Datetime)
		if err != nil {
			return err
		}
		if !tradingTomorrow {
			f.logger.Info("early close before non-trading day",
				zap.String("symbol", symbol), zap.Int("time_min", curTimeInMinutes))
			closed, err := f.closeOpenPosition(ctx, symbol, position, cachedCandle, latestCandle.Close)
			if err != nil {
				return err
			}
			if closed {
				return nil
			}
		}
	}

	// Закрытие сделки: есть ОТКРЫТАЯ позиция (status = open, 26g) на CloseDealTime. По pending
	// (активная неисполненная заявка) и draft закрытие не генерируется — нет фактического исполнения.
	if position != nil && position.Status == store.PositionStatusOpen && curTimeInMinutes >= f.config.CloseDealTime {
		closed, err := f.closeOpenPosition(ctx, symbol, position, cachedCandle, latestCandle.Close)
		if err != nil {
			return err
		}
		if closed {
			f.logSignalDelay("close", symbol, curTimeInMinutes, f.config.CloseDealTime)
			return nil
		}
	}

	// Форс-закрытие в последний день обращения (t-46): если к 15:00 MSK позиция всё ещё ОТКРЫТА
	// (штатный CloseDealTime позже 15:00 / не сработал — напр. переигранная свеча), закрываем
	// принудительно по рынку — страховка от брошенной позиции на экспирации. НЕ по cachedCandle:
	// закрывать обязаны даже на переигранной свече. One-shot флаг — без повторных IntentClose.
	if !f.state.forceCloseSent && position != nil &&
		position.Status == store.PositionStatusOpen && curTimeInMinutes >= engine.LastDayForceCloseMinute {

		lastDay, err := f.isLastDayOfAppeal(latestCandle.Ticker, latestCandle.Datetime)
		if err != nil {
			return err
		}
		if lastDay {
			closed, err := f.forceCloseOpenPosition(ctx, symbol, position, latestCandle.Close)
			if err != nil {
				return err
			}
			f.state.forceCloseSent = closed
			if closed {
				f.logSignalDelay("close", symbol, curTimeInMinutes, engine.LastDayForceCloseMinute)
			}
		}
	}

	return nil
}

// logSignalDelay пишет задержку сигнала и не возвращает ошибку в движок.
func (f *FuturesUniversalClassic) logSignalDelay(signal, symbol string, timeInMinutes, scheduledTimeInMinutes int) {
	delayMinutes := timeInMinutes - scheduledTimeInMinutes
	if delayMinutes <= signalDelayErrorThresholdMinutes {
		return
	}

	f.logger.Error("trading signal processed more than five minutes after scheduled time",
		zap.String("signal", signal),
		zap.String("symbol", symbol),
		zap.Int("time_min", timeInMinutes),
		zap.Int("scheduled_time_min", scheduledTimeInMinutes),
		zap.Int("delay_minutes", delayMinutes))
}

// forceCloseOpenPosition принудительно закрывает ОТКРЫТУЮ позицию в последний день обращения.
// Как closeOpenPosition, но БЕЗ гейта на cachedCandle (переигранная свеча не отменяет обязанность
// закрыть — иначе позиция брошена на экспирации). Возвращает true, если IntentClose размещён.
func (f *FuturesUniversalClassic) forceCloseOpenPosition(ctx context.Context, symbol string, position *store.FinamPosition, closePrice float64) (bool, error) {
	closeSide := f.closeSide(position)
	if closeSide == v1.Side_SIDE_UNSPECIFIED {
		f.logger.Error("force close skipped: unknown position side",
			zap.String("symbol", symbol), zap.String("pos_side", position.Side))
		return false, nil
	}

	if err := f.publishSignal(ctx, events.IntentClose, symbol, closeSide, closePrice, position); err != nil {
		return false, err
	}
	f.logger.Warn("force close placed on last day",
		zap.String("symbol", symbol), zap.String("pos_side", position.Side),
		zap.Int("deadline_min", engine.LastDayForceCloseMinute))
	return true, nil
}

// closeOpenPosition публикует IntentClose для ОТКРЫТОЙ позиции — общий close-путь для штатного
// закрытия на CloseDealTime и раннего закрытия перед неторговым днём. Возвращает true, если
// сигнал закрытия реально размещён (и state.koef сброшен). На cachedCandle (переигранная свеча)
// закрытие пропускается — нет нового исполнения, возвращает false.
func (f *FuturesUniversalClassic) closeOpenPosition(ctx context.Context, symbol string, position *store.FinamPosition, cachedCandle bool, closePrice float64) (bool, error) {
	if cachedCandle {
		koef := float64(0)
		if f.state.koef != nil {
			koef = *f.state.koef
		}
		f.logger.Warn("closing skipped: got cached candle",
			zap.String("symbol", symbol), zap.String("pos_side", position.Side),
			zap.Float64("koef", koef))
		return false, nil
	}

	closeSide := f.closeSide(position)
	if closeSide == v1.Side_SIDE_UNSPECIFIED {
		f.logger.Error("close skipped: unknown position side",
			zap.String("symbol", symbol), zap.String("pos_side", position.Side))
		return false, nil
	}

	if err := f.publishSignal(ctx, events.IntentClose, symbol, closeSide, closePrice, position); err != nil {
		return false, err
	}
	f.state.koef = nil // как в исходной логике: после закрытия коэффициент сбрасывается
	return true, nil
}

// setSecurityBy устанавливает state.security по TradeCode (ticker). securities — обязательная
// зависимость (nil-check в конструкторе), поэтому fail-open ветки nil-стора нет (t-41, верификация).
func (f *FuturesUniversalClassic) setSecurityBy(ctx context.Context, ticker string) error {
	securities, err := f.securities.FindBy(ctx, store.SecurityFilter{TradeCode: ticker})
	if err != nil {
		return errors.Wrapf(err, "failed to find security by trade code %s", ticker)
	}

	switch len(securities) {
	case 0:
		return errors.Errorf("no securities found by trade code %s", ticker)
	case 1:
		f.state.security = securities[0]
		return nil
	default:
		return errors.Errorf("too many(%d) securities found by trade code %s", len(securities), ticker)
	}
}

// isLastDayOfAppeal возвращает true, если на дату свечи tradeCode наступает последний день
// обращения фьючерса (LastDayOfAppeal) — открывать позицию нельзя. При securities == nil
// (или security не найден / LastDayOfAppeal не заполнен) проверка пропускается (fail-open).
func (f *FuturesUniversalClassic) isLastDayOfAppeal(tradeCode string, candleDate time.Time) (bool, error) {
	security := f.state.security
	if security == nil {
		return false, nil // security не закеширован (nil-стора / пропущена загрузка) — fail-open
	}

	candleDay := candleDate.UTC().Truncate(24 * time.Hour)

	if security.LastDayOfAppeal == nil {
		return false, nil
	}
	if security.LastDayOfAppeal.UTC().Truncate(24 * time.Hour).Equal(candleDay) {
		// Одноразовое предупреждение (t-46): не наслаивать флуд на каждый вызов (открытие/форс-блок ≥15:00).
		if !f.state.lastDayAnnounced {
			f.state.lastDayAnnounced = true
			f.logger.Warn("last day of appeal matched",
				zap.String("trade_code", tradeCode),
				zap.String("last_day", security.LastDayOfAppeal.String()))
		}
		return true, nil
	}

	return false, nil
}

// hasTradingTomorrow возвращает true, если по расписанию finam (AssetsService/Schedule) на
// следующий календарный день после candleTime есть хотя бы одна активная торговая сессия,
// покрывающая этот день. Сессии с Type == "CLOSED" (торги закрыты) игнорируются. Символ
// передаётся в том же виде, что и при подписке/размещении (с @RTSX и т.п.).
func (f *FuturesUniversalClassic) hasTradingTomorrow(ctx context.Context, symbol string, candleTime time.Time) (bool, error) {
	resp, err := f.assets.GetSchedule(ctx, symbol)
	if err != nil {
		return false, errors.Wrapf(err, "failed to get schedule for symbol %s", symbol)
	}

	nextDayStart := time.Date(candleTime.Year(), candleTime.Month(), candleTime.Day(), 0, 0, 0, 0, candleTime.Location()).AddDate(0, 0, 1)
	nextDayEnd := nextDayStart.AddDate(0, 0, 1)

	for _, s := range resp.GetSessions() {
		if s == nil || s.GetType() == "CLOSED" {
			continue
		}
		iv := s.GetInterval()
		if iv == nil {
			continue
		}
		if iv.GetStartTime() == nil {
			continue
		}
		st := iv.GetStartTime().AsTime()
		// сессия попадает на «завтра», если её старт раньше конца завтрашнего дня и
		// (интервал открыт ИЛИ её конец позже начала завтрашнего дня)
		if st.Before(nextDayEnd) && (iv.GetEndTime() == nil || iv.GetEndTime().AsTime().After(nextDayStart)) {
			return true, nil
		}
	}
	return false, nil
}

// publishSignal публикует StrategySignal с уникальным RequestID (A1, треб. 6) и логирует.
// RobotID заполняется всегда (N1/Q5); PositionID — ТОЛЬКО на IntentClose, из снапшота позиции
// (N5/AC-EDGE.4): ядро сегмента валидирует его против актуальной открытой позиции робота.
// closePrice — close-цена свечи, на которой стратегия отправила сигнал (t-34, task-3.1; вход/выход
// одинаково, треб. 5/§5): заполняет StrategySignal.Price (используется как signal_entry_price /
// signal_exit_price в позиции, task-3.2). Цена в заявку НЕ передаётся (рыночные заявки, AC-EDGE.2).
func (f *FuturesUniversalClassic) publishSignal(ctx context.Context, intent events.Intent, symbol string, side v1.Side, closePrice float64, position *store.FinamPosition) error {
	reqID := uuid.New()
	sig := &events.StrategySignal{
		Intent:    intent,
		Symbol:    symbol,
		Side:      side,
		Price:     &closePrice,
		RequestID: reqID,
		RobotID:   f.robotID,
		RobotName: f.robotName,
	}
	if intent == events.IntentClose && position != nil {
		sig.PositionID = position.ID
	}
	if err := f.bus.Publish(ctx, sig); err != nil {
		return errors.Wrapf(err, "failed to publish signal intent=%d symbol=%s side=%d", intent, symbol, side)
	}
	f.logger.Info("signal published",
		zap.String("request_id", reqID.String()),
		zap.Int("intent", int(intent)),
		zap.String("symbol", symbol),
		zap.String("side", sideString(side)),
		zap.Float64("close_price", closePrice),
		zap.String("position_id", sig.PositionID))

	return nil
}

// closeSide возвращает сторону закрытия — обратную стороне открытой позиции (треб. 15, AC-EDGE.12).
func (f *FuturesUniversalClassic) closeSide(position *store.FinamPosition) v1.Side {
	return f.getOpponentSide(sideFromString(position.Side))
}

func (f *FuturesUniversalClassic) getOpenSide() v1.Side {
	if f.state.koef == nil {
		return v1.Side_SIDE_UNSPECIFIED
	}

	if *f.state.koef >= f.config.LongThreshold {
		return v1.Side_SIDE_BUY
	}

	if *f.state.koef <= f.config.ShortThreshold {
		return v1.Side_SIDE_SELL
	}

	return v1.Side_SIDE_UNSPECIFIED
}

func (f *FuturesUniversalClassic) getOpponentSide(side v1.Side) v1.Side {
	switch side {
	case v1.Side_SIDE_BUY:
		return v1.Side_SIDE_SELL
	case v1.Side_SIDE_SELL:
		return v1.Side_SIDE_BUY
	default:
		return v1.Side_SIDE_UNSPECIFIED
	}
}

// sideFromString приводит хранимую строку стороны позиции ("BUY"/"SELL") к v1.Side
// (маппинг по образцу posToOrder, треб. 15).
func sideFromString(s string) v1.Side {
	switch s {
	case "BUY":
		return v1.Side_SIDE_BUY
	case "SELL":
		return v1.Side_SIDE_SELL
	default:
		return v1.Side_SIDE_UNSPECIFIED
	}
}

func sideString(s v1.Side) string {
	switch s {
	case v1.Side_SIDE_BUY:
		return "BUY"
	case v1.Side_SIDE_SELL:
		return "SELL"
	default:
		return "UNSPECIFIED"
	}
}
