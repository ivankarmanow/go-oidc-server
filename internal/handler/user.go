package handler

import (
	"net/http"
	"oidc-server/internal/domain"
	"oidc-server/internal/dto"
	"oidc-server/internal/service"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type UserHandler struct {
	Srv *service.UserService
}

func (h *UserHandler) Register(r chi.Router) {
	r.Get("/rights", h.AllRights)
	r.Post("/create", h.Create)
	r.Get("/get", h.Get)
}

func (h *UserHandler) Create(w http.ResponseWriter, r *http.Request) {
	var user dto.UserApiInput
	err := parseJSON(r, &user)
	if err != nil {
		Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	createdUser, err := h.Srv.Create(r.Context(), &user)
	if err != nil {
		Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	Response(w, createdUser, http.StatusCreated)
}

func (h *UserHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	email := r.URL.Query().Get("email")
	var user *domain.User
	var err error
	if id != "" {
		id, err := strconv.Atoi(id)
		if err != nil {
			Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		user, err = h.Srv.GetById(r.Context(), id)
	} else if email != "" {
		user, err = h.Srv.GetByEmail(r.Context(), email)
	} else {
		Error(w, "id or email is required", http.StatusBadRequest)
		return
	}
	if err != nil {
		Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	ResponseOK(w, user)
}

func (h *UserHandler) AllRights(w http.ResponseWriter, r *http.Request) {
	rights, err := h.Srv.AllRights(r.Context())
	if err != nil {
		Error(w, err.Error(), http.StatusInternalServerError)
	}
	ResponseOK(w, rights)
}
