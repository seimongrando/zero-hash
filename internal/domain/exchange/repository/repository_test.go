package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	domain "github.com/seimongrando/zero-hash/internal/domain/exchange"
	"github.com/seimongrando/zero-hash/internal/domain/exchange/repository"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	err = db.AutoMigrate(&domain.Exchange{}, &domain.Account{})
	require.NoError(t, err)

	return db
}

func Test_Repository_CreateAndGetByID(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)

	repo, err := repository.New(db)
	require.NoError(t, err)

	// Create entity
	expectedID := uuid.New()
	exchange := &domain.Exchange{
		ID:                    expectedID,
		Name:                  "TestExchange",
		MinimumAge:            18,
		MaximumTransferAmount: 1000,
	}

	got, err := repo.Create(ctx, exchange)
	require.NoError(t, err)
	require.Equal(t, expectedID, got)

	// Fetch entity
	found, err := repo.GetByID(ctx, exchange.ID.String())
	require.NoError(t, err)
	require.NotNil(t, found)
	require.Equal(t, exchange.ID, found.ID)
	require.Equal(t, exchange.Name, found.Name)
	require.Equal(t, exchange.MinimumAge, found.MinimumAge)
	require.Equal(t, exchange.MaximumTransferAmount, found.MaximumTransferAmount)
}

func Test_Repository_Create_DuplicatedExchange(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)

	repo, err := repository.New(db)
	require.NoError(t, err)

	// Create entity
	expectedID := uuid.New()
	exchange := &domain.Exchange{
		ID:                    expectedID,
		Name:                  "TestExchange",
		MinimumAge:            18,
		MaximumTransferAmount: 1000,
	}

	got, err := repo.Create(ctx, exchange)
	require.NoError(t, err)
	require.Equal(t, expectedID, got)

	// Trying again with the same name | should fail
	expectedID = uuid.New()
	exchange = &domain.Exchange{
		ID:                    expectedID,
		Name:                  "TestExchange",
		MinimumAge:            18,
		MaximumTransferAmount: 1000,
	}
	got, err = repo.Create(ctx, exchange)
	require.Error(t, err)

}

func Test_Repository_GetByID_NotFound(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)

	repo, err := repository.New(db)
	require.NoError(t, err)

	id := uuid.New().String()
	found, err := repo.GetByID(ctx, id)
	require.Error(t, err)
	require.Nil(t, found)
}

func Test_Repository_CreateAccountAndGetByID(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)

	repo, err := repository.New(db)
	require.NoError(t, err)

	// Create a new exchange
	expectedID := uuid.New()
	exchange := &domain.Exchange{
		ID:                    expectedID,
		Name:                  "TestExchange",
		MinimumAge:            18,
		MaximumTransferAmount: 1000,
	}

	got, err := repo.Create(ctx, exchange)
	require.NoError(t, err)
	require.Equal(t, expectedID, got)

	// Create a new account
	expectedAccountID := uuid.New()
	account := &domain.Account{
		ID:         expectedAccountID,
		ExchangeID: exchange.ID,
	}

	got, err = repo.CreateAccount(ctx, account)
	require.NoError(t, err)
	require.Equal(t, expectedAccountID, got)

	gotAccount, err := repo.GetAccountByID(ctx, expectedAccountID.String())
	require.NoError(t, err)
	require.Equal(t, expectedAccountID, gotAccount.ID)
}

func Test_Repository_GetAccountByID_NotFound(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)

	repo, err := repository.New(db)
	require.NoError(t, err)

	id := uuid.New().String()
	found, err := repo.GetAccountByID(ctx, id)
	require.Error(t, err)
	require.Nil(t, found)
}

