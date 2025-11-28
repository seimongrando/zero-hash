package handlers

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	_ "github.com/seimongrando/zero-hash/docs"
	httpSwagger "github.com/swaggo/http-swagger"
)

// NewHandler register routable components
// and prepares the chi framework with basic middlewares
func NewHandler(hs ...routable) http.Handler {
	r := chi.NewRouter()
	r.Use(middleware.RequestID, middleware.Logger, middleware.Recoverer)
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	for _, h := range hs {
		r.Mount(h.Prefix(), h.Routes())
	}

	return r
}
