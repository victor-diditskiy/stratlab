// external_disposition.go — операторский external disposition raw-фактов (t-53, phase-3 task-3.3;
// REQ-011/CON-010, AC-HAPPY-003, AC-ERR-002). External означает подтверждённое отсутствие robot
// attribution и устанавливается ТОЛЬКО по явному disposition с обязательными source, actor, time
// (occurred_at) и reason — валидацию обязательных полей и идемпотентность по стабильному
// disposition_key выполняет store (phase-1 task-1.2, validateRawTradeDisposition/InsertDisposition);
// пользовательский путь валидацию не дублирует. Решение account-scoped; конфликтующее disposition НЕ
// заменяет сохранённое (CON-010). Статус меняется только явным CAS MarkExternalWithDisposition
// поверх сохранённого audit-записи (CON-010, store-уровень не создаёт book-эффектов).
//
// Book-эффектов нет (CON-003): external факт остаётся в account ledger и не меняет robot position
// (AC-HAPPY-003). Disposition на attributed/conflict-факт — несовместимое позднее evidence →
// conflict (REQ-011); сохранённая attribution/сохранённый disposition не заменяются (CON-010).
package attribution

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/pkg/errors"
	"go.uber.org/zap"
	"go.uber.org/zap/zapcore"

	"github.com/victor-diditskiy/finam-downloader/internal/store"
	"github.com/victor-diditskiy/finam-downloader/internal/types"
)

// DispositionStore — узкий интерфейс audit-реестра dispositions (t-53 phase-1 task-1.2).
// Реализация — *store.RawTradeDispositionStore (идемпотентность по (account, trade, disposition_key),
// конфликт содержимого — typed ContentConflictError, CON-010).
type DispositionStore interface {
	InsertDisposition(ctx context.Context, accountID string, d *store.RawTradeDisposition) (store.RawDispositionInsertOutcome, error)
	GetRawDisposition(ctx context.Context, accountID, brokerTradeID, dispositionKey string) (*store.RawTradeDisposition, error)
	GetDispositionsByAccount(ctx context.Context, accountID string, filter store.RawDispositionFilter) ([]*store.RawTradeDisposition, error)
}

// DispositionInput — данные решения оператора/авторитетного источника (REQ-011): обязательные
// Source/Actor/OccurredAt/Reason, стабильный DispositionKey, опциональный Payload (JSON).
type DispositionInput struct {
	Source         string
	Actor          string
	OccurredAt     time.Time
	Reason         string
	DispositionKey string
	Payload        json.RawMessage
}

// ExternalOutcome — исход ApplyDisposition.
type ExternalOutcome uint8

const (
	// ExternalApplied — unresolved → external (AC-HAPPY-003): audit-запись сохранена, статус external.
	ExternalApplied ExternalOutcome = iota + 1
	// ExternalReplay — идемпотентный повтор того же решения (тот же disposition_key): факт уже
	// external, сохранённое решение не изменяется (REQ-015/CON-010).
	ExternalReplay
	// ExternalConflictRecorded — disposition применён к attributed/conflict-факту: несовместимое
	// позднее evidence → conflict до аудированного разрешения (REQ-011, CON-004); audit-запись
	// сохранена, сохранённое решение/attribution не заменяются (CON-010).
	ExternalConflictRecorded
)

// String — человекочитаемое имя исхода (логи, REQ-016).
func (o ExternalOutcome) String() string {
	switch o {
	case ExternalApplied:
		return "applied"
	case ExternalReplay:
		return "replay"
	case ExternalConflictRecorded:
		return "conflict_recorded"
	default:
		return "unknown"
	}
}

// ExternalDispositionConflictError — повторный external по тому же факту с другим disposition_key
// (CON-010): конфликтующее решение не заменяет сохранённое и требует отдельного audit resolution.
// Audit-запись конфликтующей попытки сохранена (не заменяет существующую); статус факта не меняется.
type ExternalDispositionConflictError struct {
	AccountID     string
	BrokerTradeID string
	ExistingKey   string
	IncomingKey   string
}

func (e *ExternalDispositionConflictError) Error() string {
	return fmt.Sprintf("external disposition conflict for raw trade %s/%s: key %q conflicts with existing disposition %q (CON-010: saved decision is not replaced)",
		e.AccountID, e.BrokerTradeID, e.IncomingKey, e.ExistingKey)
}

