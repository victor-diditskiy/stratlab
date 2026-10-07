-- +goose Up
-- +goose StatementBegin
ALTER TABLE public.trading_system_executions
    ADD COLUMN metrics_contract_version TEXT,
    ADD COLUMN result_fingerprint TEXT,
    ADD COLUMN metrics_context JSONB,
    ADD COLUMN metrics_provenance JSONB NOT NULL DEFAULT '{}'::jsonb,
    ADD COLUMN metrics_legacy_raw JSONB;

UPDATE public.trading_system_executions e
SET metrics_legacy_raw = jsonb_build_object(
    'execution', to_jsonb(e) - 'metrics_legacy_raw',
    'general', (SELECT to_jsonb(g) - 'math_expectation' FROM public.reports_general g WHERE g.execution_id=e.id),
    'capital', (SELECT COALESCE(jsonb_agg(to_jsonb(r) ORDER BY r.created_at,r.id), '[]'::jsonb)
                FROM public.reports r WHERE r.execution_id=e.id AND r.report_type='capital')
);

UPDATE public.trading_system_executions e
SET metrics_provenance = COALESCE((
    SELECT jsonb_object_agg('general.' || field_name,
        jsonb_build_object('state','unknown','reason','legacy_without_evidence'))
    FROM unnest(ARRAY[
        'total_profit','total_commission','total_slippage','deal_count','win_count','total_win_profit',
        'max_consecutive_wins','lose_count','total_loss','max_consecutive_losses',
        'total_commission_percent','total_slippage_percent','profit_percent','total_mfe','total_mae',
        'total_mfe_percent','total_mae_percent','annual_return','monthly_return','avg_profit','avg_profit_percent',
        'win_percent','avg_win_profit','avg_win_percent','lose_percent','avg_loss','avg_loss_percent',
        'max_drawdown','max_drawdown_date','fixed_max_drawdown','fixed_max_drawdown_date',
        'max_drawdown_percent','fixed_max_drawdown_percent','max_drawdown_period_days',
        'max_drawdown_period_start','max_drawdown_period_end','profit_factor','recovery_factor',
        'fixed_recovery_factor','payoff_ratio','sharpe_ratio','sortino_ratio','win_loss_ratio','max_win_to_avg_win',
        'calmar_ratio','avg_mfe','avg_mae','break_even_count','break_even_percent',
        'avg_bars','median_bars','min_bars','max_bars','avg_win_bars','avg_loss_bars',
        'semideviation','upside_semideviation','downside_semideviation',
        'deviation_stability','consecutive_loss_drag','std_dev','std_negative_dev'
    ]) AS fields(field_name)
), '{}'::jsonb)
    || jsonb_build_object(
        'execution.profit_rel', jsonb_build_object('state','unknown','reason','legacy_without_evidence'),
        'capital.points', jsonb_build_object('state','unknown','reason','legacy_without_evidence'));

UPDATE public.trading_system_executions
SET metrics_legacy_raw = metrics_legacy_raw || jsonb_build_object('provenance', metrics_provenance);

CREATE FUNCTION public.t67_metrics_legacy_raw_immutable() RETURNS trigger LANGUAGE plpgsql AS $$
BEGIN
    IF OLD.metrics_legacy_raw IS NOT NULL AND NEW.metrics_legacy_raw IS DISTINCT FROM OLD.metrics_legacy_raw THEN
        RAISE EXCEPTION 't-67 legacy raw snapshot is immutable';
    END IF;
    RETURN NEW;
END $$;
CREATE TRIGGER trg_t67_metrics_legacy_raw_immutable
    BEFORE UPDATE OF metrics_legacy_raw ON public.trading_system_executions
    FOR EACH ROW EXECUTE FUNCTION public.t67_metrics_legacy_raw_immutable();

ALTER TABLE public.deals ADD COLUMN report_ordinal INTEGER;
ALTER TABLE public.deals ADD CONSTRAINT deals_report_ordinal_nonnegative
    CHECK (report_ordinal IS NULL OR report_ordinal >= 0);
CREATE UNIQUE INDEX uq_deals_execution_report_ordinal
    ON public.deals(execution_id, report_ordinal) WHERE report_ordinal IS NOT NULL;

