package router

import (
	"net/http"

	"notes-api/internal/handler"
)

func New(h *handler.NoteHandler) http.Handler {
	mux := http.NewServeMux()

	mux.HandleFunc("POST /notes", h.Create)
	mux.HandleFunc("GET /notes", h.List)
	mux.HandleFunc("GET /notes/{id}", h.Get)
	mux.HandleFunc("PUT /notes/{id}", h.Update)
	mux.HandleFunc("DELETE /notes/{id}", h.Delete)

	// ServeMux errors are plain text by default, we need JSON
	mux.HandleFunc("/notes", handler.MethodNotAllowed)
	mux.HandleFunc("/notes/{id}", handler.MethodNotAllowed)
	mux.HandleFunc("/", handler.NotFound)

	return mux
}
