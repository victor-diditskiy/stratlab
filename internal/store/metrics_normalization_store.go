package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"sort"
	"strings"

	"github.com/google/uuid"
	"github.com/pkg/errors"
)

// LegacyMetricsSnapshot содержит неизменяемые источники и текущие статусы под row lock.
type LegacyMetricsSnapshot struct {
	ExecutionID string
	Raw         json.RawMessage
	Provenance  MetricsProvenance
	Context     *MetricsContext
	Deals       []*Deal
	Capital     map[string]json.RawMessage
}

// LegacyMetricsPatch изменяет значения и доказательства в одной транзакции.
// Keys Values имеют вид general.field или execution.profit_rel.
type LegacyMetricsPatch struct {
	Values     map[string]json.RawMessage
	Capital    map[string]json.RawMessage // report ID -> JSON data
	Provenance MetricsProvenance
}

type MetricsNormalizationStore struct{ db *sql.DB }

func NewMetricsNormalizationStore(db *sql.DB) *MetricsNormalizationStore {
	return &MetricsNormalizationStore{db: db}
}

// LegacyExecutionIDs не читает payload и ограничивает даже последнюю порцию размером limit.
func (s *MetricsNormalizationStore) LegacyExecutionIDs(ctx context.Context, after string, limit int) ([]string, error) {
	if limit <= 0 {
		return nil, errors.New("normalization batch limit must be positive")
	}
	if after == "" {
		after = uuid.Nil.String()
	} else if _, err := uuid.Parse(after); err != nil {
		return nil, errors.Wrap(err, "invalid normalization cursor")
	}
	rows, err := s.db.QueryContext(ctx, `SELECT id FROM trading_system_executions
 WHERE metrics_legacy_raw IS NOT NULL AND id > $1::uuid ORDER BY id LIMIT $2`, after, limit)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var ids []string
	for rows.Next() {
		var id string
		if err := rows.Scan(&id); err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	return ids, rows.Err()
}

// NormalizeLegacyExecution сериализует конкурирующие normalizers по execution.
// Callback выполняется под блокировкой; ошибка или отмена откатывает всю запись.
func (s *MetricsNormalizationStore) NormalizeLegacyExecution(ctx context.Context, id string,
	build func(LegacyMetricsSnapshot) (LegacyMetricsPatch, error)) (err error) {
	tx, err := s.db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer func() {
		if rollbackErr := tx.Rollback(); rollbackErr != nil && rollbackErr != sql.ErrTxDone {
			err = errors.Wrapf(rollbackErr, "rollback normalization after %v", err)
		}
	}()
	snapshot := LegacyMetricsSnapshot{ExecutionID: id}
	var provenance, metricsContext []byte
	err = tx.QueryRowContext(ctx, `SELECT metrics_legacy_raw,metrics_provenance,metrics_context FROM trading_system_executions WHERE id=$1 FOR UPDATE`, id).
		Scan(&snapshot.Raw, &provenance, &metricsContext)
	if err != nil {
		return err
	}
	if len(snapshot.Raw) == 0 {
		return errors.New("execution has no legacy snapshot")
	}
	if err := json.Unmarshal(provenance, &snapshot.Provenance); err != nil {
		return err
	}
	if len(metricsContext) > 0 && string(metricsContext) != "null" {
		var metricContext MetricsContext
		if err := json.Unmarshal(metricsContext, &metricContext); err != nil {
			return errors.Wrap(err, "decode normalization metric context")
		}
		snapshot.Context = &metricContext
	}
	snapshot.Deals, err = NewDealStore(s.db).FindBy(WithTx(ctx, tx), DealFilter{ExecutionID: id})
	if err != nil {
		return errors.Wrap(err, "load normalization deals")
	}
	rows, err := tx.QueryContext(ctx, `SELECT id,data FROM reports WHERE execution_id=$1 AND report_type='capital' ORDER BY id FOR UPDATE`, id)
	if err != nil {
		return err
	}
	snapshot.Capital = make(map[string]json.RawMessage)
	for rows.Next() {
		var reportID string
		var data json.RawMessage
		if err := rows.Scan(&reportID, &data); err != nil {
			rows.Close()
			return err
		}
		snapshot.Capital[reportID] = data
	}
	if err := rows.Err(); err != nil {
		rows.Close()
		return err
	}
	if err := rows.Close(); err != nil {
		return err
	}
	patch, err := build(snapshot)
	if err != nil {
		return err
	}
	if err := ctx.Err(); err != nil {
		return err
	}
	keys := make([]string, 0, len(patch.Values))
	for field := range patch.Values {
		keys = append(keys, field)
	}
	sort.Strings(keys)
	for _, field := range keys {
		if snapshot.Provenance[field].State == "canonical" {
			return errors.Errorf("refuse to overwrite canonical metric %s", field)
		}
		if _, exists := patch.Provenance[field]; !exists {
			return errors.Errorf("normalization value lacks provenance: %s", field)
		}
		table, column := "", ""
		if field == "execution.profit_rel" {
			table, column = "trading_system_executions", "profit_rel"
		} else if strings.HasPrefix(field, "general.") {
			candidate := strings.TrimPrefix(field, "general.")
			for _, allowed := range generalMetricColumns {
				if candidate == allowed {
					table, column = "reports_general", candidate
					break
				}
			}
		}
		if table == "" {
			return errors.Errorf("unsupported normalization field %q", field)
		}
		idColumn := "execution_id"
		if table == "trading_system_executions" {
			idColumn = "id"
		}
		// Идентификаторы выбираются только из статического каталога выше.
		result, err := tx.ExecContext(ctx, `UPDATE `+table+` SET `+column+`=(jsonb_populate_record(NULL::`+table+`,jsonb_build_object($1::text,$2::jsonb))).`+column+` WHERE `+idColumn+`=$3`, column, string(patch.Values[field]), id)
		if err != nil {
			return err
		}
		if err := requireNormalizationRow(result); err != nil {
			return err
		}
		if table == "reports_general" {
			// Историческая JSONB копия получает то же значение до публикации provenance.
			// Иначе detail мог бы выдать старое raw число под новым canonical marker.
			if _, err := tx.ExecContext(ctx, `UPDATE reports SET data=jsonb_set(data,ARRAY[$1::text],$2::jsonb)
	 WHERE execution_id=$3 AND report_type='general'`, column, string(patch.Values[field]), id); err != nil {
				return err
			}
		}
	}
	for reportID, data := range patch.Capital {
		result, err := tx.ExecContext(ctx, `UPDATE reports SET data=$1 WHERE id=$2 AND execution_id=$3 AND report_type='capital'`, string(data), reportID, id)
		if err != nil {
			return err
		}
		if err := requireNormalizationRow(result); err != nil {
			return err
		}
	}
	if len(patch.Provenance) > 0 {
		for field, entry := range patch.Provenance {
			if old := snapshot.Provenance[field]; old.State == "canonical" && old != entry {
				return errors.Errorf("refuse to overwrite canonical provenance %s", field)
			}
		}
		encoded, err := json.Marshal(patch.Provenance)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, `UPDATE trading_system_executions SET metrics_provenance=metrics_provenance || $2::jsonb WHERE id=$1`, id, string(encoded)); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func requireNormalizationRow(result sql.Result) error {
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count != 1 {
		return errors.Errorf("normalization expected one row, updated %d", count)
	}
	return nil
}
