package service_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	domain "github.com/seimongrando/zero-hash/internal/domain/exchange"
	service "github.com/seimongrando/zero-hash/internal/service/exchange"
)

func TestService_Create_Success(t *testing.T) {
	svc, mock, finish := service.CreateMocks(t)
	defer finish()

	ctx := context.Background()
	expectedID := uuid.New()

	mock.ExchangeRepository.EXPECT().
		Create(ctx, gomock.AssignableToTypeOf(&domain.Exchange{})).
		Return(expectedID, nil).
		Times(1)

	id, err := svc.Create(ctx, "Test Exchange", 18, 1000)
	require.NoError(t, err)
	require.Equal(t, expectedID, id)
}

func TestService_Create_ValidationError(t *testing.T) {
	svc, _, finish := service.CreateMocks(t)
	defer finish()

	ctx := context.Background()

	id, err := svc.Create(ctx, "", -1, -100)
	require.Error(t, err)
	require.Equal(t, uuid.Nil, id)
}

func TestService_Create_RepositoryError(t *testing.T) {
	svc, mock, finish := service.CreateMocks(t)
	defer finish()

	ctx := context.Background()
	expectedErr := fmt.Errorf("db error")

	mock.ExchangeRepository.EXPECT().
		Create(ctx, gomock.Any()).
		Return(uuid.Nil, expectedErr).
		Times(1)

	id, err := svc.Create(ctx, "Valid Name", 21, 500)
	require.Error(t, err)
	require.Contains(t, err.Error(), "db error")
	require.Equal(t, uuid.Nil, id)
}
