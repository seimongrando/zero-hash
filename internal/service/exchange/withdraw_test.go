package service_test

import (
	"context"
	"fmt"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	exchangeDomain "github.com/seimongrando/zero-hash/internal/domain/exchange"
	exchangeService "github.com/seimongrando/zero-hash/internal/service/exchange"
)

func Test_Service_Withdraw_Success(t *testing.T) {
	svc, mock, finish := exchangeService.CreateMocks(t)
	defer finish()

	ctx := context.Background()
	exchangeID := uuid.New()
	accountID := uuid.New()
	transactionId := uuid.New()
	amount := float64(1000)

	exchange := &exchangeDomain.Exchange{
		ID:         exchangeID,
		MinimumAge: 0,
	}

	account := &exchangeDomain.Account{
		ID:         accountID,
		ExchangeID: exchangeID,
	}

	mock.ExchangeRepository.EXPECT().
		GetByID(ctx, exchangeID.String()).
		Return(exchange, nil).Times(1)

	mock.ExchangeRepository.EXPECT().
		GetAccountByID(ctx, accountID.String()).
		Return(account, nil).Times(1)

	mock.ExchangeRepository.EXPECT().Withdraw(ctx, gomock.Any()).
		DoAndReturn(func(_ context.Context, transaction *exchangeDomain.Transaction) (uuid.UUID, error) {
			require.Equal(t, exchangeID, transaction.ExchangeID)
			require.Equal(t, accountID, transaction.AccountID)
			require.Equal(t, amount, transaction.Amount)
			return transactionId, nil
		}).Times(1)

	got, err := svc.Withdraw(ctx, exchangeID.String(), accountID.String(), amount)
	require.NoError(t, err)
	require.Equal(t, transactionId, got)
}

func Test_Service_Withdraw_InvalidExchange(t *testing.T) {
	svc, mock, finish := exchangeService.CreateMocks(t)
	defer finish()

	ctx := context.Background()
	exchangeID := uuid.New()
	accountID := uuid.New()
	amount := float64(1000)

	mock.ExchangeRepository.EXPECT().
		GetByID(ctx, exchangeID.String()).
		Return(nil, fmt.Errorf("error")).Times(1)

	got, err := svc.Withdraw(ctx, exchangeID.String(), accountID.String(), amount)
	require.Error(t, err)
	require.ErrorContains(t, err, "invalid exchange id")
	require.Equal(t, uuid.Nil, got)
}

func Test_Service_Withdraw_InvalidAccount(t *testing.T) {
	svc, mock, finish := exchangeService.CreateMocks(t)
	defer finish()

	ctx := context.Background()
	exchangeID := uuid.New()
	accountID := uuid.New()
	amount := float64(1000)

	exchange := &exchangeDomain.Exchange{
		ID:         exchangeID,
		MinimumAge: 0,
	}

	mock.ExchangeRepository.EXPECT().
		GetByID(ctx, exchangeID.String()).
		Return(exchange, nil).Times(1)

	mock.ExchangeRepository.EXPECT().
		GetAccountByID(ctx, accountID.String()).
		Return(nil, fmt.Errorf("error")).Times(1)

	got, err := svc.Withdraw(ctx, exchangeID.String(), accountID.String(), amount)
	require.Error(t, err)
	require.ErrorContains(t, err, "invalid account id")
	require.Equal(t, uuid.Nil, got)
}

func Test_Service_Withdraw_TransactionError(t *testing.T) {
	svc, mock, finish := exchangeService.CreateMocks(t)
	defer finish()

	ctx := context.Background()
	exchangeID := uuid.New()
	accountID := uuid.New()
	amount := float64(1000)

	exchange := &exchangeDomain.Exchange{
		ID:         exchangeID,
		MinimumAge: 0,
	}

	account := &exchangeDomain.Account{
		ID:         accountID,
		ExchangeID: exchangeID,
	}

	mock.ExchangeRepository.EXPECT().
		GetByID(ctx, exchangeID.String()).
		Return(exchange, nil).Times(1)

	mock.ExchangeRepository.EXPECT().
		GetAccountByID(ctx, accountID.String()).
		Return(account, nil).Times(1)

	mock.ExchangeRepository.EXPECT().
		Withdraw(ctx, gomock.Any()).
		Return(uuid.Nil, fmt.Errorf("error")).Times(1)

	got, err := svc.Withdraw(ctx, exchangeID.String(), accountID.String(), amount)
	require.Error(t, err)
	require.ErrorContains(t, err, "invalid transaction")
	require.Equal(t, uuid.Nil, got)
}