// ExternalDispositionService — применение external disposition (task-3.3).
type ExternalDispositionService struct {
	attr         *AttributionService
	dispositions DispositionStore
	metrics      DispositionMetrics
	logger       *zap.Logger
}

// DispositionMetrics — узкий интерфейс счётчиков исходов external disposition (t-53 phase-4
// task-4.1; REQ-016, CON-008): реализация — *monitoring.RawIntakeMetrics (DI — task-4.2); nil —
// no-op. Аргумент — только bounded-категория исхода; broker IDs в labels запрещены (CON-008).
type DispositionMetrics interface {
	RawDispositionOutcome(outcome string)
}

// SetMetrics подключает счётчики (DI — task-4.2). Идемпотентно; nil — no-op.
func (s *ExternalDispositionService) SetMetrics(m DispositionMetrics) {
	if m == nil {
		return
	}
	s.metrics = m
}

// NewExternalDispositionService создаёт сервис external disposition. logger необязателен (nil → nop).
func NewExternalDispositionService(attr *AttributionService, dispositions DispositionStore, logger *zap.Logger) *ExternalDispositionService {
	if logger == nil {
		logger = zap.NewNop()
	}
	return &ExternalDispositionService{attr: attr, dispositions: dispositions, logger: logger}
}

// ApplyDisposition применяет external disposition к raw-факту (task-3.3):
//  1. InsertDisposition (store): идемпотентность по стабильному ключу; неполное disposition
//     (нет source/actor/time/reason) — typed отказ, статус не меняется (AC-ERR-002); конфликт
//     содержимого того же ключа — typed ContentConflictError, сохранённое не заменяется (CON-010).
//  2. CAS MarkExternalWithDisposition(expected=unresolved) — только при успехе статус external;
//     audit-evidence пишется в историю переходов атомарно с CAS (task-3.1).
//  3. Disposition при факте в статусе attributed/conflict → MarkConflict (REQ-011) — несовместимое
//     позднее evidence; сохранённое не заменяется (CON-010).
//  4. Повторный external по факту, уже в external, с другим ключом → ExternalDispositionConflictError
//     (CON-010); с тем же ключом — идемпотентный ExternalReplay.
func (s *ExternalDispositionService) ApplyDisposition(ctx context.Context, accountID, brokerTradeID string, in DispositionInput) (ExternalOutcome, error) {
	if err := types.ValidateAccountID(accountID); err != nil {
		return 0, err
	}
	d := &store.RawTradeDisposition{
		AccountID:      accountID,
		BrokerTradeID:  brokerTradeID,
		DispositionKey: in.DispositionKey,
		Disposition:    store.RawDispositionExternal,
		Source:         in.Source,
		Actor:          in.Actor,
		OccurredAt:     in.OccurredAt,
		Reason:         in.Reason,
		Payload:        in.Payload,
	}
	// Обязательные поля source/actor/time/reason и непустой стабильный ключ проверяет store
	// (AC-ERR-002, phase-1 task-1.2); конфликт содержимого того же ключа — typed ContentConflictError
	// (CON-010). Оба отказа оставляют attribution_status неизменным.
	_, err := s.dispositions.InsertDisposition(ctx, accountID, d)
	if err != nil {
		s.logOutcome(zap.WarnLevel, accountID, brokerTradeID, "rejected", err)
		return 0, err
	}

	const maxAttempts = 4 // ограничение перечитывания при CAS-гонке конкурентов
	for attempt := 0; attempt < maxAttempts; attempt++ {
		fact, err := s.attr.GetRawTrade(ctx, accountID, brokerTradeID)
		if err != nil {
			return 0, err
		}
		ev := dispositionEvidence(d)
		switch fact.AttributionStatus {
		case store.RawAttributionUnresolved:
			_, merr := s.attr.MarkExternal(ctx, accountID, brokerTradeID, store.RawAttributionUnresolved, ev)
			if merr == nil {
				s.logOutcome(zap.InfoLevel, accountID, brokerTradeID, "applied", nil)
				return ExternalApplied, nil
			}
			if !rereadAfterStatusConflict(merr) {
				return 0, merr
			}
		case store.RawAttributionAttributed:
			// Несовместимое позднее evidence (disposition) → conflict до аудированного разрешения
			// (REQ-011, CON-004); robot-эффекты сохранённой attribution не откатываются (CON-003).
			_, merr := s.attr.MarkConflict(ctx, accountID, brokerTradeID, store.RawAttributionAttributed, ev)
			if merr == nil {
				s.logOutcome(zap.WarnLevel, accountID, brokerTradeID, "conflict_recorded", nil)
				return ExternalConflictRecorded, nil
			}
			if !rereadAfterStatusConflict(merr) {
				return 0, merr
			}
		case store.RawAttributionConflict:
			// Факт уже в conflict (разрешение — вне scope T-53): новое disposition дописывается в
			// audit/историю (конфликт→конфликт не блокируется), статус не меняется.
			_, merr := s.attr.MarkConflict(ctx, accountID, brokerTradeID, store.RawAttributionConflict, ev)
			if merr == nil {
				s.logOutcome(zap.WarnLevel, accountID, brokerTradeID, "conflict_recorded", nil)
				return ExternalConflictRecorded, nil
			}
			if !rereadAfterStatusConflict(merr) {
				return 0, merr
			}
		case store.RawAttributionExternal:
			existingKey, kerr := s.acceptedDispositionKey(ctx, accountID, brokerTradeID)
			if kerr != nil {
				return 0, kerr
			}
			if existingKey == in.DispositionKey {
				// Идемпотентный повтор того же решения (REQ-015/CON-010): факт уже external.
				s.logOutcome(zap.InfoLevel, accountID, brokerTradeID, "replay", nil)
				return ExternalReplay, nil
			}
			// Другой ключ поверх сохранённого решения — конфликтующее решение: НЕ заменяет
			// сохранённое, требует отдельного audit resolution (CON-010); audit-запись новой
			// попытки уже сохранена store'ом (шаг 1), статус факта не меняется.
			conflictErr := &ExternalDispositionConflictError{
				AccountID: accountID, BrokerTradeID: brokerTradeID,
				ExistingKey: existingKey, IncomingKey: in.DispositionKey,
			}
			s.logOutcome(zap.WarnLevel, accountID, brokerTradeID, "disposition_conflict", conflictErr)
			return 0, conflictErr
		}
	}
	return 0, errors.Errorf("external disposition for raw trade %s did not converge after %d attempts", brokerTradeID, maxAttempts)
}

