package service

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"time"

	domain "github.com/seimongrando/zero-hash/internal/domain/user"
)

// Create creates and persists a new User entity.
func (s *service) Create(ctx context.Context, username string, dataOfBirth time.Time, documentNumber string) (uuid.UUID, error) {
	e, err := domain.NewUser(username, dataOfBirth, documentNumber)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create user: %w", err)
	}
	return s.repository.Create(ctx, e)
}
