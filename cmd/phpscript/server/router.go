package server

import (
	chi "github.com/go-chi/chi/v5"
)

// NewRouter returns the chi router a server mounts its modules on.
func NewRouter() chi.Router {
	return chi.NewRouter()
}