func Test_Repository_Deposit(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)

	repo, err := repository.New(db)
	require.NoError(t, err)

	// Create a new exchange
	expectedID := uuid.New()
	exchange := &domain.Exchange{
		ID:                    expectedID,
		Name:                  "TestExchange",
		MinimumAge:            18,
		MaximumTransferAmount: 1000,
	}

	got, err := repo.Create(ctx, exchange)
	require.NoError(t, err)
	require.Equal(t, expectedID, got)

	// Create a new account
	expectedAccountID := uuid.New()
	account := &domain.Account{
		ID:         expectedAccountID,
		ExchangeID: exchange.ID,
	}

	got, err = repo.CreateAccount(ctx, account)
	require.NoError(t, err)
	require.Equal(t, expectedAccountID, got)

	// Create a new deposit
	expectedDepositID := uuid.New()
	deposit := &domain.Transaction{
		ID:         expectedDepositID,
		ExchangeID: exchange.ID,
		AccountID:  account.ID,
		Amount:     1000,
	}

	got, err = repo.Deposit(ctx, deposit)
	require.NoError(t, err)
	require.Equal(t, expectedDepositID, got)
}

func Test_Repository_Withdraw(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)

	repo, err := repository.New(db)
	require.NoError(t, err)

	// Create a new exchange
	expectedID := uuid.New()
	exchange := &domain.Exchange{
		ID:                    expectedID,
		Name:                  "TestExchange",
		MinimumAge:            18,
		MaximumTransferAmount: 1000,
	}

	got, err := repo.Create(ctx, exchange)
	require.NoError(t, err)
	require.Equal(t, expectedID, got)

	// Create a new account
	expectedAccountID := uuid.New()
	account := &domain.Account{
		ID:         expectedAccountID,
		ExchangeID: exchange.ID,
	}

	got, err = repo.CreateAccount(ctx, account)
	require.NoError(t, err)
	require.Equal(t, expectedAccountID, got)

	// Create a new deposit
	expectedDepositID := uuid.New()
	deposit := &domain.Transaction{
		ID:         expectedDepositID,
		ExchangeID: exchange.ID,
		AccountID:  account.ID,
		Amount:     1000,
	}

	got, err = repo.Deposit(ctx, deposit)
	require.NoError(t, err)
	require.Equal(t, expectedDepositID, got)

	// Create a new withdraw
	expectedWithdrawID := uuid.New()
	withdraw := &domain.Transaction{
		ID:         expectedWithdrawID,
		ExchangeID: exchange.ID,
		AccountID:  account.ID,
		Amount:     1000,
	}

	got, err = repo.Withdraw(ctx, withdraw)
	require.NoError(t, err)
	require.Equal(t, expectedWithdrawID, got)
}

func Test_Repository_Withdraw_InsufficientFunds(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)

	repo, err := repository.New(db)
	require.NoError(t, err)

	// Create a new exchange
	expectedID := uuid.New()
	exchange := &domain.Exchange{
		ID:                    expectedID,
		Name:                  "TestExchange",
		MinimumAge:            18,
		MaximumTransferAmount: 1000,
	}

	got, err := repo.Create(ctx, exchange)
	require.NoError(t, err)
	require.Equal(t, expectedID, got)

	// Create a new account
	expectedAccountID := uuid.New()
	account := &domain.Account{
		ID:         expectedAccountID,
		ExchangeID: exchange.ID,
	}

	got, err = repo.CreateAccount(ctx, account)
	require.NoError(t, err)
	require.Equal(t, expectedAccountID, got)

	// Create a new deposit
	expectedDepositID := uuid.New()
	deposit := &domain.Transaction{
		ID:         expectedDepositID,
		ExchangeID: exchange.ID,
		AccountID:  account.ID,
		Amount:     1000,
	}

	got, err = repo.Deposit(ctx, deposit)
	require.NoError(t, err)
	require.Equal(t, expectedDepositID, got)

	// Create a new withdraw
	expectedWithdrawID := uuid.New()
	withdraw := &domain.Transaction{
		ID:         expectedWithdrawID,
		ExchangeID: exchange.ID,
		AccountID:  account.ID,
		Amount:     10000, // account has only 1000 and is trying to withdraw 10000
	}

	got, err = repo.Withdraw(ctx, withdraw)
	require.Error(t, err)
}

