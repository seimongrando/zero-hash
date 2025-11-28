package user

import (
	"github.com/google/uuid"
	"time"
)

// User data info
// @Description Used to create User in the system.
// @Description Username: The User's login (unique).
// @Description Date of birth: The User’s date of birth.
// @Description Document number: An unique document number.
type User struct {
	Username       string    `json:"username"`
	DateOfBirth    time.Time `json:"date_of_birth"`
	DocumentNumber string    `json:"document_number"`
}

// Balance data info
// @Description Used to retrieve the balances an individual User holds across all
// exchange accounts.
type Balance struct {
	Summary      []BalanceSummary `json:"summary"`
	TotalBalance float64          `json:"total_balance"`
}

// BalanceSummary data info
// @Description Used to describe individual details
type BalanceSummary struct {
	ExchangeID uuid.UUID `json:"exchange_id"`
	AccountID  uuid.UUID `gorm:"account_id"`
	Balance    float64   `json:"balance"`
}
