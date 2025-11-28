package repository

import (
	"context"
	"fmt"
	"github.com/google/uuid"

	"gorm.io/gorm"

	domain "github.com/seimongrando/zero-hash/internal/domain/user"
)

// repository handles database operations for User entities.
type repository struct {
	db *gorm.DB
}

// New initializes the repository and runs migrations.
func New(db *gorm.DB) (*repository, error) {
	if err := db.AutoMigrate(&domain.User{}); err != nil {
		return nil, fmt.Errorf("error migrating domain.User: %w", err)
	}
	return &repository{db: db}, nil
}

// Create inserts a new User record into the database and returns its ID.
func (r *repository) Create(ctx context.Context, e *domain.User) (uuid.UUID, error) {
	if err := r.db.WithContext(ctx).Create(e).Error; err != nil {
		return uuid.Nil, fmt.Errorf("failed to create user: %w", err)
	}
	return e.ID, nil
}

// GetByID retrieves an User by its ID.
func (r *repository) GetByID(ctx context.Context, id string) (*domain.User, error) {
	var user domain.User
	if err := r.db.WithContext(ctx).First(&user, "id = ?", id).Error; err != nil {
		return nil, fmt.Errorf("failed to get user by id: %w", err)
	}
	return &user, nil
}