func Test_Repository_GetBalances(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)

	repo, err := repository.New(db)
	require.NoError(t, err)

	// Create a new exchange
	expectedID := uuid.New()
	exchange := &domain.Exchange{
		ID:                    expectedID,
		Name:                  "TestExchange",
		MinimumAge:            18,
		MaximumTransferAmount: 1000,
	}

	got, err := repo.Create(ctx, exchange)
	require.NoError(t, err)
	require.Equal(t, expectedID, got)

	// Create a new account
	expectedAccountID := uuid.New()
	userID := uuid.New()
	account := &domain.Account{
		ID:         expectedAccountID,
		ExchangeID: exchange.ID,
		UserID:     userID,
	}

	got, err = repo.CreateAccount(ctx, account)
	require.NoError(t, err)
	require.Equal(t, expectedAccountID, got)

	// Create a new deposit
	expectedDepositID := uuid.New()
	deposit := &domain.Transaction{
		ID:         expectedDepositID,
		ExchangeID: exchange.ID,
		AccountID:  account.ID,
		Amount:     1000,
	}

	got, err = repo.Deposit(ctx, deposit)
	require.NoError(t, err)
	require.Equal(t, expectedDepositID, got)

	// Create a new withdraw
	expectedWithdrawID := uuid.New()
	withdraw := &domain.Transaction{
		ID:         expectedWithdrawID,
		ExchangeID: exchange.ID,
		AccountID:  account.ID,
		Amount:     100,
	}

	got, err = repo.Withdraw(ctx, withdraw)
	require.NoError(t, err)
	require.Equal(t, expectedWithdrawID, got)

	gotBalances, err := repo.GetBalances(ctx, userID)
	require.NoError(t, err)
	require.Len(t, gotBalances, 1)
	require.Equal(t, account.ExchangeID, gotBalances[0].ExchangeID)
	require.Equal(t, account.ID, gotBalances[0].AccountID)
	require.Equal(t, float64(900), gotBalances[0].Balance)
	require.Equal(t, float64(900), gotBalances[0].TotalBalance)
}

func Test_Repository_GetTransactionSummary(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)

	repo, err := repository.New(db)
	require.NoError(t, err)

	// Create a new exchange
	expectedID := uuid.New()
	exchange := &domain.Exchange{
		ID:                    expectedID,
		Name:                  "TestExchange",
		MinimumAge:            18,
		MaximumTransferAmount: 1000,
	}

	got, err := repo.Create(ctx, exchange)
	require.NoError(t, err)
	require.Equal(t, expectedID, got)

	// Create a new account
	expectedAccountID := uuid.New()
	account := &domain.Account{
		ID:         expectedAccountID,
		ExchangeID: exchange.ID,
	}

	got, err = repo.CreateAccount(ctx, account)
	require.NoError(t, err)
	require.Equal(t, expectedAccountID, got)

	// Create a new deposit
	expectedDepositID := uuid.New()
	deposit := &domain.Transaction{
		ID:         expectedDepositID,
		ExchangeID: exchange.ID,
		AccountID:  account.ID,
		Amount:     1000,
	}

	got, err = repo.Deposit(ctx, deposit)
	require.NoError(t, err)
	require.Equal(t, expectedDepositID, got)

	// Create a new withdraw
	expectedWithdrawID := uuid.New()
	withdraw := &domain.Transaction{
		ID:         expectedWithdrawID,
		ExchangeID: exchange.ID,
		AccountID:  account.ID,
		Amount:     100,
	}

	got, err = repo.Withdraw(ctx, withdraw)
	require.NoError(t, err)
	require.Equal(t, expectedWithdrawID, got)

	gotTransactionSummary, err := repo.GetTransactionSummary(ctx, time.Now().Add(-(time.Hour * 24)), time.Now().Add(time.Hour*24))
	require.NoError(t, err)
	require.Len(t, gotTransactionSummary, 1)
	require.Equal(t, account.ExchangeID, gotTransactionSummary[0].ExchangeID)
	require.Equal(t, float64(900), gotTransactionSummary[0].TotalAmount)
	require.Equal(t, int64(2), gotTransactionSummary[0].TransactionCount) // 1 withdraw | 1 deposit
}
