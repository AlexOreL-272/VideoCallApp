package server

import (
	"net/http"

	"github.com/go-chi/chi"
)

type Router struct {
	Router *chi.Mux

	handler     *Handler
	static      *StaticFileHandler
	middlewares []func(next http.Handler) http.Handler
}

func NewRouter(
	handler *Handler,
	static *StaticFileHandler,
	middlewares ...func(next http.Handler) http.Handler,
) *Router {
	return &Router{
		Router:  chi.NewRouter(),
		handler: handler,
	}
}

func (r *Router) SetupRoutes() {
	r.Router.Use(r.middlewares...)

	r.Router.Get("/ping", r.handler.Ping)
}
