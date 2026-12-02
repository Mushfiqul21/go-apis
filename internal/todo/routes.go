package todo

import "net/http"

func (h *Handler) RegisterRoutes(mux *http.ServeMux) {
	mux.HandleFunc("GET /todos", h.Index)
	mux.HandleFunc("POST /todos", h.Store)
	mux.HandleFunc("GET /todos/{id}", h.Show)
	mux.HandleFunc("PUT /todos/{id}", h.Update)
	mux.HandleFunc("DELETE /todos/{id}", h.Destroy)
}