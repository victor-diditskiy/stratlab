-- +goose Up
-- +goose StatementBegin
CREATE MATERIALIZED VIEW momentum AS
select ps.ticker,
       to_char(ps.datetime, 'yyyy-mm-dd') as datetime,
       round(CAST(float8 ((ps.sma5-ps.sma50)/ps.sma5*100) as numeric), 2) as "5/50",
       round(CAST(float8 ((ps.sma10-ps.sma100)/ps.sma10*100) as numeric), 2) as "10/100",
       round(CAST(float8 ((ps.sma20-ps.sma200)/ps.sma20*100) as numeric), 2) as "20/200"
from prices_sma ps
         left join shares_median_liquidity sml on sml.ticker  = ps.ticker
where sml.liquidity > 25000000;

create index idx_momentum_date on momentum(datetime)

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop materialized view momentum;
-- +goose StatementEnd
