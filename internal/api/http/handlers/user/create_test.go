package user_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"

	"github.com/stretchr/testify/require"

	handler "github.com/seimongrando/zero-hash/internal/api/http/handlers/user"
)

func Test_Handler_Create_Success(t *testing.T) {
	h, mock, finish := handler.CreateMocks(t)
	defer finish()

	input := handler.User{
		Username:       "Test User",
		DateOfBirth:    time.Now().UTC(),
		DocumentNumber: "Test Document",
	}
	body, _ := json.Marshal(input)
	req := httptest.NewRequest(http.MethodPost, "/v1/users", bytes.NewReader(body))
	w := httptest.NewRecorder()

	expectedID := uuid.New()

	mock.UserService.EXPECT().
		Create(gomock.Any(), input.Username, input.DateOfBirth, input.DocumentNumber).
		Return(expectedID, nil).
		Times(1)

	h.Create(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusCreated, resp.StatusCode)
	require.Equal(t, "application/json", resp.Header.Get("Content-Type"))

	var got uuid.UUID
	err := json.NewDecoder(resp.Body).Decode(&got)
	require.NoError(t, err)
	require.Equal(t, expectedID, got)
}

func Test_Handler_Create_InvalidJSON(t *testing.T) {
	h, _, finish := handler.CreateMocks(t)
	defer finish()

	req := httptest.NewRequest(http.MethodPost, "/v1/users", bytes.NewBufferString("{invalid json"))
	w := httptest.NewRecorder()

	h.Create(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func Test_Handler_Create_ServiceError(t *testing.T) {
	h, mock, finish := handler.CreateMocks(t)
	defer finish()

	input := handler.User{
		Username:       "Test User",
		DateOfBirth:    time.Now().UTC(),
		DocumentNumber: "Test Document",
	}
	body, _ := json.Marshal(input)
	req := httptest.NewRequest(http.MethodPost, "/v1/users", bytes.NewReader(body))
	w := httptest.NewRecorder()

	mock.UserService.EXPECT().
		Create(gomock.Any(), input.Username, input.DateOfBirth, input.DocumentNumber).
		Return(uuid.Nil, fmt.Errorf("userService failure")).
		Times(1)

	h.Create(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
