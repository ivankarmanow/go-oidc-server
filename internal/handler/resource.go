package handler

import (
	"net/http"

	"github.com/go-chi/chi/v5"
)

type ResourceHandler struct {
	RequireAuth func(http.Handler) http.Handler
}

func (h *ResourceHandler) Register(r chi.Router) {
	r.With(h.RequireAuth).Get("/auth", h.Resource)
	r.Get("/no_auth", h.Resource)
}

func (*ResourceHandler) Resource(w http.ResponseWriter, r *http.Request) {
	ResponseOK(w, "OK")
}
