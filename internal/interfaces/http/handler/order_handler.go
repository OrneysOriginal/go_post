package handler

import (
	"encoding/json"
	"net/http"
	"orders_ddd/internal/application/service"
	"orders_ddd/internal/domain/model"
	"orders_ddd/internal/infrastructure/kafka"
)

type OrderHandler struct {
	service *service.OrderService
	producer *kafka.Producer
}

func NewOrderHandler(s *service.OrderService, p *kafka.Producer) *OrderHandler {
	return &OrderHandler{
		service: s,
		producer: p,
	}
}

func (h *OrderHandler) GetOrderByID(w http.ResponseWriter, r *http.Request) {
	uid := r.URL.Query().Get("id")
	if uid == "" {
		http.Error(w, "Missing order id", http.StatusBadRequest)
		return
	}

	order, err := h.service.GetOrder(uid)
	if err != nil {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func (h *OrderHandler) CreateOrder(w http.ResponseWriter, r *http.Request) {
    var order model.Order
    
    if err := json.NewDecoder(r.Body).Decode(&order); err != nil {
        http.Error(w, "Invalid JSON: "+err.Error(), http.StatusBadRequest)
        return
    }

    if err := order.Validate(); err != nil {
        http.Error(w, "Validation error: "+err.Error(), http.StatusBadRequest)
        return
    }

    // Отправляем заказ в Kafka
    if err := h.producer.SendOrder(&order); err != nil {
        http.Error(w, "Failed to send order to queue: "+err.Error(), http.StatusInternalServerError)
        return
    }

    w.Header().Set("Content-Type", "application/json")
    w.WriteHeader(http.StatusCreated)
    json.NewEncoder(w).Encode(map[string]string{
        "message": "Order created and sent to queue",
        "order_uid": string(order.OrderUID),
    })
}
