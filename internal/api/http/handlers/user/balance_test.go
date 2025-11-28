package user_test

import (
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

	handler "github.com/seimongrando/zero-hash/internal/api/http/handlers/user"
	exchangeDomain "github.com/seimongrando/zero-hash/internal/domain/exchange"
)

func Test_Handler_Balance_Success(t *testing.T) {
	h, mock, finish := handler.CreateMocks(t)
	defer finish()

	userID := uuid.NewString()
	exchangeID := uuid.New()
	accountID := uuid.New()

	req := httptest.NewRequest(http.MethodGet, "/v1/users/{id}/balances", nil)
	rc := chi.NewRouteContext()
	rc.URLParams.Add("id", userID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))

	w := httptest.NewRecorder()

	balances := []exchangeDomain.AccountBalance{
		exchangeDomain.AccountBalance{
			ExchangeID:   exchangeID,
			AccountID:    accountID,
			Balance:      100,
			TotalBalance: 100,
		},
	}

	mock.ExchangeService.EXPECT().
		GetBalances(gomock.Any(), userID).
		Return(balances, nil).
		Times(1)

	h.Balance(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, "application/json", resp.Header.Get("Content-Type"))

	var got handler.Balance
	err := json.NewDecoder(resp.Body).Decode(&got)
	require.NoError(t, err)
	require.NotNil(t, got)
	require.Equal(t, got.Summary[0].Balance, balances[0].Balance)
}

func Test_Handler_Balance_InvalidUserID(t *testing.T) {
	h, _, finish := handler.CreateMocks(t)
	defer finish()

	req := httptest.NewRequest(http.MethodGet, "/v1/users/{id}/balances", nil)
	rc := chi.NewRouteContext()
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))

	w := httptest.NewRecorder()

	h.Balance(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func Test_Handler_Balance_ServiceError(t *testing.T) {
	h, mock, finish := handler.CreateMocks(t)
	defer finish()

	userID := uuid.NewString()

	req := httptest.NewRequest(http.MethodGet, "/v1/users/{id}/balances", nil)
	rc := chi.NewRouteContext()
	rc.URLParams.Add("id", userID)
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))

	w := httptest.NewRecorder()

	mock.ExchangeService.EXPECT().
		GetBalances(gomock.Any(), userID).
		Return(nil, fmt.Errorf("service error")).
		Times(1)

	h.Balance(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
