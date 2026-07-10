// api-gateway/main.go
package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type APIGateway struct {
	services map[string]string
}

func NewAPIGateway() *APIGateway {
	return &APIGateway{
		services: map[string]string{
			"orders":        "http://localhost:8081",
			"users":         "http://localhost:8082",
			"payments":      "http://localhost:8083",
			"notifications": "http://localhost:8084",
		},
	}
}

// Проксирование запросов к микросервисам
func (gw *APIGateway) proxyRequest(serviceName, endpoint string, w http.ResponseWriter, r *http.Request) {
	serviceURL, exists := gw.services[serviceName]
	if !exists {
		http.Error(w, "Service not found", http.StatusNotFound)
		return
	}

	targetURL := serviceURL + endpoint
	if r.URL.RawQuery != "" {
		targetURL += "?" + r.URL.RawQuery
	}

	req, err := http.NewRequest(r.Method, targetURL, r.Body)
	if err != nil {
		http.Error(w, "Failed to create request", http.StatusInternalServerError)
		return
	}

	// Копируем заголовки
	for name, values := range r.Header {
		for _, value := range values {
			req.Header.Add(name, value)
		}
	}

	client := &http.Client{Timeout: 30 * time.Second}
	resp, err := client.Do(req)
	if err != nil {
		http.Error(w, "Service unavailable", http.StatusServiceUnavailable)
		return
	}
	defer resp.Body.Close()

	// Копируем заголовки ответа
	for name, values := range resp.Header {
		for _, value := range values {
			w.Header().Add(name, value)
		}
	}

	w.WriteHeader(resp.StatusCode)
	io.Copy(w, resp.Body)
}

// Комплексный сценарий создания заказа
func (gw *APIGateway) createOrderWorkflow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	userID, _ := strconv.Atoi(userIDStr)
	item := r.URL.Query().Get("item")
	amountStr := r.URL.Query().Get("amount")
	amount, _ := strconv.Atoi(amountStr)

	if userID <= 0 || item == "" {
		http.Error(w, "user_id and item are required", http.StatusBadRequest)
		return
	}

	if amount <= 0 {
		amount = 1
	}

	// 1. Проверяем существование пользователя
	userResp, err := http.Get(fmt.Sprintf("%s/users/get?id=%d", gw.services["users"], userID))
	if err != nil || userResp.StatusCode != 200 {
		http.Error(w, "User not found", http.StatusBadRequest)
		return
	}
	userResp.Body.Close()

	// 2. Создаём заказ
	orderURL := fmt.Sprintf("%s/orders/create?user_id=%d&item=%s&amount=%d",
		gw.services["orders"], userID, url.QueryEscape(item), amount)
	orderResp, err := http.Post(orderURL, "", nil)
	if err != nil || orderResp.StatusCode != 200 {
		http.Error(w, "Failed to create order", http.StatusInternalServerError)
		return
	}

	var order map[string]interface{}
	json.NewDecoder(orderResp.Body).Decode(&order)
	orderResp.Body.Close()

	orderID := int(order["id"].(float64))

	// 3. Отправляем уведомление о создании заказа
	notifyURL := fmt.Sprintf("%s/notifications/order-created?user_id=%d&order_id=%d",
		gw.services["notifications"], userID, orderID)
	http.Post(notifyURL, "", nil)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"order":   order,
		"message": "Order created successfully",
	})
}

// Комплексный сценарий оплаты заказа
func (gw *APIGateway) payOrderWorkflow(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	orderIDStr := r.URL.Query().Get("order_id")
	orderID, _ := strconv.Atoi(orderIDStr)
	amountStr := r.URL.Query().Get("amount")
	amount, _ := strconv.ParseFloat(amountStr, 64)

	if orderID <= 0 || amount <= 0 {
		http.Error(w, "order_id and amount are required", http.StatusBadRequest)
		return
	}

	// 1. Получаем информацию о заказе
	orderResp, err := http.Get(fmt.Sprintf("%s/orders/get?id=%d", gw.services["orders"], orderID))
	if err != nil || orderResp.StatusCode != 200 {
		http.Error(w, "Order not found", http.StatusBadRequest)
		return
	}

	var order map[string]interface{}
	json.NewDecoder(orderResp.Body).Decode(&order)
	orderResp.Body.Close()

	userID := int(order["user_id"].(float64))

	// 2. Инициируем платёж
	paymentURL := fmt.Sprintf("%s/payments/process?order_id=%d&user_id=%d&amount=%.2f",
		gw.services["payments"], orderID, userID, amount)
	paymentResp, err := http.Post(paymentURL, "", nil)
	if err != nil || paymentResp.StatusCode != 200 {
		http.Error(w, "Failed to process payment", http.StatusInternalServerError)
		return
	}

	var payment map[string]interface{}
	json.NewDecoder(paymentResp.Body).Decode(&payment)
	paymentResp.Body.Close()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"status":  "success",
		"payment": payment,
		"message": "Payment initiated successfully",
	})
}

