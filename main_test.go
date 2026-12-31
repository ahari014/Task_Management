
package main

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
)

func resetTasks() {
	mu.Lock()
	defer mu.Unlock()

	tasks = make(map[int]Task)
	nextID = 1
}

func TestCreateTask(t *testing.T) {
	resetTasks()

	body := []byte(`{"title":"Learn Golang"}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	tasksHandler(rec, req)

	if rec.Code != http.StatusCreated {
		t.Errorf("Expected 201, got %d", rec.Code)
	}
}

func TestCreateTaskWithoutTitle(t *testing.T) {
	resetTasks()

	body := []byte(`{"title":""}`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	tasksHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", rec.Code)
	}
}

func TestCreateTaskWithInvalidJSON(t *testing.T) {
	resetTasks()

	body := []byte(`invalid json`)
	req := httptest.NewRequest(http.MethodPost, "/tasks", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	tasksHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", rec.Code)
	}
}

func TestGetTasks(t *testing.T) {
	resetTasks()

	tasks[1] = Task{ID: 1, Title: "Test Task", Status: "pending"}

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	rec := httptest.NewRecorder()

	tasksHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}
}

func TestGetEmptyTasks(t *testing.T) {
	resetTasks()

	req := httptest.NewRequest(http.MethodGet, "/tasks", nil)
	rec := httptest.NewRecorder()

	tasksHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}

	var result []Task
	err := json.Unmarshal(rec.Body.Bytes(), &result)

	if err != nil || len(result) != 0 {
		t.Error("Expected an empty task array")
	}
}

func TestUpdateTaskStatus(t *testing.T) {
	resetTasks()

	tasks[1] = Task{ID: 1, Title: "Test Task", Status: "pending"}

	body := []byte(`{"status":"completed"}`)
	req := httptest.NewRequest(http.MethodPatch, "/tasks/1/status", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	taskHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}
}

func TestInvalidTaskStatus(t *testing.T) {
	resetTasks()

	tasks[1] = Task{ID: 1, Title: "Test Task", Status: "pending"}

	body := []byte(`{"status":"invalid"}`)
	req := httptest.NewRequest(http.MethodPatch, "/tasks/1/status", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	taskHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", rec.Code)
	}
}

func TestUpdateNonExistingTask(t *testing.T) {
	resetTasks()

	body := []byte(`{"status":"completed"}`)
	req := httptest.NewRequest(http.MethodPatch, "/tasks/99/status", bytes.NewBuffer(body))
	rec := httptest.NewRecorder()

	taskHandler(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("Expected 404, got %d", rec.Code)
	}
}

func TestInvalidTaskID(t *testing.T) {
	resetTasks()

	req := httptest.NewRequest(http.MethodDelete, "/tasks/abc", nil)
	rec := httptest.NewRecorder()

	taskHandler(rec, req)

	if rec.Code != http.StatusBadRequest {
		t.Errorf("Expected 400, got %d", rec.Code)
	}
}

func TestDeleteTask(t *testing.T) {
	resetTasks()

	tasks[1] = Task{ID: 1, Title: "Test Task", Status: "pending"}

	req := httptest.NewRequest(http.MethodDelete, "/tasks/1", nil)
	rec := httptest.NewRecorder()

	taskHandler(rec, req)

	if rec.Code != http.StatusOK {
		t.Errorf("Expected 200, got %d", rec.Code)
	}
}

func TestDeleteNonExistingTask(t *testing.T) {
	resetTasks()

	req := httptest.NewRequest(http.MethodDelete, "/tasks/99", nil)
	rec := httptest.NewRecorder()

	taskHandler(rec, req)

	if rec.Code != http.StatusNotFound {
		t.Errorf("Expected 404, got %d", rec.Code)
	}
}

func TestUnsupportedMethod(t *testing.T) {
	resetTasks()

	req := httptest.NewRequest(http.MethodPut, "/tasks", nil)
	rec := httptest.NewRecorder()

	tasksHandler(rec, req)

	if rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("Expected 405, got %d", rec.Code)
	}
}
