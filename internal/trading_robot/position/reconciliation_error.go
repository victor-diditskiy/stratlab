package position

import (
	"errors"
	"fmt"
)

var ErrUnattributedFact = errors.New("reconciliation fact has no local attribution")

// ReconciliationStage различает отказ чтения источника и отказ его применения.
type ReconciliationStage string

const (
	ReconciliationRead  ReconciliationStage = "read"
	ReconciliationApply ReconciliationStage = "apply"
)

// ReconciliationError сохраняет границу сбоя для coordinator и диагностики.
type ReconciliationError struct {
	Stage ReconciliationStage
	Err   error
}

func (e *ReconciliationError) Error() string {
	return fmt.Sprintf("reconciliation %s: %v", e.Stage, e.Err)
}
func (e *ReconciliationError) Unwrap() error { return e.Err }
