// Пакет risk_management определяет границу определения размера позиции (задел под risk-manager, 1.4).
//
// Размер позиции вынесен из стратегии: стратегия присылает сигнал БЕЗ сайза, а решение
// «сколько открыть» принимает RiskManager — зависимость position-ядра. Это единственный слой,
// который видит весь портфель (PositionBook), поэтому граница живёт здесь, а не в стратегии.
package risk_management

import (
	"context"

	v1 "github.com/FinamWeb/finam-trade-api/go/grpc/tradeapi/v1"
	"github.com/shopspring/decimal"
)

// SizeRequest — минимальный контекст для расчёта размера открываемой позиции.
type SizeRequest struct {
	AccountID string
	RobotID   string
	Symbol    string
	Side      v1.Side

	// Price и PriceStep — действующие цены инструмента; риск-менеджер сам решает, откуда их
	// брать (свой клиент Finam либо hint из ядра), см. задел в SizeRequest.
	Price     decimal.Decimal
	PriceStep decimal.Decimal
}

// RiskManager определяет размер позиции, который реально открыть по сигналу робота.
// Зависимость position-ядра (PositionBook): вызывается ядром на открытии и видит весь
// портфель, поэтому живёт здесь, а не в стратегии.
type RiskManager interface {
	// ComputePositionSize возвращает десятичный размер открываемой позиции (t-34, R4.1/§10):
	// размер — десятичный (дробные лоты), цены/сигналы — отдельно (float). Ядро читает
	// signed-знак; возврат <=0 = детерминированный отказ открытия (AC-EDGE-RISK.1).
	ComputePositionSize(ctx context.Context, req *SizeRequest) (decimal.Decimal, error)
}

// defaultSize — временный захардкоженный размер, возвращаемый FixedAllocationRisk.
var defaultSize = decimal.NewFromInt(4)

// FixedAllocationRisk — placeholder-реализация RiskManager.
//
// ПОКА возвращает захардкоженный сайз (временное решение): реальная формула (доля капитала,
// лимиты/риск) подключится позже, не меняя границу интерфейса.
type FixedAllocationRisk struct {
	// Size — возвращаемый размер (по умолчанию defaultSize). Вынесен в поле для тестов/настройки.
	Size decimal.Decimal
}

// NewFixedAllocationRisk создаёт placeholder-риск-менеджер с размером по умолчанию.
func NewFixedAllocationRisk() *FixedAllocationRisk {
	return &FixedAllocationRisk{Size: defaultSize}
}

// ComputePositionSize возвращает настроенный размер открываемой позиции (AC-HAPPY-RISK.1).
//
// Значение возвращается «как есть»: контракт с ядром — возврат <=0 означает детерминированный отказ
// открытия (ядро не размещает заявку, AC-EDGE-RISK.1), отрицательный — инвариант-ошибка на стороне
// ядра. Поэтому Size не подменяется дефолтом на ноль (0 должен дойти до ядра как отказ).
func (r *FixedAllocationRisk) ComputePositionSize(ctx context.Context, req *SizeRequest) (decimal.Decimal, error) {
	return r.Size, nil
}