// Health check для всех сервисов
func (gw *APIGateway) healthCheck(w http.ResponseWriter, r *http.Request) {
	health := make(map[string]string)

	for name, url := range gw.services {
		resp, err := http.Get(url + "/health")
		if err != nil {
			health[name] = "unhealthy"
		} else {
			resp.Body.Close()
			if resp.StatusCode == 200 {
				health[name] = "healthy"
			} else {
				health[name] = "unhealthy"
			}
		}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(health)
}

var gateway = NewAPIGateway()

func main() {
	// Основные эндпоинты с проксированием
	http.HandleFunc("/api/users/", func(w http.ResponseWriter, r *http.Request) {
		endpoint := r.URL.Path[len("/api/users"):]
		gateway.proxyRequest("users", "/users"+endpoint, w, r)
	})

	http.HandleFunc("/api/orders/", func(w http.ResponseWriter, r *http.Request) {
		endpoint := r.URL.Path[len("/api/orders"):]
		gateway.proxyRequest("orders", "/orders"+endpoint, w, r)
	})

	http.HandleFunc("/api/payments/", func(w http.ResponseWriter, r *http.Request) {
		endpoint := r.URL.Path[len("/api/payments"):]
		gateway.proxyRequest("payments", "/payments"+endpoint, w, r)
	})

	http.HandleFunc("/api/notifications/", func(w http.ResponseWriter, r *http.Request) {
		endpoint := r.URL.Path[len("/api/notifications"):]
		gateway.proxyRequest("notifications", "/notifications"+endpoint, w, r)
	})

	// Комплексные сценарии
	http.HandleFunc("/api/workflow/create-order", gateway.createOrderWorkflow)
	http.HandleFunc("/api/workflow/pay-order", gateway.payOrderWorkflow)

	// Health check
	http.HandleFunc("/health", gateway.healthCheck)

	// Документация API
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		fmt.Fprintf(w, `
<!DOCTYPE html>
<html>
<head>
    <title>Микросервисная архитектура - API Gateway</title>
    <style>
        body { font-family: Arial, sans-serif; margin: 40px; }
        .endpoint { background: #f4f4f4; padding: 10px; margin: 10px 0; border-radius: 5px; }
        .method { font-weight: bold; color: #007acc; }
    </style>
</head>
<body>
    <h1>🚀 API Gateway - Микросервисная архитектура</h1>
    
    <h2>Комплексные сценарии:</h2>
    <div class="endpoint">
        <div class="method">POST</div>
        <div>/api/workflow/create-order?user_id=1&item=laptop&amount=2</div>
        <div>Создание заказа с уведомлением</div>
    </div>
    
    <div class="endpoint">
        <div class="method">POST</div>
        <div>/api/workflow/pay-order?order_id=1&amount=1500.00</div>
        <div>Оплата заказа</div>
    </div>
    
    <h2>Сервис пользователей:</h2>
    <div class="endpoint">
        <div class="method">POST</div>
        <div>/api/users/create?name=John&email=john@example.com</div>
    </div>
    <div class="endpoint">
        <div class="method">GET</div>
        <div>/api/users/get?id=1</div>
    </div>
    <div class="endpoint">
        <div class="method">GET</div>
        <div>/api/users/list</div>
    </div>
    
    <h2>Сервис заказов:</h2>
    <div class="endpoint">
        <div class="method">POST</div>
        <div>/api/orders/create?user_id=1&item=laptop&amount=2</div>
    </div>
    <div class="endpoint">
        <div class="method">GET</div>
        <div>/api/orders/get?id=1</div>
    </div>
    <div class="endpoint">
        <div class="method">GET</div>
        <div>/api/orders/list</div>
    </div>
    
    <h2>Платёжный сервис:</h2>
    <div class="endpoint">
        <div class="method">POST</div>
        <div>/api/payments/process?order_id=1&user_id=1&amount=1500.00</div>
    </div>
    <div class="endpoint">
        <div class="method">GET</div>
        <div>/api/payments/get?id=1</div>
    </div>
    
    <h2>Сервис уведомлений:</h2>
    <div class="endpoint">
        <div class="method">POST</div>
        <div>/api/notifications/send?user_id=1&type=email&subject=Test&message=Hello</div>
    </div>
    <div class="endpoint">
        <div class="method">GET</div>
        <div>/api/notifications/user?user_id=1</div>
    </div>
    
    <h2>Health Check:</h2>
    <div class="endpoint">
        <div class="method">GET</div>
        <div>/health</div>
        <div>Проверка состояния всех сервисов</div>
    </div>
</body>
</html>
		`)
	})

	fmt.Println("🌐 API Gateway запущен на :8085")
	fmt.Println("📖 Документация доступна по адресу: http://localhost:8085")
	http.ListenAndServe(":8085", nil)
}
