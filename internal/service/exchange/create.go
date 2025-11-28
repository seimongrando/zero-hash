package service

import (
	"context"
	"fmt"
	"github.com/google/uuid"

	domain "github.com/seimongrando/zero-hash/internal/domain/exchange"
)

// Create creates and persists a new Exchange entity.
func (s *service) Create(ctx context.Context, name string, minimumAge int, maximumTransferAmount float64) (uuid.UUID, error) {
	e, err := domain.NewExchange(name, minimumAge, maximumTransferAmount)
	if err != nil {
		return uuid.Nil, fmt.Errorf("failed to create exchange: %w", err)
	}
	return s.exchangeRepository.Create(ctx, e)
}
