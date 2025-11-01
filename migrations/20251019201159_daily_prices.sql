-- +goose Up
-- +goose StatementBegin
CREATE SEQUENCE daily_price_id_seq START 1;

create materialized view daily_prices as
with daily_price as (
    select rpm.ticker, to_char(rpm.datetime, 'yyyy-mm-dd') as date, max(rpm.datetime) as datetime, min(low), max(high)
    from raw_prices_1m rpm
    group by rpm.ticker, to_char(rpm.datetime, 'yyyy-mm-dd')
)
select nextval('daily_price_id_seq') as id, d.*, (
    select r1.open
    from raw_prices_1m as r1
    where r1.ticker = d.ticker
      and (r1.datetime between d.date::date and d.date::date + interval '1 day')
    order by r1.datetime asc
    limit 1
    ) as open,
			(
				select r1.close
				from raw_prices_1m as r1
				where r1.ticker = d.ticker
					and (r1.datetime between d.date::date and d.date::date + interval '1 day')
				order by r1.datetime desc
				limit 1
			) as close,
			(
				select sum(r1.volume)
				from raw_prices_1m as r1
				where r1.ticker = d.ticker
					and (r1.datetime between d.date::date and d.date::date + interval '1 day')
			) as volume,
			(
				select sum(r1.value)
				from raw_prices_1m as r1
				where r1.ticker = d.ticker
					and (r1.datetime between d.date::date and d.date::date + interval '1 day')
			) as value
from daily_price as d;

CREATE INDEX daily_prices_id_idx
    ON daily_prices (id);

CREATE INDEX daily_prices_ticker_idx
    ON daily_prices (ticker);

CREATE INDEX daily_prices_datetime_idx
    ON daily_prices (datetime);
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop materialized view daily_prices;

drop sequence daily_price_id_seq;
-- +goose StatementEnd
