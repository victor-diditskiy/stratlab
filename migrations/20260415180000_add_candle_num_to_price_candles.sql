-- +goose Up
-- +goose StatementBegin
-- Migration: Add candle_num column and index to price_candles table

ALTER TABLE public.price_candles ADD COLUMN IF NOT EXISTS candle_num INTEGER NOT NULL DEFAULT 0;

CREATE INDEX IF NOT EXISTS idx_price_candles_ticker_timeframe_candle_num
    ON public.price_candles (ticker, timeframe, candle_num);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
DROP INDEX IF EXISTS idx_price_candles_ticker_timeframe_candle_num;
ALTER TABLE public.price_candles DROP COLUMN IF EXISTS candle_num;
-- +goose StatementEnd