-- Удаляем только прежнюю уникальность пользовательского ключа.
-- Остальные unique constraints/indexes не относятся к result identity.
DO $$ DECLARE c record; BEGIN
    FOR c IN SELECT conname FROM pg_constraint
      WHERE conrelid='public.trading_system_executions'::regclass AND contype='u'
        AND ARRAY(SELECT a.attname::text FROM unnest(conkey) k
                  JOIN pg_attribute a ON a.attrelid=conrelid AND a.attnum=k ORDER BY a.attname)
            IN (ARRAY['idempotency_key'], ARRAY['idempotency_key','ts_name'])
    LOOP EXECUTE format('ALTER TABLE public.trading_system_executions DROP CONSTRAINT %I', c.conname); END LOOP;
    FOR c IN SELECT i.indexrelid::regclass AS index_name FROM pg_index i
      WHERE i.indrelid='public.trading_system_executions'::regclass
        AND i.indisunique AND NOT i.indisprimary AND i.indpred IS NULL AND i.indexprs IS NULL
        AND NOT EXISTS (SELECT 1 FROM pg_constraint WHERE conindid=i.indexrelid)
        AND ARRAY(SELECT a.attname::text FROM unnest(i.indkey) WITH ORDINALITY k(attnum,n)
                  JOIN pg_attribute a ON a.attrelid=i.indrelid AND a.attnum=k.attnum
                  WHERE k.n<=i.indnkeyatts ORDER BY a.attname)
            IN (ARRAY['idempotency_key'], ARRAY['idempotency_key','ts_name'])
    LOOP EXECUTE format('DROP INDEX %s', c.index_name); END LOOP;
END $$;
UPDATE public.trading_system_executions SET result_fingerprint='legacy:' || id::text;
CREATE UNIQUE INDEX uq_executions_result_identity
    ON public.trading_system_executions(ts_name,idempotency_key,result_fingerprint);
-- Legacy identity не совпадает с SHA-256 нового запуска.

-- Отказ до изменения схемы, если появились новые facts, identity или provenance.
CREATE FUNCTION public.t67_assert_legacy_down() RETURNS void LANGUAGE plpgsql AS $$
BEGIN
    IF EXISTS (
        SELECT 1 FROM public.trading_system_executions e
        WHERE e.metrics_legacy_raw IS NULL
           OR e.metrics_contract_version IS NOT NULL
           OR e.result_fingerprint IS DISTINCT FROM ('legacy:' || e.id::text)
           OR e.metrics_context IS NOT NULL
           OR e.metrics_provenance IS DISTINCT FROM e.metrics_legacy_raw -> 'provenance'
           OR (to_jsonb(e) - ARRAY['metrics_legacy_raw','metrics_contract_version','result_fingerprint','metrics_context','metrics_provenance'])
              IS DISTINCT FROM ((e.metrics_legacy_raw -> 'execution') - ARRAY['metrics_contract_version','result_fingerprint','metrics_context','metrics_provenance'])
           OR (SELECT COALESCE(jsonb_agg(to_jsonb(r) ORDER BY r.created_at,r.id), '[]'::jsonb)
               FROM public.reports r WHERE r.execution_id=e.id AND r.report_type='capital')
              IS DISTINCT FROM e.metrics_legacy_raw -> 'capital'
           OR COALESCE((SELECT (to_jsonb(g) - ARRAY['math_expectation','payoff_ratio','win_rate',
                           'break_even_count','break_even_percent','avg_bars','median_bars',
                           'min_bars','max_bars','avg_win_bars','avg_loss_bars'])
                      || jsonb_build_object('win_rate', COALESCE(to_jsonb(g)->'payoff_ratio',to_jsonb(g)->'win_rate'))
               FROM public.reports_general g WHERE g.execution_id=e.id), 'null'::jsonb)
              IS DISTINCT FROM e.metrics_legacy_raw -> 'general'
    ) OR EXISTS (SELECT 1 FROM public.deals WHERE report_ordinal IS NOT NULL)
      OR EXISTS (
        SELECT 1 FROM public.reports_general g,
          LATERAL jsonb_each(to_jsonb(g)) f
        WHERE f.key IN ('break_even_count','break_even_percent','avg_bars','median_bars',
                        'min_bars','max_bars','avg_win_bars','avg_loss_bars')
          AND f.value <> 'null'::jsonb
    ) THEN
        RAISE EXCEPTION 't-67 report fields DOWN refused: identity, facts or provenance differ from legacy snapshot';
    END IF;
END $$;
-- +goose StatementEnd

-- +goose Down
-- +goose StatementBegin
SELECT public.t67_assert_legacy_down();
DROP FUNCTION public.t67_assert_legacy_down();
DROP INDEX IF EXISTS public.uq_executions_result_identity;
CREATE UNIQUE INDEX idx_executions_idempotency_key ON public.trading_system_executions(ts_name,idempotency_key);
ALTER TABLE public.deals DROP CONSTRAINT deals_report_ordinal_nonnegative;
DROP INDEX IF EXISTS public.uq_deals_execution_report_ordinal;
ALTER TABLE public.deals DROP COLUMN report_ordinal;
DROP TRIGGER IF EXISTS trg_t67_metrics_legacy_raw_immutable ON public.trading_system_executions;
DROP FUNCTION IF EXISTS public.t67_metrics_legacy_raw_immutable();
ALTER TABLE public.trading_system_executions DROP COLUMN metrics_legacy_raw,
    DROP COLUMN metrics_provenance, DROP COLUMN metrics_context,
    DROP COLUMN result_fingerprint, DROP COLUMN metrics_contract_version;
ALTER TABLE public.trading_system_executions
    ADD CONSTRAINT trading_system_executions_idempotency_key_key UNIQUE(idempotency_key);
-- +goose StatementEnd
