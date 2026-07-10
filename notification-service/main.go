// notification-service/main.go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// Notification структура уведомления
type Notification struct {
	ID      int       `json:"id"`
	UserID  int       `json:"user_id"`
	Type    string    `json:"type"` // email, sms, push
	Subject string    `json:"subject"`
	Message string    `json:"message"`
	Status  string    `json:"status"` // pending, sent, failed
	Created time.Time `json:"created"`
}

// NotificationService сервис для работы с уведомлениями
type NotificationService struct {
	notifications []Notification
	mu            sync.RWMutex
	nextID        int
}

func NewNotificationService() *NotificationService {
	return &NotificationService{
		notifications: make([]Notification, 0),
		nextID:        1,
	}
}

// SendNotification отправка уведомления
func (s *NotificationService) SendNotification(userID int, notificationType, subject, message string) Notification {
	s.mu.Lock()
	defer s.mu.Unlock()

	notification := Notification{
		ID:      s.nextID,
		UserID:  userID,
		Type:    notificationType,
		Subject: subject,
		Message: message,
		Status:  "pending",
		Created: time.Now(),
	}

	s.notifications = append(s.notifications, notification)
	s.nextID++

	// Асинхронная отправка
	go s.processNotification(notification.ID)

	return notification
}

// processNotification обработка уведомления
func (s *NotificationService) processNotification(notificationID int) {
	time.Sleep(1 * time.Second)

	s.mu.Lock()
	defer s.mu.Unlock()

	for i, notification := range s.notifications {
		if notification.ID == notificationID {
			// Симуляция отправки
			success := s.simulateSending(notification)
			if success {
				s.notifications[i].Status = "sent"
				fmt.Printf("✓ Уведомление отправлено: %s для пользователя %d\n",
					notification.Subject, notification.UserID)
			} else {
				s.notifications[i].Status = "failed"
				fmt.Printf("✗ Не удалось отправить уведомление для пользователя %d\n",
					notification.UserID)
			}
			break
		}
	}
}

// simulateSending симуляция отправки уведомления
func (s *NotificationService) simulateSending(notification Notification) bool {
	switch notification.Type {
	case "email":
		fmt.Printf("📧 Отправка email: %s -> %s\n", notification.Subject, notification.Message)
		return true
	case "sms":
		fmt.Printf("📱 Отправка SMS: %s\n", notification.Message)
		return true
	case "push":
		fmt.Printf("🔔 Отправка push: %s\n", notification.Message)
		return true
	default:
		return false
	}
}

// GetNotification получение уведомления по ID
func (s *NotificationService) GetNotification(id int) (Notification, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, notification := range s.notifications {
		if notification.ID == id {
			return notification, true
		}
	}
	return Notification{}, false
}

// GetUserNotifications получение уведомлений пользователя
func (s *NotificationService) GetUserNotifications(userID int) []Notification {
	s.mu.RLock()
	defer s.mu.RUnlock()

	var result []Notification
	for _, notification := range s.notifications {
		if notification.UserID == userID {
			result = append(result, notification)
		}
	}
	return result
}

// HTTP handlers
var notificationService = NewNotificationService()

func sendNotificationHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	userID, _ := strconv.Atoi(userIDStr)

	notificationType := r.URL.Query().Get("type")
	subject := r.URL.Query().Get("subject")
	message := r.URL.Query().Get("message")

	if userID <= 0 || notificationType == "" || message == "" {
		http.Error(w, "Invalid parameters", http.StatusBadRequest)
		return
	}

	notification := notificationService.SendNotification(userID, notificationType, subject, message)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notification)
}

func getNotificationHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	notification, found := notificationService.GetNotification(id)
	if !found {
		http.Error(w, "Notification not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notification)
}

func getUserNotificationsHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	userID, _ := strconv.Atoi(userIDStr)

	notifications := notificationService.GetUserNotifications(userID)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notifications)
}

// Специальные эндпоинты для уведомлений о заказах
func notifyOrderCreatedHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	userID, _ := strconv.Atoi(userIDStr)

	orderIDStr := r.URL.Query().Get("order_id")
	orderID := orderIDStr

	subject := "Заказ создан"
	message := fmt.Sprintf("Ваш заказ #%s успешно создан", orderID)

	notification := notificationService.SendNotification(userID, "email", subject, message)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notification)
}

func notifyPaymentStatusHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	userIDStr := r.URL.Query().Get("user_id")
	userID, _ := strconv.Atoi(userIDStr)

	orderIDStr := r.URL.Query().Get("order_id")
	status := r.URL.Query().Get("status")

	var subject, message string
	switch status {
	case "paid":
		subject = "Оплата прошла успешно"
		message = fmt.Sprintf("Оплата по заказу #%s прошла успешно", orderIDStr)
	case "payment_failed":
		subject = "Ошибка оплаты"
		message = fmt.Sprintf("Не удалось обработать оплату по заказу #%s", orderIDStr)
	default:
		subject = "Обновление статуса заказа"
		message = fmt.Sprintf("Статус заказа #%s изменён на: %s", orderIDStr, status)
	}

	notification := notificationService.SendNotification(userID, "email", subject, message)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(notification)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "Notification Service is healthy")
}

func main() {
	http.HandleFunc("/notifications/send", sendNotificationHandler)
	http.HandleFunc("/notifications/get", getNotificationHandler)
	http.HandleFunc("/notifications/user", getUserNotificationsHandler)
	http.HandleFunc("/notifications/order-created", notifyOrderCreatedHandler)
	http.HandleFunc("/notifications/payment-status", notifyPaymentStatusHandler)
	http.HandleFunc("/health", healthHandler)

	fmt.Println("Notification Service запущен на :8084")
	http.ListenAndServe(":8084", nil)
}
