package service

import (
	"context"
	"errors"
	"fmt"
	"time"

	exchangeDomain "github.com/seimongrando/zero-hash/internal/domain/exchange"
)

func (s *service) GetTransactionSummary(ctx context.Context, startDate, endDate time.Time) ([]exchangeDomain.TransactionSummary, error) {
	if startDate.IsZero() {
		return nil, errors.New("start date is required")
	}
	if endDate.IsZero() {
		return nil, errors.New("end date is required")
	}

	if startDate.After(endDate) {
		return nil, errors.New("start date must be before end date")
	}

	transactionSummary, err := s.exchangeRepository.GetTransactionSummary(ctx, startDate, endDate)
	if err != nil {
		return nil, fmt.Errorf("failed getting transaction summary: %w", err)
	}

	return transactionSummary, nil

}
