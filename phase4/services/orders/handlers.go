package main

import (
	"encoding/json"
	"net/http"
	"strconv"
)

type APIHandler struct {
	DB    *Database
	Queue *Queue
}

func (h *APIHandler) CreateOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	var req CreateOrderRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	if req.UserID == "" || len(req.Items) == 0 {
		http.Error(w, "Invalid request", http.StatusBadRequest)
		return
	}

	// Create order
	orderID, err := h.DB.CreateOrder(req.UserID, req.Items)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// Publish event to queue (async)
	if h.Queue != nil {
		go func() {
			if err := h.Queue.PublishOrderCreated(orderID, req.UserID, req.Items); err != nil {
				// Log error but don't fail the request
				// In production, use proper logging
			}
		}()
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"order_id": orderID,
		"status":   "created",
	})
}

func (h *APIHandler) GetOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	if idStr == "" {
		idStr = r.URL.Path[len("/api/orders/"):]
	}

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "Invalid order ID", http.StatusBadRequest)
		return
	}

	order, err := h.DB.GetOrder(id)
	if err != nil {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

