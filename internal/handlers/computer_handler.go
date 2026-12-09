package handlers

import (
	"net/http"

	"inventory/internal/repo"
	"inventory/internal/views"
	"inventory/internal/models"
	"strconv"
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

func (h *ComputerHandler) NewForm(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.Form().Render(r.Context(), w)
}

func (h *ComputerHandler) Create(w http.ResponseWriter, r *http.Request) {
	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	comp := &models.Computer{
		InventoryNumber: r.FormValue("inventory_number"),
		Hostname:        r.FormValue("hostname"),
		Status:          r.FormValue("status"),
	}

	_, err := h.repo.Create(r.Context(), comp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	computers, err := h.repo.List(r.Context(), "")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.ComputerTable(computers).Render(r.Context(), w)
}

func (h *ComputerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	err = h.repo.Delete(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusOK)
}

func (h *ComputerHandler) EditForm(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	comp, err := h.repo.Get(r.Context(), id)
	if err != nil || comp == nil {
		http.Error(w, "Компьютер не найден", http.StatusNotFound)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.EditForm(comp).Render(r.Context(), w)
}

func (h *ComputerHandler) Update(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		http.Error(w, "Неверный ID", http.StatusBadRequest)
		return
	}

	if err := r.ParseForm(); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	comp := &models.Computer{
		ID:              id,
		InventoryNumber: r.FormValue("inventory_number"),
		Hostname:        r.FormValue("hostname"),
		Status:          r.FormValue("status"),
	}

	err = h.repo.Update(r.Context(), comp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	computers, err := h.repo.List(r.Context(), "")
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.ComputerTable(computers).Render(r.Context(), w)
}