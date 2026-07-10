// payment-service/main.go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Payment структура платежа
type Payment struct {
	ID      int       `json:"id"`
	OrderID int       `json:"order_id"`
	UserID  int       `json:"user_id"`
	Amount  float64   `json:"amount"`
	Status  string    `json:"status"` // pending, success, failed
	Created time.Time `json:"created"`
}

// PaymentService сервис для работы с платежами
type PaymentService struct {
	payments []Payment
	mu       sync.RWMutex
	nextID   int
}

func NewPaymentService() *PaymentService {
	return &PaymentService{
		payments: make([]Payment, 0),
		nextID:   1,
	}
}

// ProcessPayment обработка платежа
func (s *PaymentService) ProcessPayment(orderID, userID int, amount float64) Payment {
	s.mu.Lock()
	defer s.mu.Unlock()

	payment := Payment{
		ID:      s.nextID,
		OrderID: orderID,
		UserID:  userID,
		Amount:  amount,
		Status:  "pending",
		Created: time.Now(),
	}

	s.payments = append(s.payments, payment)
	s.nextID++

	// Симуляция обработки платежа
	go s.simulatePaymentProcessing(payment.ID)

	return payment
}

// simulatePaymentProcessing имитация обработки платежа
func (s *PaymentService) simulatePaymentProcessing(paymentID int) {
	time.Sleep(2 * time.Second)

	s.mu.Lock()
	defer s.mu.Unlock()

	for i, payment := range s.payments {
		if payment.ID == paymentID {
			// 90% успешных платежей
			if time.Now().UnixNano()%10 < 9 {
				s.payments[i].Status = "success"
				// Уведомляем Order Service об успешной оплате
				s.notifyOrderService(payment.OrderID, "paid")
			} else {
				s.payments[i].Status = "failed"
				s.notifyOrderService(payment.OrderID, "payment_failed")
			}
			break
		}
	}
}

// notifyOrderService уведомление Order Service
func (s *PaymentService) notifyOrderService(orderID int, status string) {
	// Здесь бы был HTTP-запрос к Order Service
	fmt.Printf("Уведомление Order Service: заказ %d, статус %s\n", orderID, status)
}

// GetPayment получение платежа по ID
func (s *PaymentService) GetPayment(id int) (Payment, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, payment := range s.payments {
		if payment.ID == id {
			return payment, true
		}
	}
	return Payment{}, false
}

// GetPaymentsByOrder получение платежей по заказу
func (s *PaymentService) GetPaymentsByOrder(orderID int) []Payment {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []Payment
	for _, payment := range s.payments {
		if payment.OrderID == orderID {
			result = append(result, payment)
		}
	}
	return result
}

// HTTP handlers
var paymentService = NewPaymentService()

func processPaymentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	orderIDStr := r.URL.Query().Get("order_id")
	orderID, _ := strconv.Atoi(orderIDStr)

	userIDStr := r.URL.Query().Get("user_id")
	userID, _ := strconv.Atoi(userIDStr)

	amountStr := r.URL.Query().Get("amount")
	amount, _ := strconv.ParseFloat(amountStr, 64)

	if orderID <= 0 || userID <= 0 || amount <= 0 {
		http.Error(w, "Invalid parameters", http.StatusBadRequest)
		return
	}

	payment := paymentService.ProcessPayment(orderID, userID, amount)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payment)
}

func getPaymentHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	payment, found := paymentService.GetPayment(id)
	if !found {
		http.Error(w, "Payment not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payment)
}

func getPaymentsByOrderHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	orderIDStr := r.URL.Query().Get("order_id")
	orderID, _ := strconv.Atoi(orderIDStr)

	payments := paymentService.GetPaymentsByOrder(orderID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(payments)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Payment Service is healthy")
}

func main() {
	http.HandleFunc("/payments/process", processPaymentHandler)
	http.HandleFunc("/payments/get", getPaymentHandler)
	http.HandleFunc("/payments/by-order", getPaymentsByOrderHandler)
	http.HandleFunc("/health", healthHandler)

	fmt.Println("Payment Service запущен на :8083")
	http.ListenAndServe(":8083", nil)
}
