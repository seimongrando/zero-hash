package service_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	exchangeDomain "github.com/seimongrando/zero-hash/internal/domain/exchange"
	userDomain "github.com/seimongrando/zero-hash/internal/domain/user"
	exchangeService "github.com/seimongrando/zero-hash/internal/service/exchange"
)

func Test_Service_CreateAccount_Success(t *testing.T) {
	svc, mock, finish := exchangeService.CreateMocks(t)
	defer finish()

	ctx := context.Background()
	exchangeID := uuid.New()
	userID := uuid.New()
	userAccountID := uuid.New()

	exchange := &exchangeDomain.Exchange{
		ID:         exchangeID,
		MinimumAge: 0,
	}

	user := &userDomain.User{
		ID:          userID,
		DateOfBirth: time.Date(2000, time.March, 15, 0, 0, 0, 0, time.UTC),
	}

	mock.ExchangeRepository.EXPECT().
		GetByID(ctx, exchangeID.String()).
		Return(exchange, nil).Times(1)

	mock.ExchangeRepository.EXPECT().CreateAccount(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, a *exchangeDomain.Account) (uuid.UUID, error) {
			require.Equal(t, exchangeID, a.ExchangeID)
			require.Equal(t, userID, a.UserID)
			return userAccountID, nil
		}).Times(1)

	mock.UserRepository.EXPECT().GetByID(ctx, userID.String()).Return(user, nil).Times(1)

	got, err := svc.CreateAccount(ctx, exchangeID.String(), userID.String())
	require.NoError(t, err)
	require.Equal(t, userAccountID, got)
}

func Test_Service_CreateAccount_InvalidExchange(t *testing.T) {
	svc, mock, finish := exchangeService.CreateMocks(t)
	defer finish()

	ctx := context.Background()
	exchangeID := uuid.New()
	userID := uuid.New()

	mock.ExchangeRepository.EXPECT().
		GetByID(ctx, exchangeID.String()).
		Return(nil, fmt.Errorf("error")).Times(1)

	got, err := svc.CreateAccount(ctx, exchangeID.String(), userID.String())
	require.Error(t, err)
	require.ErrorContains(t, err, "invalid exchange id")
	require.Equal(t, uuid.Nil, got)
}

func Test_Service_CreateAccount_InvalidUser(t *testing.T) {
	svc, mock, finish := exchangeService.CreateMocks(t)
	defer finish()

	ctx := context.Background()
	exchangeID := uuid.New()
	userID := uuid.New()

	exchange := &exchangeDomain.Exchange{
		ID:         exchangeID,
		MinimumAge: 0,
	}

	mock.ExchangeRepository.EXPECT().
		GetByID(ctx, exchangeID.String()).
		Return(exchange, nil).Times(1)

	mock.UserRepository.EXPECT().GetByID(ctx, userID.String()).Return(nil, fmt.Errorf("error")).Times(1)

	got, err := svc.CreateAccount(ctx, exchangeID.String(), userID.String())
	require.Error(t, err)
	require.ErrorContains(t, err, "invalid user id")
	require.Equal(t, uuid.Nil, got)
}

func Test_Service_CreateAccount_InvalidAccountData(t *testing.T) {
	svc, mock, finish := exchangeService.CreateMocks(t)
	defer finish()

	ctx := context.Background()
	exchangeID := uuid.New()
	userID := uuid.New()

	exchange := &exchangeDomain.Exchange{
		ID:         exchangeID,
		MinimumAge: 100, // what?
	}

	user := &userDomain.User{
		ID:          userID,
		DateOfBirth: time.Date(2000, time.March, 15, 0, 0, 0, 0, time.UTC),
	}

	mock.ExchangeRepository.EXPECT().
		GetByID(ctx, exchangeID.String()).
		Return(exchange, nil).Times(1)

	mock.UserRepository.EXPECT().GetByID(ctx, userID.String()).Return(user, nil).Times(1)

	got, err := svc.CreateAccount(ctx, exchangeID.String(), userID.String())
	require.Error(t, err)
	require.ErrorContains(t, err, "error creating new account: user must be at least 100 years old")
	require.Equal(t, uuid.Nil, got)
}

func Test_Service_CreateAccount_ErrorCreatingAccount(t *testing.T) {
	svc, mock, finish := exchangeService.CreateMocks(t)
	defer finish()

	ctx := context.Background()
	exchangeID := uuid.New()
	userID := uuid.New()

	exchange := &exchangeDomain.Exchange{
		ID:         exchangeID,
		MinimumAge: 0,
	}

	user := &userDomain.User{
		ID:          userID,
		DateOfBirth: time.Date(2000, time.March, 15, 0, 0, 0, 0, time.UTC),
	}

	mock.ExchangeRepository.EXPECT().
		GetByID(ctx, exchangeID.String()).
		Return(exchange, nil).Times(1)

	mock.ExchangeRepository.EXPECT().CreateAccount(ctx, gomock.Any()).
		Return(uuid.Nil, fmt.Errorf("error")).Times(1)

	mock.UserRepository.EXPECT().GetByID(ctx, userID.String()).Return(user, nil).Times(1)

	got, err := svc.CreateAccount(ctx, exchangeID.String(), userID.String())
	require.Error(t, err)
	require.ErrorContains(t, err, "error saving new account")
	require.Equal(t, uuid.Nil, got)
}
