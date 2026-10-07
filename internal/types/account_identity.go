package types

import (
	"fmt"
	"unicode"
	"unicode/utf8"

	"github.com/pkg/errors"
)

const MaxNameLength = 255

var (
	ErrInvalidScope             = errors.New("invalid scope")
	ErrOwnerMismatch            = errors.New("owner mismatch")
	ErrInvalidIdentity          = errors.New("invalid identity")
	ErrIdentityAmbiguous        = errors.New("identity ambiguous")
	ErrIdentityConflict         = errors.New("identity conflict")
	ErrContentConflict          = errors.New("content conflict")
	ErrNotFound                 = errors.New("not found")
	ErrCompatibleReplay         = errors.New("compatible replay")
	ErrLegacyReplay             = errors.New("legacy replay")
	ErrInfrastructure           = errors.New("infrastructure failure")
	ErrLegacyIdentityUnresolved = errors.Wrap(ErrIdentityAmbiguous, "legacy identity unresolved")
)

// ScopeError сообщает, какое значение нарушило контракт scope.
type ScopeError struct {
	Field  string
	Reason string
}

func (e *ScopeError) Error() string {
	return fmt.Sprintf("invalid scope %s: %s", e.Field, e.Reason)
}

func (e *ScopeError) Unwrap() error {
	return ErrInvalidScope
}

// OwnerMismatchError отделяет нарушение владельца от отсутствующей записи.
type OwnerMismatchError struct {
	Entity string
}

func (e *OwnerMismatchError) Error() string {
	return fmt.Sprintf("owner mismatch for %s", e.Entity)
}

func (e *OwnerMismatchError) Unwrap() error {
	return ErrOwnerMismatch
}

// IdentityError сохраняет различимый класс ошибки identity после wrapping.
type IdentityError struct {
	Kind        error
	Reason      string
	Diagnostics *IdentityConflictDiagnostics
}

// IdentityConflictDiagnostics содержит безопасные для логирования данные о конфликте aliases.
type IdentityConflictDiagnostics struct {
	AccountID        string
	PositionID       string
	RobotID          string
	RunID            string
	Symbol           string
	Side             string
	IdentityID       string
	IncomingOrderID  string
	IncomingExecID   string
	CanonicalOrderID string
	CanonicalExecID  string
	MismatchField    string
	ExpectedValue    string
	ActualValue      string
}

func (e *IdentityError) Error() string {
	return fmt.Sprintf("identity error: %s", e.Reason)
}

func (e *IdentityError) Unwrap() error {
	if e.Kind == nil {
		return ErrInvalidIdentity
	}
	return e.Kind
}

// ContentConflictError отделяет несовместимое содержимое от identity conflict.
type ContentConflictError struct {
	Entity     string
	Mismatches []ContentConflictDetail
}

// ContentConflictDetail описывает одно несовпадение сохранённого и повторно полученного факта.
type ContentConflictDetail struct {
	Field         string `json:"field"`
	StoredValue   string `json:"stored_value"`
	IncomingValue string `json:"incoming_value"`
}

func (e *ContentConflictError) Error() string {
	return fmt.Sprintf("content conflict for %s", e.Entity)
}

func (e *ContentConflictError) Unwrap() error {
	return ErrContentConflict
}

// LegacyIdentityError обозначает недоказанную типизацию legacy broker ID.
type LegacyIdentityError struct {
	Reason string
}

func (e *LegacyIdentityError) Error() string {
	return fmt.Sprintf("legacy identity unresolved: %s", e.Reason)
}

func (e *LegacyIdentityError) Unwrap() error {
	return ErrLegacyIdentityUnresolved
}

// ValidateAccountID проверяет account как непрозрачную строку без нормализации.
func ValidateAccountID(accountID string) error {
	if accountID == "" {
		return &ScopeError{Field: "account_id", Reason: "must not be empty"}
	}
	for _, r := range accountID {
		if unicode.IsSpace(r) {
			return &ScopeError{Field: "account_id", Reason: "must not contain whitespace"}
		}
	}
	return nil
}

// ValidateName проверяет локальное имя в Unicode-символах, не меняя строку.
func ValidateName(name string) error {
	if name == "" {
		return &ScopeError{Field: "name", Reason: "must not be empty"}
	}

	first, _ := utf8.DecodeRuneInString(name)
	last, _ := utf8.DecodeLastRuneInString(name)
	if unicode.IsSpace(first) || unicode.IsSpace(last) {
		return &ScopeError{Field: "name", Reason: "must not have surrounding whitespace"}
	}
	if utf8.RuneCountInString(name) > MaxNameLength {
		return &ScopeError{Field: "name", Reason: "must not exceed 255 characters"}
	}
	return nil
}
