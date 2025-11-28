package repository

import (
	"context"
	"fmt"
	"github.com/google/uuid"
	"time"

	"gorm.io/gorm"

	domain "github.com/seimongrando/zero-hash/internal/domain/exchange"
)

// repository handles database operations for Exchange entities.
type repository struct {
	db *gorm.DB
}

// New initializes the repository and runs migrations.
func New(db *gorm.DB) (*repository, error) {
	if err := db.AutoMigrate(&domain.Exchange{}, &domain.Account{}, &domain.Transaction{}); err != nil {
		return nil, fmt.Errorf("error migrating domain.Exchange: %w", err)
	}
	return &repository{db: db}, nil
}

// Create inserts a new Exchange record into the database and returns its ID.
func (r *repository) Create(ctx context.Context, e *domain.Exchange) (uuid.UUID, error) {
	if err := r.db.WithContext(ctx).Create(e).Error; err != nil {
		return uuid.Nil, fmt.Errorf("failed to create exchange: %w", err)
	}
	return e.ID, nil
}

// GetByID retrieves an Exchange by its ID.
func (r *repository) GetByID(ctx context.Context, id string) (*domain.Exchange, error) {
	var exchange domain.Exchange
	if err := r.db.WithContext(ctx).First(&exchange, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("failed to get exchange by id: %w", err)
	}
	return &exchange, nil
}

// CreateAccount inserts a new Account record into the database and returns its ID.
func (r *repository) CreateAccount(ctx context.Context, a *domain.Account) (uuid.UUID, error) {
	if err := r.db.WithContext(ctx).Create(a).Error; err != nil {
		return uuid.Nil, fmt.Errorf("failed to create account: %w", err)
	}
	return a.ID, nil
}

// GetAccountByID retrieves an Account by its ID.
func (r *repository) GetAccountByID(ctx context.Context, id string) (*domain.Account, error) {
	var account domain.Account
	if err := r.db.WithContext(ctx).First(&account, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("failed to get account by id: %w", err)
	}
	return &account, nil
}

// Deposit inserts a new Transaction record into the database and returns its ID.
func (r *repository) Deposit(ctx context.Context, t *domain.Transaction) (uuid.UUID, error) {
	return t.ID, r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		t.Type = domain.Deposit
		return tx.Create(t).Error
	})
}

// Withdraw inserts a new Transaction record into the database and returns its ID.
func (r *repository) Withdraw(ctx context.Context, t *domain.Transaction) (uuid.UUID, error) {
	return t.ID, r.db.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var balance float64
		err := tx.Raw(
			`
			SELECT 	COALESCE(SUM(CASE WHEN type='DEPOSIT' THEN amount ELSE -amount END), 0)
			FROM 	transactions 
			WHERE 	account_id = ?
		`,
			t.AccountID).Scan(&balance).Error
		if err != nil {
			return err
		}

		if balance < t.Amount {
			return fmt.Errorf("insufficient funds")
		}

		t.Type = domain.Withdraw
		return tx.Create(t).Error
	})
}

// GetBalances retrieves the balances an individual user holds across all exchange accounts.
func (r *repository) GetBalances(ctx context.Context, userID uuid.UUID) ([]domain.AccountBalance, error) {
	var results []domain.AccountBalance
	err := r.db.WithContext(ctx).Raw(`
		SELECT
		  transactions.exchange_id,
		  transactions.account_id,
		  SUM(CASE WHEN transactions.type = 'DEPOSIT' THEN transactions.amount ELSE -transactions.amount END) AS balance,
		  SUM(SUM(CASE WHEN transactions.type = 'DEPOSIT' THEN transactions.amount ELSE -transactions.amount END)) OVER () AS total_balance
		FROM transactions inner join accounts on (transactions.account_id = accounts.id)
		WHERE accounts.user_id = ?
		GROUP BY transactions.exchange_id
		HAVING balance > 0
	`, userID).Scan(&results).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch balances: %w", err)
	}
	return results, nil
}

// GetTransactionSummary report transaction volumes per exchange for each  day within a date range.
func (r *repository) GetTransactionSummary(ctx context.Context, startDate, endDate time.Time) ([]domain.TransactionSummary, error) {
	var summaries []domain.TransactionSummary
	err := r.db.WithContext(ctx).Raw(`
		SELECT
			exchange_id,
			COUNT(*) AS transaction_count,
			SUM(CASE WHEN type = 'DEPOSIT' THEN amount ELSE -amount END) AS total_amount
		FROM transactions
		WHERE created_at BETWEEN ? AND ?
		GROUP BY exchange_id
		HAVING total_amount <> 0
		ORDER BY total_amount DESC
	`, startDate, endDate).Scan(&summaries).Error
	if err != nil {
		return nil, fmt.Errorf("failed to fetch transaction summary: %w", err)
	}
	return summaries, nil
}
