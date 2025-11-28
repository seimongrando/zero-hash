package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	domain "github.com/seimongrando/zero-hash/internal/domain/exchange"
)

// CreateAccount creates and persists a new User account for the exchange.
func (s *service) CreateAccount(ctx context.Context, exchangeId string, userId string) (uuid.UUID, error) {
	exchange, err := s.exchangeRepository.GetByID(ctx, exchangeId)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid exchange id")
	}

	user, err := s.userRepository.GetByID(ctx, userId)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid user id")
	}

	userAccount, err := domain.NewAccount(exchange.ID, user.ID, exchange.MinimumAge, user.DateOfBirth)
	if err != nil {
		return uuid.Nil, fmt.Errorf("error creating new account: %w", err)
	}

	userAccountId, err := s.exchangeRepository.CreateAccount(ctx, userAccount)
	if err != nil {
		return uuid.Nil, fmt.Errorf("error saving new account: %w", err)
	}

	return userAccountId, nil
}
