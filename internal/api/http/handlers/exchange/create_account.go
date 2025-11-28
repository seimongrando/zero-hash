package exchange

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"net/http"
)

// @Summary Create a new Account
// @Tags exchanges
// @Accept json
// @Produce json
// @Param exchange_id path string true "Exchange ID"
// @Param body body Account true "Account payload"
// @Success 201 {object}  Account
// @Failure 400 {string}  string "invalid json"
// @Failure 400 {string}  string "data validation"
// @Router /v1/exchanges/{id}/accounts [post]
func (h *handler) CreateAccount(w http.ResponseWriter, r *http.Request) {
	exchangeId := chi.URLParam(r, "exchange_id")
	if exchangeId == "" {
		h.writeError(w, http.StatusBadRequest, "missing exchange id")
		return
	}

	var in Account
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	out, err := h.service.CreateAccount(r.Context(), exchangeId, in.UserID)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(out)
}
