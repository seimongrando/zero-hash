package service

import (
	"context"
	"fmt"

	"github.com/google/uuid"

	domainExchange "github.com/seimongrando/zero-hash/internal/domain/exchange"
)

func (s *service) Withdraw(ctx context.Context, exchangeId, accountId string, amount float64) (uuid.UUID, error) {
	exchange, err := s.exchangeRepository.GetByID(ctx, exchangeId)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid exchange id")
	}

	account, err := s.exchangeRepository.GetAccountByID(ctx, accountId)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid account id")
	}

	transaction, err := domainExchange.NewTransaction(exchange.ID, account.ID, amount, exchange.MaximumTransferAmount)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid transaction")
	}

	transactionId, err := s.exchangeRepository.Withdraw(ctx, transaction)
	if err != nil {
		return uuid.Nil, fmt.Errorf("invalid transaction: %w", err)
	}

	return transactionId, nil
}
