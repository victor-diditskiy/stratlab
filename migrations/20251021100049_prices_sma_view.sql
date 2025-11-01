-- +goose Up
-- +goose StatementBegin
CREATE MATERIALIZED VIEW prices_sma AS
select dp.ticker, dp.datetime,
        (
            select avg(dp2.close)
            from daily_prices dp2
            where dp2.id in (
                    select id
                    from daily_prices dp3
                    where dp3.ticker = dp.ticker and dp3.datetime < dp.datetime
                    order by dp3.datetime desc
                    limit 5
            )
	    ) as sma5
from daily_prices dp
order by dp.ticker, dp.datetime desc;

CREATE INDEX prices_sma_ticker
    ON prices_sma (ticker);

CREATE INDEX prices_sma_datetime
    ON prices_sma (datetime);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop materialized view prices_sma;
-- +goose StatementEnd
