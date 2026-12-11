package server

import (
	chi "github.com/go-chi/chi/v5"
)

func newRouter() chi.Router {
	return chi.NewRouter()
}
