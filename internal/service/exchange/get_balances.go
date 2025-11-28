package service

import (
	"context"
	"fmt"
	exchangeDomain "github.com/seimongrando/zero-hash/internal/domain/exchange"
)

func (s *service) GetBalances(ctx context.Context, userID string) ([]exchangeDomain.AccountBalance, error) {
	user, err := s.userRepository.GetByID(ctx, userID)
	if err != nil {
		return nil, fmt.Errorf("invalid user id")
	}

	balances, err := s.exchangeRepository.GetBalances(ctx, user.ID)
	if err != nil {
		return nil, fmt.Errorf("failed to get balances: %w", err)
	}

	return balances, nil
}
