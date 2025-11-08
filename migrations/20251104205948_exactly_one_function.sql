-- +goose Up
-- +goose StatementBegin
CREATE OR REPLACE FUNCTION exactly_one_agg_func(anyelement, anyelement)
RETURNS anyelement AS $$
SELECT $2;
$$ LANGUAGE SQL IMMUTABLE;

CREATE AGGREGATE EXACTLY_ONE(anyelement) (
    SFUNC = exactly_one_agg_func,
    STYPE = anyelement
);

-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
drop aggregate EXACTLY_ONE(anyelement);
drop function exactly_one_agg_func;
-- +goose StatementEnd
