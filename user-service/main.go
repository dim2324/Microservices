// user-service/main.go
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"sync"
	"time"
)

// User структура пользователя
type User struct {
	ID      int       `json:"id"`
	Name    string    `json:"name"`
	Email   string    `json:"email"`
	Created time.Time `json:"created"`
}

// UserService сервис для работы с пользователями
type UserService struct {
	users  []User
	mu     sync.RWMutex
	nextID int
}

func NewUserService() *UserService {
	return &UserService{
		users:  make([]User, 0),
		nextID: 1,
	}
}

// CreateUser создание нового пользователя
func (s *UserService) CreateUser(name, email string) User {
	s.mu.Lock()
	defer s.mu.Unlock()

	user := User{
		ID:      s.nextID,
		Name:    name,
		Email:   email,
		Created: time.Now(),
	}

	s.users = append(s.users, user)
	s.nextID++

	return user
}

// GetUser получение пользователя по ID
func (s *UserService) GetUser(id int) (User, bool) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	for _, user := range s.users {
		if user.ID == id {
			return user, true
		}
	}
	return User{}, false
}

// ListUsers получение всех пользователей
func (s *UserService) ListUsers() []User {
	s.mu.RLock()
	defer s.mu.RUnlock()

	result := make([]User, len(s.users))
	copy(result, s.users)
	return result
}

// HTTP handlers
var userService = NewUserService()

func createUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	name := r.URL.Query().Get("name")
	email := r.URL.Query().Get("email")

	if name == "" || email == "" {
		http.Error(w, "Name and email are required", http.StatusBadRequest)
		return
	}

	user := userService.CreateUser(name, email)

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func getUserHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	idStr := r.URL.Query().Get("id")
	id, _ := strconv.Atoi(idStr)

	user, found := userService.GetUser(id)
	if !found {
		http.Error(w, "User not found", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}

func listUsersHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	users := userService.ListUsers()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(users)
}

func healthHandler(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintf(w, "User Service is healthy")
}

func main() {
	http.HandleFunc("/users/create", createUserHandler)
	http.HandleFunc("/users/get", getUserHandler)
	http.HandleFunc("/users/list", listUsersHandler)
	http.HandleFunc("/health", healthHandler)

	fmt.Println("User Service запущен на :8082")
	http.ListenAndServe(":8082", nil)
}