// acceptedDispositionKey читает решение, реально выигравшее external CAS.
// Наличие audit-записи само по себе не доказывает принятие решения.
func (s *ExternalDispositionService) acceptedDispositionKey(ctx context.Context, accountID, brokerTradeID string) (string, error) {
	history, err := s.attr.trades.GetAttributionHistory(ctx, accountID, brokerTradeID)
	if err != nil {
		return "", err
	}
	for i := len(history) - 1; i >= 0; i-- {
		if history[i].ToStatus != store.RawAttributionExternal {
			continue
		}
		var evidence Evidence
		if err := json.Unmarshal(history[i].Evidence, &evidence); err != nil {
			return "", errors.Wrap(err, "parse external disposition evidence")
		}
		return evidence.DispositionKey, nil
	}
	return "", nil
}

// dispositionEvidence — evidence external-перехода для истории переходов (REQ-011): связь с
// audit-записью по стабильному ключу, actor/reason — без лишних broker payloads (CON-008).
func dispositionEvidence(d *store.RawTradeDisposition) *Evidence {
	return &Evidence{
		Source:         EvidenceSourceExternalDisposition,
		DispositionKey: d.DispositionKey,
		Actor:          d.Actor,
		Reason:         d.Reason,
	}
}

// rereadAfterStatusConflict различает CAS-проигрыш (перечитать результат победителя) от прочих ошибок.
func rereadAfterStatusConflict(err error) bool {
	var statusConflict *store.AttributionStatusConflictError
	return errors.As(err, &statusConflict)
}

// logOutcome — структурированный лог external disposition (REQ-016): correlation account/trade,
// stage="external_disposition", outcome; полный broker payload не логируется (CON-008/CON-009).
// Каждый исход попутно инкрементирует trading_raw_disposition_total{account,outcome} (task-4.1).
func (s *ExternalDispositionService) logOutcome(level zapcore.Level, accountID, tradeID, outcome string, err error) {
	if s.metrics != nil {
		s.metrics.RawDispositionOutcome(outcome)
	}
	fields := []zap.Field{
		zap.String("stage", "external_disposition"),
		zap.String("account", accountID),
		zap.String("trade_id", tradeID),
		zap.String("outcome", outcome),
	}
	if err != nil {
		fields = append(fields, zap.Error(err))
	}
	if ce := s.logger.Check(level, "external disposition outcome"); ce != nil {
		ce.Write(fields...)
	}
}
