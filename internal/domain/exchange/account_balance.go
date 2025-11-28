package exchange

import "github.com/google/uuid"

// AccountBalance represents a user account balance associated with an Exchange.
type AccountBalance struct {
	ExchangeID   uuid.UUID `json:"exchange_id"`
	AccountID    uuid.UUID `gorm:"account_id"`
	Balance      float64   `json:"balance"`
	TotalBalance float64   `json:"total_balance"`
}
