package router

import (
	"go-test/internal/handler"
	"net/http"
)

func New(h * handler.TaskHandler) *http.ServeMux {
	mux := http.NewServeMux()

	mux.HandleFunc("GET /api/tasks", h.HandleGetAll)
	mux.HandleFunc("POST /api/tasks", h.HandleCreate)

	mux.HandleFunc("GET /api/tasks/{id}", h.HandleGetByID)
	mux.HandleFunc("PUT /api/tasks/{id}", h.HandleUpdate)
	mux.HandleFunc("DELETE /api/tasks/{id}", h.HandleDelete)

	return mux
}