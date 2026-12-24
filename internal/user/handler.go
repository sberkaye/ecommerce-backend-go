// transport layer of the application, handles HTTP requests and responses
package user

import (
	"encoding/json"
	"net/http"

	"github.com/sberkaye/ecommerce-backend-go/internal/platform/utils"
)

type Handler struct {
	service *Service
}

func NewHandler(service *Service) *Handler {
	return &Handler{
		service: service,
	}
}

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /users", h.list)
	mux.HandleFunc("POST /users", h.create)
	mux.HandleFunc("GET /users/{id}", h.get)
}

func (h *Handler) list(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	usersList, err := h.service.List(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, usersList)
}

func (h *Handler) get(w http.ResponseWriter, r *http.Request) {
	// get the required info from the request
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "id cannot be empty", http.StatusBadRequest)
	}
	ctx := r.Context()

	// call the service layer for data retrieval
	user, err := h.service.Get(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	// return user data
	utils.WriteJSON(w, http.StatusOK, user)
}

func (h *Handler) create(w http.ResponseWriter, r *http.Request) {
	// read the request body into the proper struct
	var req CreateUserRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid JSON", http.StatusBadRequest)
		return
	}

	// call into the service layer for user creation
	ctx := r.Context()

	user, err := h.service.Create(ctx, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}

	utils.WriteJSON(w, http.StatusCreated, user)
}
