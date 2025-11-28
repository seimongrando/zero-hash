package exchange

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"net/http"
)

// @Summary Used to withdraw a specific amount from the users’ balance.
// @Tags accounts
// @Accept json
// @Produce json
// @Param exchange_id path string true "Exchange ID"
// @Param account_id path string true "Account ID"
// @Param body body Withdraw true "Withdraw payload"
// @Success 201 {object}  Withdraw
// @Failure 400 {string}  string "invalid json"
// @Failure 400 {string}  string "data validation"
// @Router /v1/exchanges/{exchange_id}/accounts/{account_id}/withdraws [post]
func (h *handler) Withdraw(w http.ResponseWriter, r *http.Request) {
	exchangeId := chi.URLParam(r, "exchange_id")
	if exchangeId == "" {
		h.writeError(w, http.StatusBadRequest, "missing exchange id")
		return
	}

	accountId := chi.URLParam(r, "account_id")
	if accountId == "" {
		h.writeError(w, http.StatusBadRequest, "missing account id")
		return
	}

	var in Withdraw
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	out, err := h.service.Withdraw(r.Context(), exchangeId, accountId, in.Amount)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(out)
}
