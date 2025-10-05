package http

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type RouteRegistrar interface {
	Register(r chi.Router)
}

func NewRouter(mw []func(http.Handler) http.Handler, regs ...RouteRegistrar) http.Handler {
	r := chi.NewRouter()

	for _, m := range mw {
		r.Use(m)
	}

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("ok"))
	})

	for _, rr := range regs {
		rr.Register(r)
	}

	return r
}
