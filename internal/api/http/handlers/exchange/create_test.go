package exchange_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	handler "github.com/seimongrando/zero-hash/internal/api/http/handlers/exchange"
)

func Test_Handler_Create_Success(t *testing.T) {
	h, mock, finish := handler.CreateMocks(t)
	defer finish()

	input := handler.Exchange{
		Name:                  "TestExchange",
		MinimumAge:            18,
		MaximumTransferAmount: 500,
	}
	body, _ := json.Marshal(input)
	req := httptest.NewRequest(http.MethodPost, "/v1/exchanges", bytes.NewReader(body))
	w := httptest.NewRecorder()

	expectedID := uuid.New()

	mock.Service.EXPECT().
		Create(gomock.Any(), input.Name, input.MinimumAge, input.MaximumTransferAmount).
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

	req := httptest.NewRequest(http.MethodPost, "/v1/exchanges", bytes.NewBufferString("{invalid json"))
	w := httptest.NewRecorder()

	h.Create(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func Test_Handler_Create_ServiceError(t *testing.T) {
	h, mock, finish := handler.CreateMocks(t)
	defer finish()

	input := handler.Exchange{
		Name:                  "BadExchange",
		MinimumAge:            18,
		MaximumTransferAmount: 100,
	}
	body, _ := json.Marshal(input)
	req := httptest.NewRequest(http.MethodPost, "/v1/exchanges", bytes.NewReader(body))
	w := httptest.NewRecorder()

	mock.Service.EXPECT().
		Create(gomock.Any(), input.Name, input.MinimumAge, input.MaximumTransferAmount).
		Return(uuid.Nil, fmt.Errorf("service failure")).
		Times(1)

	h.Create(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
