package exchange

import (
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Exchange represents an exchange entity with validation rules.
type Exchange struct {
	ID                    uuid.UUID `json:"id" gorm:"primaryKey;type:char(36)"`
	Name                  string    `json:"name" gorm:"size:100;uniqueIndex;not null"`
	MinimumAge            int       `json:"minimum_age" gorm:"not null"`
	MaximumTransferAmount float64   `json:"maximum_transfer_amount" gorm:"not null"`
	CreatedAt             time.Time `json:"created_at"`
}

// NewExchange creates and validates a new Exchange instance.
func NewExchange(name string, minimumAge int, maximumTransferAmount float64) (*Exchange, error) {
	exchange := &Exchange{
		ID:                    uuid.New(),
		Name:                  name,
		MinimumAge:            minimumAge,
		MaximumTransferAmount: maximumTransferAmount,
	}
	if err := exchange.Validate(); err != nil {
		return nil, err
	}
	return exchange, nil
}

// Validate checks required fields and ensures numeric constraints.
func (e *Exchange) Validate() error {
	if e.Name == "" {
		return fmt.Errorf("name is required")
	}
	if e.MinimumAge < 0 {
		return fmt.Errorf("minimum age must be >= 0")
	}
	if e.MaximumTransferAmount < 0 {
		return fmt.Errorf("maximum transfer amount must be >= 0")
	}
	return nil
}
