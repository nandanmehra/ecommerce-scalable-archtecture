package main

// Order represents a customer order
type Order struct {
	ID        int64      `json:"id"`
	UserID    string     `json:"user_id"`
	Total     float64    `json:"total"`
	Status    string     `json:"status"`
	Items     []OrderItem `json:"items"`
}

// OrderItem represents an item in an order
type OrderItem struct {
	ProductID int64   `json:"product_id"`
	Name      string  `json:"name"`
	Price     float64 `json:"price"`
	Quantity  int     `json:"quantity"`
}

// CreateOrderRequest represents the request to create an order
type CreateOrderRequest struct {
	UserID string     `json:"user_id"`
	Items  []OrderItem `json:"items"`
}

