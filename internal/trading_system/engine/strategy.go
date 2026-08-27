package engine

import (
	"context"
	"github.com/victor-diditskiy/finam-downloader/internal/store"
)

type Strategy interface {
	Name() string
	HandleCandle(ctx context.Context, history *PriceHistory, latestCandle *store.PriceCandle) error
}
