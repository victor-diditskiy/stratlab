package deals

import "github.com/victor-diditskiy/stratlab/internal/store"

// Re-export Deal and DealType from store
type Deal = store.Deal
type DealType = store.DealType

const (
	ShortType DealType = store.DealTypeShort
	LongType  DealType = store.DealTypeLong
)