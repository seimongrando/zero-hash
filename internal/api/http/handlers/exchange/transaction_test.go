package exchange_test

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/golang/mock/gomock"
	"github.com/google/uuid"
	"github.com/stretchr/testify/require"

	handler "github.com/seimongrando/zero-hash/internal/api/http/handlers/exchange"
	exchangeDomain "github.com/seimongrando/zero-hash/internal/domain/exchange"
)

func Test_Handler_Transaction_Success(t *testing.T) {
	h, mock, finish := handler.CreateMocks(t)
	defer finish()

	startDate := time.Now().Add(-24 * time.Hour).Truncate(24 * time.Hour)
	endDate := time.Now()

	startStr := startDate.Format("2006-01-02")
	endStr := endDate.Format("2006-01-02")

	req := httptest.NewRequest(http.MethodGet, "/v1/exchanges/transactions?start_date="+startStr+"&end_date="+endStr, nil)
	rc := chi.NewRouteContext()
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))

	w := httptest.NewRecorder()

	transactions := []exchangeDomain.TransactionSummary{
		exchangeDomain.TransactionSummary{
			ExchangeID:       uuid.New(),
			TotalAmount:      10,
			TransactionCount: 10,
		},
	}

	mock.Service.EXPECT().
		GetTransactionSummary(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(transactions, nil).
		Times(1)

	h.Transaction(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusOK, resp.StatusCode)
	require.Equal(t, "application/json", resp.Header.Get("Content-Type"))

	var got []handler.Transactions
	err := json.NewDecoder(resp.Body).Decode(&got)
	require.NoError(t, err)
	require.NotNil(t, got)
}

func Test_Handler_Transaction_InvalidDates(t *testing.T) {
	h, _, finish := handler.CreateMocks(t)
	defer finish()

	req := httptest.NewRequest(http.MethodGet, "/v1/exchanges/transactions", nil)
	rc := chi.NewRouteContext()
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))

	w := httptest.NewRecorder()

	h.Transaction(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func Test_Handler_Transaction_InvalidDateFormat(t *testing.T) {
	h, _, finish := handler.CreateMocks(t)
	defer finish()

	req := httptest.NewRequest(http.MethodGet, "/v1/exchanges/transactions?start_date=10-10-2000&end_date=10-10-2000", nil)
	rc := chi.NewRouteContext()
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))

	w := httptest.NewRecorder()

	h.Transaction(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}

func Test_Handler_Transaction_ServiceError(t *testing.T) {
	h, mock, finish := handler.CreateMocks(t)
	defer finish()

	startDate := time.Now().Add(-24 * time.Hour).Truncate(24 * time.Hour)
	endDate := time.Now()

	startStr := startDate.Format("2006-01-02")
	endStr := endDate.Format("2006-01-02")

	req := httptest.NewRequest(http.MethodGet, "/v1/exchanges/transactions?start_date="+startStr+"&end_date="+endStr, nil)
	rc := chi.NewRouteContext()
	req = req.WithContext(context.WithValue(req.Context(), chi.RouteCtxKey, rc))

	w := httptest.NewRecorder()

	mock.Service.EXPECT().
		GetTransactionSummary(gomock.Any(), gomock.Any(), gomock.Any()).
		Return(nil, fmt.Errorf("service error")).
		Times(1)

	h.Transaction(w, req)

	resp := w.Result()
	defer resp.Body.Close()

	require.Equal(t, http.StatusBadRequest, resp.StatusCode)
}
