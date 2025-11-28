package exchange

import "github.com/google/uuid"

// Exchange data info
// @Description Used to create exchanges in the system.
// @Description Name: The name of the Exchange.
// @Description Minimum age: The minimum age required for users to sign up in the Exchange (eg. 18).
// @Description Maximum transfer amount: The maximum transfer amount allowed per transaction (eg.
// 1000).
type Exchange struct {
	Name                  string  `json:"name"`
	MinimumAge            int     `json:"minimum_age"`
	MaximumTransferAmount float64 `json:"maximum_transfer_amount"`
}

// Transactions data info
// @Description Used to report transaction volumes per Exchange for each
// day within a date range.
type Transactions struct {
	ExchangeID       uuid.UUID `json:"exchange_id"`
	TotalAmount      float64   `json:"total_amount"`
	TransactionCount int64     `json:"transaction_count"`
}

// Account data info
// @Description Used to create Account in the system.
// @Description Each Account represents a single user's Account in a specific exchange.
// 1000).
type Account struct {
	UserID string `json:"user_id"`
}

// Deposit data info
// @Description Used to add funds to a user’s Account.
// @Description The deposit amount must be greater than 0.
// @Description The deposit amount must not exceed the exchange’s maximum transfer amount limit.
type Deposit struct {
	Amount float64 `json:"amount"`
}

// Withdraw data info
// @Description Used to withdraw a specific amount from the users’ balance.
// @Description The withdrawal amount must be greater than 0.
// @Description The withdrawal amount must not exceed the exchange’s maximum transfer amount limit.
// @Description The withdrawal amount must not exceed the Account’s current balance.
type Withdraw struct {
	Amount float64 `json:"amount"`
}
