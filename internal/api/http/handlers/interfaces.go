package handlers

import "github.com/go-chi/chi/v5"

type routable interface {
	Prefix() string
	Routes() chi.Router
}
