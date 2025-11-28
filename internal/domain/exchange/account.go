package exchange

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Account represents a user account associated with an Exchange.
type Account struct {
	ID         uuid.UUID `json:"id" gorm:"primaryKey;type:char(36)"`
	ExchangeID uuid.UUID `json:"exchange_id" gorm:"not null;type:char(36);index"`
	UserID     uuid.UUID `json:"user_id" gorm:"not null;type:char(36);index"`

	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// NewAccount creates and validates a new Account instance.
func NewAccount(exchangeID, userID uuid.UUID, minimumAge int, dateOfBirth time.Time) (*Account, error) {
	a := &Account{
		ID:         uuid.New(),
		ExchangeID: exchangeID,
		UserID:     userID,
	}
	if err := a.Validate(minimumAge, dateOfBirth); err != nil {
		return nil, err
	}
	return a, nil
}

// Validate checks required fields.
func (a *Account) Validate(minimumAge int, dateOfBirth time.Time) error {
	if a.ExchangeID == uuid.Nil {
		return fmt.Errorf("exchange id is required")
	}
	if err := a.checkMinimumAge(minimumAge, dateOfBirth); err != nil {
		return err
	}
	return nil
}

// checkMinimumAge ensures the user meets the Exchange's minimum age requirement.
func (a *Account) checkMinimumAge(minimumAge int, dateOfBirth time.Time) error {
	if minimumAge <= 0 {
		return nil // no age restriction
	}

	// calculate current age
	now := time.Now()
	age := now.Year() - dateOfBirth.Year()
	if now.YearDay() < dateOfBirth.YearDay() {
		age-- // birthday not completed
	}

	if age < minimumAge {
		return fmt.Errorf("user must be at least %d years old", minimumAge)
	}
	return nil
}
