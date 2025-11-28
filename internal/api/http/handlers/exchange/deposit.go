package exchange

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"net/http"
)

// @Summary Deposit used to add funds to a user’s Account.
// @Tags exchanges
// @Accept json
// @Produce json
// @Param exchange_id path string true "Exchange ID"
// @Param account_id path string true "Account ID"
// @Param body body Deposit true "Deposit payload"
// @Success 201 {object}  Deposit
// @Failure 400 {string}  string "invalid json"
// @Failure 400 {string}  string "data validation"
// @Router /v1/exchanges/{exchange_id}/accounts/{account_id}/deposits [post]
func (h *handler) Deposit(w http.ResponseWriter, r *http.Request) {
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

	var in Deposit
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	out, err := h.service.Deposit(r.Context(), exchangeId, accountId, in.Amount)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	_ = json.NewEncoder(w).Encode(out)
}
