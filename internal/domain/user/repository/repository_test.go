package repository_test

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/require"
	"gorm.io/driver/sqlite"
	"gorm.io/gorm"

	domain "github.com/seimongrando/zero-hash/internal/domain/user"
	"github.com/seimongrando/zero-hash/internal/domain/user/repository"
)

func setupTestDB(t *testing.T) *gorm.DB {
	db, err := gorm.Open(sqlite.Open(":memory:"), &gorm.Config{})
	require.NoError(t, err)

	err = db.AutoMigrate(&domain.User{})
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
	user := &domain.User{
		ID:             expectedID,
		Username:       "TestUserName",
		DateOfBirth:    time.Now().UTC(),
		DocumentNumber: "TestDocumentNumber",
	}

	got, err := repo.Create(ctx, user)
	require.NoError(t, err)
	require.Equal(t, expectedID, got)

	// Fetch entity
	found, err := repo.GetByID(ctx, user.ID.String())
	require.NoError(t, err)
	require.NotNil(t, found)
	require.Equal(t, user.ID, found.ID)
	require.Equal(t, user.Username, found.Username)
	require.Equal(t, user.DateOfBirth, found.DateOfBirth)
	require.Equal(t, user.DocumentNumber, found.DocumentNumber)
}

func Test_Repository_Create_DuplicatedExchange(t *testing.T) {
	ctx := context.Background()
	db := setupTestDB(t)

	repo, err := repository.New(db)
	require.NoError(t, err)

	// Create entity
	expectedID := uuid.New()
	user := &domain.User{
		ID:             expectedID,
		Username:       "TestUserName",
		DateOfBirth:    time.Now().UTC(),
		DocumentNumber: "TestDocumentNumber",
	}

	got, err := repo.Create(ctx, user)
	require.NoError(t, err)
	require.Equal(t, expectedID, got)

	// Trying again with the same username | should fail
	expectedID = uuid.New()
	user = &domain.User{
		ID:             expectedID,
		Username:       "TestUserName",
		DateOfBirth:    time.Now().UTC(),
		DocumentNumber: "TestDocumentNumber",
	}
	got, err = repo.Create(ctx, user)
	require.Error(t, err)

	// Trying again with the same document number | should fail
	expectedID = uuid.New()
	user = &domain.User{
		ID:             expectedID,
		Username:       "TestUserName2",
		DateOfBirth:    time.Now().UTC(),
		DocumentNumber: "TestDocumentNumber",
	}
	got, err = repo.Create(ctx, user)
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
