package exchange

import (
	"fmt"
	"github.com/google/uuid"
	"time"
)

type TransactionType string

const (
	Deposit  TransactionType = "DEPOSIT"
	Withdraw TransactionType = "WITHDRAW"
)

// Transaction represents a user account transaction associated with an Exchange.
type Transaction struct {
	ID         uuid.UUID       `gorm:"primaryKey;type:char(36)"`
	ExchangeID uuid.UUID       `json:"exchange_id" gorm:"not null;type:char(36);index"`
	AccountID  uuid.UUID       `gorm:"not null;type:char(36);index"`
	Type       TransactionType `gorm:"type:varchar(10);not null;index"`
	Amount     float64         `gorm:"not null;check:amount>0"`
	CreatedAt  time.Time
}

// NewTransaction creates and validates a new Transaction instance.
func NewTransaction(exchangeID, accountID uuid.UUID, amount, maximumTransferAmount float64) (*Transaction, error) {
	d := &Transaction{
		ID:         uuid.New(),
		ExchangeID: exchangeID,
		AccountID:  accountID,
		Amount:     amount,
	}
	if err := d.Validate(maximumTransferAmount); err != nil {
		return nil, err
	}
	return d, nil
}

// Validate checks required fields.
func (t *Transaction) Validate(maximumTransferAmount float64) error {
	if t.ExchangeID == uuid.Nil {
		return fmt.Errorf("exchange id is required")
	}
	if t.AccountID == uuid.Nil {
		return fmt.Errorf("account id is required")
	}
	if t.Amount <= 0 {
		return fmt.Errorf("amount must be greater than zero")
	}
	if err := t.checkMaximumTransferAmount(maximumTransferAmount); err != nil {
		return err
	}
	return nil
}

// checkMaximumTransferAmount ensures the user meets the Exchange's maximum transfer amount requirement.
func (t *Transaction) checkMaximumTransferAmount(maximumTransferAmount float64) error {
	if maximumTransferAmount <= 0 {
		return nil // no transfer amount restriction
	}

	if t.Amount > maximumTransferAmount {
		return fmt.Errorf("deposit amount must not exceed the exchange’s maximum transfer amount limit")
	}

	return nil
}
