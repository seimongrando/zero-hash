package exchange

import (
	"encoding/json"
	"net/http"

	"github.com/go-chi/chi/v5"
)

type handler struct {
	service service
}

func New(service service) *handler {
	return &handler{
		service: service,
	}
}

func (h *handler) Prefix() string {
	return "/v1/exchanges"
}

func (h *handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/", h.Create)
	r.Get("/transactions", h.Transaction)
	r.Post("/{exchange_id}/accounts", h.CreateAccount)
	r.Post("/{exchange_id}/accounts/{account_id}/deposits", h.Deposit)
	r.Post("/{exchange_id}/accounts/{account_id}/withdraws", h.Withdraw)
	return r
}

func (h *handler) writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
