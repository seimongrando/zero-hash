package exchange

import "github.com/google/uuid"

// TransactionSummary represents all transactions associated with an Exchange.
type TransactionSummary struct {
	ExchangeID       uuid.UUID `json:"exchange_id"`
	TotalAmount      float64   `json:"total_amount"`
	TransactionCount int64     `json:"transaction_count"`
}
