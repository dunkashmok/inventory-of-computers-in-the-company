package handlers

import (
	"net/http"

	"inventory/internal/repo"
	"inventory/internal/views"
)

type ComputerHandler struct {
	repo *repo.ComputerRepo
}

func NewComputerHandler(repo *repo.ComputerRepo) *ComputerHandler {
	return &ComputerHandler{repo: repo}
}

func (h *ComputerHandler) ListHTML(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("q")
	computers, err := h.repo.List(r.Context(), search)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.List(computers).Render(r.Context(), w)
}

func (h *ComputerHandler) SearchHTML(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("q")
	computers, err := h.repo.List(r.Context(), search)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.ComputerTable(computers).Render(r.Context(), w)
}