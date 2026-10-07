package trading_system

// Clone копирует mutable поля конфигов для независимых запусков.
func (c *SimpleConfig) Clone() *SimpleConfig {
	if c == nil {
		return nil
	}
	copy := *c
	if c.DateFrom != nil {
		value := *c.DateFrom
		copy.DateFrom = &value
	}
	if c.DateTo != nil {
		value := *c.DateTo
		copy.DateTo = &value
	}
	if c.CommissionRate != nil {
		value := *c.CommissionRate
		copy.CommissionRate = &value
	}
	if c.StartCapital != nil {
		value := *c.StartCapital
		copy.StartCapital = &value
	}
	if c.RiskFreeRate != nil {
		value := *c.RiskFreeRate
		copy.RiskFreeRate = &value
	}
	if c.AbsoluteCommission != nil {
		value := *c.AbsoluteCommission
		copy.AbsoluteCommission = &value
	}
	if c.IdempotencyKey != nil {
		copy.IdempotencyKey = append([]string{}, c.IdempotencyKey...)
	}
	if c.Tickers != nil {
		copy.Tickers = append([]string{}, c.Tickers...)
	}
	return &copy
}

func (c *MomentumConfig) Clone() *MomentumConfig {
	if c == nil {
		return nil
	}
	copy := *c
	if c.DateFrom != nil {
		value := *c.DateFrom
		copy.DateFrom = &value
	}
	if c.DateTo != nil {
		value := *c.DateTo
		copy.DateTo = &value
	}
	if c.StartCapital != nil {
		value := *c.StartCapital
		copy.StartCapital = &value
	}
	if c.CommissionRate != nil {
		value := *c.CommissionRate
		copy.CommissionRate = &value
	}
	if c.AbsoluteCommission != nil {
		value := *c.AbsoluteCommission
		copy.AbsoluteCommission = &value
	}
	if c.IdempotencyKey != nil {
		copy.IdempotencyKey = append([]string{}, c.IdempotencyKey...)
	}
	if c.RiskFreeRate != nil {
		value := *c.RiskFreeRate
		copy.RiskFreeRate = &value
	}
	if c.MinMomentumValue != nil {
		value := *c.MinMomentumValue
		copy.MinMomentumValue = &value
	}
	if c.MaxMomentumValue != nil {
		value := *c.MaxMomentumValue
		copy.MaxMomentumValue = &value
	}
	if c.Blacklist != nil {
		copy.Blacklist = append([]string{}, c.Blacklist...)
	}
	return &copy
}

func (c *DivFarmingConfig) Clone() *DivFarmingConfig {
	if c == nil {
		return nil
	}
	copy := *c
	if c.StartCapital != nil {
		value := *c.StartCapital
		copy.StartCapital = &value
	}
	if c.RiskFreeRate != nil {
		value := *c.RiskFreeRate
		copy.RiskFreeRate = &value
	}
	if c.CommissionRate != nil {
		value := *c.CommissionRate
		copy.CommissionRate = &value
	}
	if c.AbsoluteCommission != nil {
		value := *c.AbsoluteCommission
		copy.AbsoluteCommission = &value
	}
	if c.MarginCommissionRate != nil {
		value := *c.MarginCommissionRate
		copy.MarginCommissionRate = &value
	}
	if c.AllocationPerPosition != nil {
		value := *c.AllocationPerPosition
		copy.AllocationPerPosition = &value
	}
	if c.DivSizeFrom != nil {
		value := *c.DivSizeFrom
		copy.DivSizeFrom = &value
	}
	if c.DivSizeTo != nil {
		value := *c.DivSizeTo
		copy.DivSizeTo = &value
	}
	if c.CutOffByProfit != nil {
		value := *c.CutOffByProfit
		copy.CutOffByProfit = &value
	}
	if c.Blacklist != nil {
		copy.Blacklist = append([]string{}, c.Blacklist...)
	}
	if c.IdempotencyKey != nil {
		copy.IdempotencyKey = append([]string{}, c.IdempotencyKey...)
	}
	return &copy
}

func (c *DivFarmingLongConfig) Clone() *DivFarmingLongConfig {
	return (*DivFarmingLongConfig)((*DivFarmingConfig)(c).Clone())
}
func (c *DivFarmingMomentumConfig) Clone() *DivFarmingMomentumConfig {
	return (*DivFarmingMomentumConfig)((*DivFarmingConfig)(c).Clone())
}
