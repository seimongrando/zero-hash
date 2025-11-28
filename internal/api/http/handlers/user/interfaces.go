package user

import (
	"context"
	"time"

	"github.com/google/uuid"

	exchangeDomain "github.com/seimongrando/zero-hash/internal/domain/exchange"
)

//go:generate mockgen -source=interfaces.go -destination=interfaces_test.go -package=user

type userService interface {
	Create(ctx context.Context, username string, dataOfBirth time.Time, documentNumber string) (uuid.UUID, error)
}

type exchangeService interface {
	GetBalances(ctx context.Context, userID string) ([]exchangeDomain.AccountBalance, error)
}
