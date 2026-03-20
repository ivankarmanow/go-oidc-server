package handler

import (
	"net/http"
	"oidc-server/internal/domain"
	"oidc-server/internal/service"

	"github.com/go-chi/chi/v5"
)

type AuthHandler struct {
	Srv *service.AuthService
}

func (h *AuthHandler) Register(r chi.Router) {
	r.Post("/", h.Auth)
	r.Post("/refresh", h.Refresh)
}

func (h *AuthHandler) Auth(w http.ResponseWriter, r *http.Request) {
	type AuthBody struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	var body AuthBody
	if err := parseJSON(r, &body); err != nil {
		Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	result, err := h.Srv.Auth(r.Context(), body.Email, body.Password)
	if err != nil {
		Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	ResponseOK(w, result)
}

func (h *AuthHandler) Refresh(w http.ResponseWriter, r *http.Request) {
	type RefreshBody struct {
		RefreshToken string `json:"refresh_token"`
	}
	var body RefreshBody
	if err := parseJSON(r, &body); err != nil {
		Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	result, err := h.Srv.Refresh(r.Context(), domain.Token(body.RefreshToken))
	if err != nil {
		Error(w, err.Error(), http.StatusUnauthorized)
		return
	}
	ResponseOK(w, result)
}
