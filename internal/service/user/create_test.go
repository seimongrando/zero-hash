package service_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	domain "github.com/seimongrando/zero-hash/internal/domain/user"
	service "github.com/seimongrando/zero-hash/internal/service/user"
)

func Test_Service_Create_Success(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := service.NewMockrepository(ctrl)
	svc := service.New(mockRepo)

	ctx := context.Background()
	expectedID := uuid.New()

	mockRepo.EXPECT().
		Create(ctx, gomock.AssignableToTypeOf(&domain.User{})).
		Return(expectedID, nil).
		Times(1)

	id, err := svc.Create(ctx, "Test Username", time.Now().UTC(), "Test Document Number")
	require.NoError(t, err)
	require.Equal(t, expectedID, id)
}

func Test_Service_Create_ValidationError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := service.NewMockrepository(ctrl)
	svc := service.New(mockRepo)

	ctx := context.Background()

	id, err := svc.Create(ctx, "", time.Now().UTC(), "Test Document Number")
	require.Error(t, err)
	require.Equal(t, uuid.Nil, id)
}

func Test_Service_Create_RepositoryError(t *testing.T) {
	ctrl := gomock.NewController(t)
	defer ctrl.Finish()

	mockRepo := service.NewMockrepository(ctrl)
	svc := service.New(mockRepo)

	ctx := context.Background()
	expectedErr := fmt.Errorf("db error")

	mockRepo.EXPECT().
		Create(ctx, gomock.Any()).
		Return(uuid.Nil, expectedErr).
		Times(1)

	id, err := svc.Create(ctx, "Test Username", time.Now().UTC(), "Test Document Number")
	require.Error(t, err)
	require.Contains(t, err.Error(), "db error")
	require.Equal(t, uuid.Nil, id)
}
