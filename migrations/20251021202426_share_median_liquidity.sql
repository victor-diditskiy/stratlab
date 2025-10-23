-- +goose Up
-- +goose StatementBegin
CREATE MATERIALIZED VIEW shares_median_liquidity AS
select ticker, percentile_cont(0.5) WITHIN GROUP (ORDER BY liquidity desc) as liquidity
from daily_prices dp
where to_char(dp.datetime, 'yyyy-mm-dd') between '2025-09-19' and '2025-10-19'
group by dp.ticker
order by liquidity desc;

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop materialized view shares_median_liquidity;
-- +goose StatementEnd
