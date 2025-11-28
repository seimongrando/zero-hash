package user

import (
	"fmt"
	"github.com/google/uuid"
	"time"
)

// User represents an user entity with validation rules.
type User struct {
	ID             uuid.UUID `json:"id" gorm:"primaryKey;type:char(36)"`
	Username       string    `json:"name" gorm:"size:100;uniqueIndex;not null"`
	DateOfBirth    time.Time `json:"date_of_birth" gorm:"not null"`
	DocumentNumber string    `json:"document_number" gorm:"size:100;uniqueIndex;not null"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

// NewUser creates and validates a new User instance.
func NewUser(username string, dataOfBirth time.Time, documentNumber string) (*User, error) {
	user := &User{
		ID:             uuid.New(),
		Username:       username,
		DateOfBirth:    dataOfBirth,
		DocumentNumber: documentNumber,
	}
	if err := user.Validate(); err != nil {
		return nil, err
	}
	return user, nil
}

// Validate checks required fields.
func (u *User) Validate() error {
	if u.Username == "" {
		return fmt.Errorf("username is required")
	}
	if u.DateOfBirth.IsZero() {
		return fmt.Errorf("data of birth is required")
	}
	if u.DocumentNumber == "" {
		return fmt.Errorf("document number is required")
	}
	return nil
}
