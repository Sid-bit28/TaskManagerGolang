package handler

import (
	"encoding/json"
	"go-test/internal/model"
	"go-test/internal/store"
	"net/http"
	"strconv"
	"strings"
)

type TaskHandler struct {
	store store.Repository
}

func NewTaskHandler(store store.Repository) *TaskHandler {
	return &TaskHandler{store: store}
}

func writeJSON(w http.ResponseWriter, status int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)

	if data != nil {
		json.NewEncoder(w).Encode(data)
	}
}

func writeError(w http.ResponseWriter, status int, message string) {
	writeJSON(w, status, map[string]string{"error": message})
}

func extractID(w http.ResponseWriter, r *http.Request) (int, bool) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)

	if err != nil || id <= 0 {
		writeError(w, http.StatusBadRequest, "invalid task id: must be a positive number")
		return 0, false
	}

	return id, true
}

func (h *TaskHandler) HandleGetAll(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusMethodNotAllowed, "method not allowed")
		return
	}

	statusFilter := r.URL.Query().Get("status")

	if statusFilter != "" {
		s := model.Status(statusFilter)

		if !s.IsValid() {
			writeError(w, http.StatusBadRequest, "invalid status filter: must be TODO, IN_PROGRESS, or DONE")
			return
		}
	}

	tasks, err := h.store.GetAll(statusFilter)
	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
	}

	writeJSON(w, http.StatusOK, map[string]any{
		"data": tasks,
		"count": len(tasks),
	})
}

func (h *TaskHandler) HandleGetByID(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		writeError(w, http.StatusBadRequest, "method not allowed")
	}

	id, ok := extractID(w, r)

	if !ok {
		return
	}

	task, err := h.store.GetByID(id)

	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, err.Error())
		}else {
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	writeJSON(w, http.StatusOK, task)
} 

func (h *TaskHandler) HandleCreate(w http.ResponseWriter, r * http.Request) {
	if r.Method != http.MethodPost {
		writeError(w, http.StatusBadRequest, "method not found")
	}

	var req model.CreateTaskRequest

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		writeError(w, http.StatusBadRequest, "invalid JSON body: " + err.Error())
		return
	}

	task, err := h.store.Create(&req)

	if err != nil {
		writeError(w, http.StatusInternalServerError, err.Error())
		return
	}

	writeJSON(w, http.StatusCreated, task)
}

func (h *TaskHandler) HandleUpdate(w http.ResponseWriter, r * http.Request) {
	if r.Method != http.MethodPut {
		writeError(w, http.StatusBadRequest, "method not allowed")
		return
	}

	id, ok := extractID(w, r)

	if !ok {
		return
	}

	var req model.UpdateTaskRequest 

	err := json.NewDecoder(r.Body).Decode(&req)

	if err != nil {
		writeJSON(w, http.StatusInternalServerError, err.Error())
		return
	}

	task, err := h.store.Update(id, &req)

	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, err.Error())
		} else {
			writeError(w, http.StatusBadRequest, err.Error())
		}
		return
	}

	writeJSON(w, http.StatusOK, task)
}

func (h *TaskHandler) HandleDelete(w http.ResponseWriter, r * http.Request) {
	if r.Method != http.MethodDelete {
		writeError(w, http.StatusBadRequest, "method not allowed")
		return
	}

	id, ok := extractID(w, r)

	if !ok {
		return
	}

	err := h.store.Delete(id)

	if err != nil {
		if strings.Contains(err.Error(), "not found") {
			writeError(w, http.StatusNotFound, err.Error())
		}else {
			writeError(w, http.StatusInternalServerError, err.Error())
		}
		return
	}

	w.WriteHeader(http.StatusNoContent)
}