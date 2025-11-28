package exchange

import (
	"encoding/json"
	"net/http"
	"time"
)

// @Summary Transaction used to report transaction volumes per Exchange for each
// day within a date range.
// @Tags exchanges
// @Accept json
// @Produce json
// @Param start_date query string true "Start date (YYYY-MM-DD)"
// @Param end_date query string true "End date (YYYY-MM-DD)"
// @Success 200 {array} Transactions
// @Failure 400 {object} map[string]string "Invalid parameters"
// @Failure 404 {object} map[string]string "Exchange not found"
// @Router /v1/exchanges/transactions [get]
func (h *handler) Transaction(w http.ResponseWriter, r *http.Request) {
	startDateStr := r.URL.Query().Get("start_date")
	endDateStr := r.URL.Query().Get("end_date")

	if startDateStr == "" || endDateStr == "" {
		h.writeError(w, http.StatusBadRequest, "missing required parameters")
		return
	}

	const layout = "2006-01-02" // ISO (YYYY-MM-DD)
	startDate, err := time.Parse(layout, startDateStr)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid start date format, expected YYYY-MM-DD")
		return
	}

	endDate, err := time.Parse(layout, endDateStr)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid end date format, expected YYYY-MM-DD")
		return
	}

	if endDate.Before(startDate) {
		h.writeError(w, http.StatusBadRequest, "end date cannot be before start_ ate")
		return
	}

	serviceResponse, err := h.service.GetTransactionSummary(r.Context(), startDate, endDate)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if len(serviceResponse) == 0 {
		h.writeError(w, http.StatusNotFound, "not found")
		return
	}

	out := make([]Transactions, len(serviceResponse))
	for i, transaction := range serviceResponse {
		out[i] = Transactions{
			ExchangeID:       transaction.ExchangeID,
			TotalAmount:      transaction.TotalAmount,
			TransactionCount: transaction.TransactionCount,
		}
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(out)
}
