package exchange_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	handler "github.com/seimongrando/zero-hash/internal/api/http/handlers/exchange"
)

func Test_Handler_CreateAccount_Success(t *testing.T) {
	h, mock, finish := handler.CreateMocks(t)
	defer finish()

	exchangeID := uuid.NewString()
	input := handler.Account{
		UserID: uuid.NewString(),
	}
	body, _ := json.Marshal(input)
	req := httptest.NewRequest(http.MethodPost, "/v1/exchanges/{exchange_id}/accounts", bytes.NewReader(body))
	rc := chi.NewRouteContext()
	rc.URLParams.Add("exchange_id", exchangeID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))

	w := httptest.NewRecorder()

	expectedID := uuid.New()

	mock.Service.EXPECT().
		CreateAccount(gomock.Any(), exchangeID, input.UserID).
		Return(expectedID, nil).
		Times(1)

	h.CreateAccount(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusCreated, resp.StatusCode)
	require.Equal(t, "application/json", resp.Header.Get("Content-Type"))

	var got uuid.UUID
	err := json.NewDecoder(resp.Body).Decode(&got)
	require.NoError(t, err)
	require.Equal(t, expectedID, got)
}

func Test_Handler_CreateAccount_InvalidExchangeID(t *testing.T) {
	h, _, finish := handler.CreateMocks(t)
	defer finish()

	input := handler.Account{
		UserID: uuid.NewString(),
	}
	body, _ := json.Marshal(input)
	req := httptest.NewRequest(http.MethodPost, "/v1/exchanges/{exchange_id}/accounts", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.CreateAccount(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func Test_Handler_CreateAccount_InvalidJSON(t *testing.T) {
	h, _, finish := handler.CreateMocks(t)
	defer finish()

	req := httptest.NewRequest(http.MethodPost, "/v1/exchanges/{exchange_id}/accounts", bytes.NewBufferString("{invalid json"))
	rc := chi.NewRouteContext()
	rc.URLParams.Add("exchange_id", "id")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))
	w := httptest.NewRecorder()

	h.CreateAccount(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func Test_Handler_CreateAccount_ServiceError(t *testing.T) {
	h, mock, finish := handler.CreateMocks(t)
	defer finish()

	exchangeID := uuid.NewString()
	input := handler.Account{
		UserID: uuid.NewString(),
	}
	body, _ := json.Marshal(input)
	req := httptest.NewRequest(http.MethodPost, "/v1/exchanges/{exchange_id}/accounts", bytes.NewReader(body))
	rc := chi.NewRouteContext()
	rc.URLParams.Add("exchange_id", exchangeID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))

	w := httptest.NewRecorder()

	mock.Service.EXPECT().
		CreateAccount(gomock.Any(), exchangeID, input.UserID).
		Return(uuid.Nil, fmt.Errorf("service failure")).
		Times(1)

	h.CreateAccount(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
