package user

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"net/http"
)

// @Summary Balance used to retrieve the balances an individual User holds across all
// exchange accounts.
// @Tags users
// @Accept json
// @Produce json
// @Param id   path string  true  "User ID"
// @Success 200 {object}  Balance
// @Failure 400 {string}  string "missing User id"
// @Failure 400 {string}  string "invalid json"
// @Failure 400 {string}  string "data validation"
// @Failure 404 {string}  string "not found"
// @Router /v1/users/{id}/balances [get]
func (h *handler) Balance(w http.ResponseWriter, r *http.Request) {
	id := chi.URLParam(r, "id")
	if id == "" {
		h.writeError(w, http.StatusBadRequest, "missing user id")
		return
	}

	serviceResponse, err := h.exchangeService.GetBalances(r.Context(), id)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if len(serviceResponse) == 0 {
		h.writeError(w, http.StatusNotFound, "not found")
		return
	}

	var out Balance
	for _, balance := range serviceResponse {
		out.TotalBalance = balance.Balance
		out.Summary = append(out.Summary, BalanceSummary{
			ExchangeID: balance.ExchangeID,
			AccountID:  balance.AccountID,
			Balance:    balance.Balance,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(out)
}
