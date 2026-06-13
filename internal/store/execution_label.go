package store

import (
	"time"
)

// ExecutionLabel — метка (параметр конфига)
type ExecutionLabel struct {
	ID        string    `json:"id"`
	Name      string    `json:"name"` // keep_period, commission_rate, etc.
	CreatedAt time.Time `json:"created_at"`
}

// ExecutionLabelValue — значение метки
type ExecutionLabelValue struct {
	ID        string    `json:"id"`
	LabelID   string    `json:"label_id"`
	Value     string    `json:"value"` // "1", "0.00049", "alfa"
	CreatedAt time.Time `json:"created_at"`
}

// ExecutionLabelBinding — связь прогона со значением метки (публичный интерфейс)
type ExecutionLabelBinding struct {
	Execution   *TradingSystemExecution
	LabelValue  *ExecutionLabelValue
	CreatedAt   time.Time
}

// ExecutionLabelBindingRaw — внутренняя структура для работы с БД
type ExecutionLabelBindingRaw struct {
	ExecutionID  string    `json:"execution_id"`
	LabelValueID string    `json:"label_value_id"`
	CreatedAt    time.Time `json:"created_at"`
}