
package main

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strconv"
	"strings"
	"sync"
)

type Task struct {
	ID     int    `json:"id"`
	Title  string `json:"title"`
	Status string `json:"status"`
}

var (
	tasks  = make(map[int]Task)
	nextID = 1
	mu     sync.Mutex
)

func main() {
	http.HandleFunc("/tasks", tasksHandler)
	http.HandleFunc("/tasks/", taskHandler)

	fmt.Println("Server running on port 8080")
	http.ListenAndServe(":8080", nil)
}

func tasksHandler(w http.ResponseWriter, r *http.Request) {
	switch r.Method {

	case http.MethodPost:
		var input struct {
			Title string `json:"title"`
		}

		err := json.NewDecoder(r.Body).Decode(&input)
		if err != nil {
			http.Error(w, "Invalid JSON", http.StatusBadRequest)
			return
		}

		if strings.TrimSpace(input.Title) == "" {
			http.Error(w, "Task title is required", http.StatusBadRequest)
			return
		}

		mu.Lock()
		task := Task{
			ID:     nextID,
			Title:  strings.TrimSpace(input.Title),
			Status: "pending",
		}
		tasks[nextID] = task
		nextID++
		mu.Unlock()

		sendJSON(w, http.StatusCreated, task)

	case http.MethodGet:
		mu.Lock()
		result := make([]Task, 0, len(tasks))
		for _, task := range tasks {
			result = append(result, task)
		}
		mu.Unlock()

		sendJSON(w, http.StatusOK, result)

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func taskHandler(w http.ResponseWriter, r *http.Request) {
	path := strings.TrimPrefix(r.URL.Path, "/tasks/")

	parts := strings.Split(path, "/")

	id, err := strconv.Atoi(parts[0])
	if err != nil || id <= 0 {
		http.Error(w, "Invalid task ID", http.StatusBadRequest)
		return
	}

	if len(parts) == 2 && parts[1] == "status" {
		if r.Method != http.MethodPatch {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}

		updateStatus(w, r, id)
		return
	}

	if len(parts) != 1 {
		http.Error(w, "Not found", http.StatusNotFound)
		return
	}

	switch r.Method {

	case http.MethodDelete:
		mu.Lock()
		_, exists := tasks[id]

		if exists {
			delete(tasks, id)
		}
		mu.Unlock()

		if !exists {
			http.Error(w, "Task not found", http.StatusNotFound)
			return
		}

		sendJSON(w, http.StatusOK, map[string]string{
			"message": "Task deleted successfully",
		})

	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func updateStatus(w http.ResponseWriter, r *http.Request, id int) {
	var input struct {
		Status string `json:"status"`
	}

	err := json.NewDecoder(r.Body).Decode(&input)
	if err != nil {
		http.Error(w, "Invalid JSON", http.StatusBadRequest)
		return
	}

	if input.Status != "pending" &&
		input.Status != "in_progress" &&
		input.Status != "completed" {
		http.Error(w, "Invalid task status", http.StatusBadRequest)
		return
	}

	mu.Lock()
	task, exists := tasks[id]

	if exists {
		task.Status = input.Status
		tasks[id] = task
	}
	mu.Unlock()

	if !exists {
		http.Error(w, "Task not found", http.StatusNotFound)
		return
	}

	sendJSON(w, http.StatusOK, task)
}

func sendJSON(w http.ResponseWriter, status int, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	json.NewEncoder(w).Encode(data)
}
