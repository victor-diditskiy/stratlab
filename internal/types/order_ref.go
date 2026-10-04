package types

import "github.com/google/uuid"

// OrderRef хранит локальную identity заявки отдельно от исходных broker O/E.
type OrderRef struct {
	AccountID  string
	IdentityID uuid.UUID
	OrderID    string
	ExecID     string
}

func NewOrderRef(accountID string, identityID uuid.UUID, orderID, execID string) (OrderRef, error) {
	ref := OrderRef{
		AccountID:  accountID,
		IdentityID: identityID,
		OrderID:    orderID,
		ExecID:     execID,
	}
	if err := ref.Validate(); err != nil {
		return OrderRef{}, err
	}
	return ref, nil
}

func (r OrderRef) Validate() error {
	if err := ValidateAccountID(r.AccountID); err != nil {
		return err
	}
	if r.IdentityID == uuid.Nil {
		return &IdentityError{Kind: ErrInvalidIdentity, Reason: "identity_id must not be empty"}
	}
	return nil
}

func (r OrderRef) HasOrderID() bool {
	return r.OrderID != ""
}

func (r OrderRef) HasExecID() bool {
	return r.ExecID != ""
}
