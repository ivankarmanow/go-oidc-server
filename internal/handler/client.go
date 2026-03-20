package handler

import (
	"fmt"
	"net/http"
	"oidc-server/internal/domain"
	"oidc-server/internal/dto"
	"oidc-server/internal/service"
	"strconv"

	"github.com/go-chi/chi/v5"
)

type ClientHandler struct {
	Srv *service.ClientService
}

func (h *ClientHandler) Register(r chi.Router) {
	r.Get("/ping", h.Ping)
	r.Post("/create", h.Create)
	r.Get("/get", h.Get)
	r.Get("/all", h.GetAll)
}

func (h *ClientHandler) Ping(w http.ResponseWriter, r *http.Request) {
	ResponseOK(w, map[string]string{"ping": "pong"})
}

func (h *ClientHandler) Create(w http.ResponseWriter, r *http.Request) {
	var clientIn dto.ClientInput
	//var testIn map[string]any
	//parseJSON(r, &testIn)
	//fmt.Printf("%#v\n", testIn)
	err := parseJSON(r, &clientIn)
	if err != nil {
		Error(w, err.Error(), http.StatusBadRequest)
		return
	}
	errors := make(map[string]string)
	if clientIn.Name == "" {
		errors["name"] = "name is required"
	}
	if clientIn.ClientId == "" {
		errors["client_id"] = "client_id is required"
	}
	if len(errors) > 0 {
		Error(w, errors, http.StatusBadRequest)
		return
	}
	fmt.Printf("%#v\n", clientIn)
	client, err := h.Srv.Create(r.Context(), clientIn)
	if err != nil {
		Error(w, err.Error(), http.StatusInternalServerError)
	} else {
		Response(w, client, http.StatusCreated)
	}
}

func (h *ClientHandler) Get(w http.ResponseWriter, r *http.Request) {
	id := r.URL.Query().Get("id")
	clientId := r.URL.Query().Get("client_id")
	var client *domain.Client
	var err error
	if id != "" {
		id, err := strconv.Atoi(id)
		if err != nil {
			Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		client, err = h.Srv.GetById(r.Context(), id)
	} else if clientId != "" {
		client, err = h.Srv.GetByClientId(r.Context(), clientId)
	} else {
		Error(w, "id or client_id is required", http.StatusBadRequest)
		return
	}
	if err != nil {
		Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	ResponseOK(w, client)
}

func (h *ClientHandler) GetAll(w http.ResponseWriter, r *http.Request) {
	clients, err := h.Srv.GetAll(r.Context())
	if err != nil {
		Error(w, err.Error(), http.StatusInternalServerError)
	} else {
		ResponseOK(w, clients)
	}
}
