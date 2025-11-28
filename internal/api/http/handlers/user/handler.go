package user

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"net/http"
)

type handler struct {
	userService     userService
	exchangeService exchangeService
}

func New(userService userService, exchangeService exchangeService) *handler {
	return &handler{
		userService:     userService,
		exchangeService: exchangeService,
	}
}

func (h *handler) Prefix() string {
	return "/v1/users"
}

func (h *handler) Routes() chi.Router {
	r := chi.NewRouter()
	r.Post("/", h.Create)
	r.Get("/{id}/balances", h.Balance)
	return r
}

func (h *handler) writeError(w http.ResponseWriter, code int, msg string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"error": msg})
}
