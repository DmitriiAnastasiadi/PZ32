package main

import (
	"encoding/json"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"
	"time"
)

// Task представляет задачу в системе
type Task struct {
	ID    int    `json:"id"`
	Title string `json:"title"`
	Done  bool   `json:"done"`
}

// HealthStatus отображает статус приложения
type HealthStatus struct {
	Status    string    `json:"status"`
	Timestamp time.Time `json:"timestamp"`
	Uptime    string    `json:"uptime"`
}

var startTime time.Time
var tasks = []Task{
	{ID: 1, Title: "Настроить Kubernetes", Done: false},
	{ID: 2, Title: "Создать Deployment", Done: false},
	{ID: 3, Title: "Применить манифесты", Done: false},
}

func init() {
	startTime = time.Now()
}

// handleHealth обрабатывает запрос /health
func handleHealth(w http.ResponseWriter, r *http.Request) {
	uptime := time.Since(startTime).String()
	status := HealthStatus{
		Status:    "healthy",
		Timestamp: time.Now(),
		Uptime:    uptime,
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(status)
	log.Printf("Health check: %v", status.Status)
}

// handleTasks обрабатывает запросы к /tasks
func handleTasks(w http.ResponseWriter, r *http.Request) {
	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusOK)
		json.NewEncoder(w).Encode(tasks)
		log.Printf("GET /tasks - returned %d tasks", len(tasks))

	case http.MethodPost:
		var task Task
		if err := json.NewDecoder(r.Body).Decode(&task); err != nil {
			w.WriteHeader(http.StatusBadRequest)
			json.NewEncoder(w).Encode(map[string]string{"error": "Invalid request"})
			return
		}
		task.ID = len(tasks) + 1
		tasks = append(tasks, task)
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(http.StatusCreated)
		json.NewEncoder(w).Encode(task)
		log.Printf("POST /tasks - created task: %s", task.Title)

	default:
		w.WriteHeader(http.StatusMethodNotAllowed)
	}
}

// handleTasksRouter маршрутизирует запросы /tasks и /tasks/{id}
func handleTasksRouter(w http.ResponseWriter, r *http.Request) {
	if r.URL.Path == "/tasks" {
		handleTasks(w, r)
	} else if strings.HasPrefix(r.URL.Path, "/tasks/") {
		handleTaskByID(w, r)
	} else {
		w.WriteHeader(http.StatusNotFound)
	}
}

// handleTaskByID обрабатывает запросы к /tasks/{id}
func handleTaskByID(w http.ResponseWriter, r *http.Request) {
	// Парсим ID из URL пути (например /tasks/1 -> 1)
	parts := strings.Split(strings.TrimPrefix(r.URL.Path, "/tasks/"), "/")
	if len(parts) == 0 || parts[0] == "" {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid ID"})
		return
	}

	idStr := parts[0]
	id, err := strconv.Atoi(idStr)
	if err != nil {
		w.WriteHeader(http.StatusBadRequest)
		json.NewEncoder(w).Encode(map[string]string{"error": "Invalid ID"})
		return
	}

	for _, task := range tasks {
		if task.ID == id {
			w.Header().Set("Content-Type", "application/json")
			w.WriteHeader(http.StatusOK)
			json.NewEncoder(w).Encode(task)
			log.Printf("GET /tasks/%d - found task", id)
			return
		}
	}

	w.WriteHeader(http.StatusNotFound)
	json.NewEncoder(w).Encode(map[string]string{"error": "Task not found"})
	log.Printf("GET /tasks/%d - task not found", id)
}

func main() {
	port := os.Getenv("TASKS_PORT")
	if port == "" {
		port = "8082"
	}

	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "info"
	}

	log.Printf("Tasks service starting on port %s (log level: %s)", port, logLevel)

	// Создаем кастомный mux для правильной маршрутизации
	mux := http.NewServeMux()
	mux.HandleFunc("/health", handleHealth)
	mux.HandleFunc("/tasks", handleTasksRouter)

	log.Printf("HTTP server listening on :%s", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server error: %v", err)
	}
}
