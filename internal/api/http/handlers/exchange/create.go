package exchange

import (
	"encoding/json"
	"net/http"
)

// @Summary Create a new Exchange
// @Tags exchanges
// @Accept json
// @Produce json
// @Param body body Exchange true "Exchange payload"
// @Success 201 {object}  Exchange
// @Failure 400 {string}  string "invalid json"
// @Failure 400 {string}  string "data validation"
// @Router /v1/exchanges [post]
func (h *handler) Create(w http.ResponseWriter, r *http.Request) {
	var in Exchange
	if err := json.NewDecoder(r.Body).Decode(&in); err != nil {
		h.writeError(w, http.StatusBadRequest, "invalid json")
		return
	}

	out, err := h.service.Create(r.Context(), in.Name, in.MinimumAge, in.MaximumTransferAmount)
	if err != nil {
		h.writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	_ = json.NewEncoder(w).Encode(out)
}
