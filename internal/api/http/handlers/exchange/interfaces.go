package exchange

import (
	"context"
	"github.com/google/uuid"
	exchangeDomain "github.com/seimongrando/zero-hash/internal/domain/exchange"
	"time"
)

//go:generate mockgen -source=interfaces.go -destination=interfaces_test.go -package=exchange

type service interface {
	Create(ctx context.Context, name string, minimumAge int, maximumTransferAmount float64) (uuid.UUID, error)
	CreateAccount(ctx context.Context, exchangeId string, userId string) (uuid.UUID, error)
	Deposit(ctx context.Context, exchangeId, accountId string, amount float64) (uuid.UUID, error)
	Withdraw(ctx context.Context, exchangeId, accountId string, amount float64) (uuid.UUID, error)
	GetTransactionSummary(ctx context.Context, startDate, endDate time.Time) ([]exchangeDomain.TransactionSummary, error)
}
