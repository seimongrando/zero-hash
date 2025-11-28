package service

import (
	"context"
	"github.com/google/uuid"
	exchangeDomain "github.com/seimongrando/zero-hash/internal/domain/exchange"
	userDomain "github.com/seimongrando/zero-hash/internal/domain/user"
	"time"
)

//go:generate mockgen -source=interfaces.go -destination=interfaces_test.go -package=service

type exchangeRepository interface {
	Create(ctx context.Context, e *exchangeDomain.Exchange) (uuid.UUID, error)
	GetByID(ctx context.Context, id string) (*exchangeDomain.Exchange, error)
	CreateAccount(ctx context.Context, a *exchangeDomain.Account) (uuid.UUID, error)
	GetAccountByID(ctx context.Context, id string) (*exchangeDomain.Account, error)
	Deposit(ctx context.Context, t *exchangeDomain.Transaction) (uuid.UUID, error)
	Withdraw(ctx context.Context, t *exchangeDomain.Transaction) (uuid.UUID, error)
	GetBalances(ctx context.Context, userID uuid.UUID) ([]exchangeDomain.AccountBalance, error)
	GetTransactionSummary(ctx context.Context, startDate, endDate time.Time) ([]exchangeDomain.TransactionSummary, error)
}

type userRepository interface {
	GetByID(ctx context.Context, id string) (*userDomain.User, error)
}
