package order

import (
	"encoding/json"
	"net/http"

	"github.com/sberkaye/ecommerce-backend-go/internal/platform/utils"
)

type OrderHandler struct {
	service *OrderService
}

func NewHandler(service *OrderService) *OrderHandler {
	return &OrderHandler{
		service: service,
	}
}

func (oh *OrderHandler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /orders", oh.list)
	mux.HandleFunc("GET /orders/{id}", oh.get)
	mux.HandleFunc("POST /orders", oh.create)
}

func (oh *OrderHandler) list(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()

	ordersList, err := oh.service.List(ctx)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, ordersList)
}

func (oh *OrderHandler) create(w http.ResponseWriter, r *http.Request) {
	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "invalid json", http.StatusBadRequest)
		return
	}

	ctx := r.Context()

	newOrder, err := oh.service.Create(ctx, req)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusCreated, newOrder)
}

func (oh *OrderHandler) get(w http.ResponseWriter, r *http.Request) {
	id := r.PathValue("id")
	if id == "" {
		http.Error(w, "id is required", http.StatusBadRequest)
		return
	}
	ctx := r.Context()

	order, err := oh.service.Get(ctx, id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	utils.WriteJSON(w, http.StatusOK, order)
}
