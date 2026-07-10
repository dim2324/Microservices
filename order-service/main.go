// order-service/main.go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Order структура заказа
type Order struct {
	ID      int       `json:"id"`
	UserID  int       `json:"user_id"`
	Item    string    `json:"item"`
	Amount  int       `json:"amount"`
	Status  string    `json:"status"`
	Created time.Time `json:"created"`
}

// OrderService сервис для работы с заказами
type OrderService struct {
	orders []Order
	mu     sync.RWMutex
	nextID int
}

func NewOrderService() *OrderService {
	return &OrderService{
		orders: make([]Order, 0),
		nextID: 1,
	}
}

// CreateOrder создание нового заказа
func (s *OrderService) CreateOrder(userID int, item string, amount int) Order {
	s.mu.Lock()
	defer s.mu.Unlock()

	order := Order{
		ID:      s.nextID,
		UserID:  userID,
		Item:    item,
		Amount:  amount,
		Status:  "created",
		Created: time.Now(),
	}

	s.orders = append(s.orders, order)
	s.nextID++

	return order
}

// GetOrder получение заказа по ID
func (s *OrderService) GetOrder(id int) (Order, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, order := range s.orders {
		if order.ID == id {
			return order, true
		}
	}
	return Order{}, false
}

// ListOrders получение всех заказов
func (s *OrderService) ListOrders() []Order {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]Order, len(s.orders))
	copy(result, s.orders)
	return result
}

// UpdateOrderStatus обновление статуса заказа
func (s *OrderService) UpdateOrderStatus(id int, status string) bool {
	s.mu.Lock()
	defer s.mu.Unlock()

	for i, order := range s.orders {
		if order.ID == id {
			s.orders[i].Status = status
			return true
		}
	}
	return false
}

// HTTP handlers
var orderService = NewOrderService()

func createOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	userID, _ := strconv.Atoi(userIDStr)
	item := r.URL.Query().Get("item")
	amountStr := r.URL.Query().Get("amount")
	amount, _ := strconv.Atoi(amountStr)

	if amount <= 0 {
		amount = 1
	}

	order := orderService.CreateOrder(userID, item, amount)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func getOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	order, found := orderService.GetOrder(id)
	if !found {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(order)
}

func listOrdersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	orders := orderService.ListOrders()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(orders)
}

func updateOrderStatusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPut {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)
	status := r.URL.Query().Get("status")

	if !orderService.UpdateOrderStatus(id, status) {
		http.Error(w, "Order not found", http.StatusNotFound)
		return
	}

	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Order %d status updated to %s", id, status)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Order Service is healthy")
}

func main() {
	http.HandleFunc("/orders/create", createOrderHandler)
	http.HandleFunc("/orders/get", getOrderHandler)
	http.HandleFunc("/orders/list", listOrdersHandler)
	http.HandleFunc("/orders/status", updateOrderStatusHandler)
	http.HandleFunc("/health", healthHandler)

	fmt.Println("Order Service запущен на :8081")
	http.ListenAndServe(":8081", nil)
}
