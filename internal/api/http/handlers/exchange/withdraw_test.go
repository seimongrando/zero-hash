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

func Test_Handler_Withdraw_Success(t *testing.T) {
	h, mock, finish := handler.CreateMocks(t)
	defer finish()

	exchangeID := uuid.NewString()
	accountID := uuid.NewString()
	amount := float64(1000)
	input := handler.Withdraw{
		Amount: amount,
	}
	body, _ := json.Marshal(input)
	req := httptest.NewRequest(http.MethodPost, "/v1/exchanges/{exchange_id}/accounts/{account_id}/withdraws", bytes.NewReader(body))
	rc := chi.NewRouteContext()
	rc.URLParams.Add("exchange_id", exchangeID)
	rc.URLParams.Add("account_id", accountID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))

	w := httptest.NewRecorder()

	expectedID := uuid.New()

	mock.Service.EXPECT().
		Withdraw(gomock.Any(), exchangeID, accountID, input.Amount).
		Return(expectedID, nil).
		Times(1)

	h.Withdraw(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, "application/json", resp.Header.Get("Content-Type"))

	var got uuid.UUID
	err := json.NewDecoder(resp.Body).Decode(&got)
	require.NoError(t, err)
	require.Equal(t, expectedID, got)
}

func Test_Handler_Withdraw_InvalidExchangeID(t *testing.T) {
	h, _, finish := handler.CreateMocks(t)
	defer finish()

	amount := float64(1000)
	input := handler.Deposit{
		Amount: amount,
	}
	body, _ := json.Marshal(input)
	req := httptest.NewRequest(http.MethodPost, "/v1/exchanges/{exchange_id}/accounts/{account_id}/withdraws", bytes.NewReader(body))
	w := httptest.NewRecorder()

	h.Withdraw(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func Test_Handler_Withdraw_InvalidAccountID(t *testing.T) {
	h, _, finish := handler.CreateMocks(t)
	defer finish()

	amount := float64(1000)
	input := handler.Withdraw{
		Amount: amount,
	}
	body, _ := json.Marshal(input)
	req := httptest.NewRequest(http.MethodPost, "/v1/exchanges/{exchange_id}/accounts/{account_id}/withdraws", bytes.NewReader(body))
	rc := chi.NewRouteContext()
	rc.URLParams.Add("exchange_id", "exchange_id")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))
	w := httptest.NewRecorder()

	h.Withdraw(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func Test_Handler_Withdraw_InvalidJSON(t *testing.T) {
	h, _, finish := handler.CreateMocks(t)
	defer finish()

	req := httptest.NewRequest(http.MethodPost, "/v1/exchanges/{exchange_id}/accounts/{account_id}/withdraws", bytes.NewBufferString("{invalid json"))
	rc := chi.NewRouteContext()
	rc.URLParams.Add("exchange_id", "id")
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))
	w := httptest.NewRecorder()

	h.Withdraw(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func Test_Handler_Withdraw_ServiceError(t *testing.T) {
	h, mock, finish := handler.CreateMocks(t)
	defer finish()

	exchangeID := uuid.NewString()
	accountID := uuid.NewString()
	amount := float64(1000)
	input := handler.Withdraw{
		Amount: amount,
	}
	body, _ := json.Marshal(input)
	req := httptest.NewRequest(http.MethodPost, "/v1/exchanges/{exchange_id}/accounts/{account_id}/withdraws", bytes.NewReader(body))
	rc := chi.NewRouteContext()
	rc.URLParams.Add("exchange_id", exchangeID)
	rc.URLParams.Add("account_id", accountID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))

	w := httptest.NewRecorder()

	mock.Service.EXPECT().
		Withdraw(gomock.Any(), exchangeID, accountID, input.Amount).
		Return(uuid.Nil, fmt.Errorf("service failure")).
		Times(1)

	h.Withdraw(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
