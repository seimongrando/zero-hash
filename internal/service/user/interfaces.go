package service

import (
	"context"
	"github.com/google/uuid"
	domain "github.com/seimongrando/zero-hash/internal/domain/user"
)

//go:generate mockgen -source=interfaces.go -destination=interfaces_test.go -package=service

type repository interface {
	Create(ctx context.Context, e *domain.User) (uuid.UUID, error)
}
