package handlers

import (
	"net/http"
	"strconv"
	"time"
	"inventory/internal/models"
	"inventory/internal/repo"
	"inventory/internal/views"
)

type ComputerHandler struct {
	repo *repo.ComputerRepo
}

func NewComputerHandler(repo *repo.ComputerRepo) *ComputerHandler {
	return &ComputerHandler{repo: repo}
}

func parsePtrStr(s string) *string {
	if s == "" { return nil }
	return &s
}

func parsePtrInt(s string) *int {
	if s == "" { return nil }
	v, err := strconv.Atoi(s)
	if err != nil { return nil }
	return &v
}

func parsePtrTime(s string) *time.Time {
	if s == "" { return nil }
	t, err := time.Parse("2006-01-02", s)
	if err != nil { return nil }
	return &t
}

func (h *ComputerHandler) ListHTML(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("q")
	computers, err := h.repo.List(r.Context(), search)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	role := GetRole(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.List(computers, role).Render(r.Context(), w)
}

func (h *ComputerHandler) SearchHTML(w http.ResponseWriter, r *http.Request) {
	search := r.URL.Query().Get("q")
	computers, err := h.repo.List(r.Context(), search)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	role := GetRole(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.ComputerTable(computers, role).Render(r.Context(), w)
}

func (h *ComputerHandler) NewForm(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.Form().Render(r.Context(), w)
}

func (h *ComputerHandler) Create(w http.ResponseWriter, r *http.Request) {
	r.ParseForm()
	comp := &models.Computer{
		InventoryNumber: r.FormValue("inventory_number"),
		Hostname:        r.FormValue("hostname"),
		Manufacturer:    parsePtrStr(r.FormValue("manufacturer")),
		Model:           parsePtrStr(r.FormValue("model")),
		CPU:             parsePtrStr(r.FormValue("cpu")),
		RAMGb:           parsePtrInt(r.FormValue("ram_gb")),
		StorageGb:       parsePtrInt(r.FormValue("storage_gb")),
		OS:              parsePtrStr(r.FormValue("os")),
		Status:          r.FormValue("status"),
		PurchaseDate:    parsePtrTime(r.FormValue("purchase_date")),
		WarrantyUntil:   parsePtrTime(r.FormValue("warranty_until")),
		Notes:           parsePtrStr(r.FormValue("notes")),
	}

	_, err := h.repo.Create(r.Context(), comp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	computers, _ := h.repo.List(r.Context(), "")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.ComputerTable(computers, "admin").Render(r.Context(), w)
}

func (h *ComputerHandler) EditForm(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)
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
	id, _ := strconv.Atoi(idStr)
	r.ParseForm()
	
	comp, err := h.repo.Get(r.Context(), id)
	if err != nil || comp == nil {
		http.Error(w, "Компьютер не найден", http.StatusNotFound)
		return
	}

	comp.InventoryNumber = r.FormValue("inventory_number")
	comp.Hostname = r.FormValue("hostname")
	comp.Manufacturer = parsePtrStr(r.FormValue("manufacturer"))
	comp.Model = parsePtrStr(r.FormValue("model"))
	comp.CPU = parsePtrStr(r.FormValue("cpu"))
	comp.RAMGb = parsePtrInt(r.FormValue("ram_gb"))
	comp.StorageGb = parsePtrInt(r.FormValue("storage_gb"))
	comp.OS = parsePtrStr(r.FormValue("os"))
	comp.Status = r.FormValue("status")
	comp.PurchaseDate = parsePtrTime(r.FormValue("purchase_date"))
	comp.WarrantyUntil = parsePtrTime(r.FormValue("warranty_until"))
	comp.Notes = parsePtrStr(r.FormValue("notes"))

	err = h.repo.Update(r.Context(), comp)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	computers, _ := h.repo.List(r.Context(), "")
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.ComputerTable(computers, "admin").Render(r.Context(), w)
}

func (h *ComputerHandler) Delete(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)
	err := h.repo.Delete(r.Context(), id)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.WriteHeader(http.StatusOK)
}

func (h *ComputerHandler) Details(w http.ResponseWriter, r *http.Request) {
	idStr := r.PathValue("id")
	id, _ := strconv.Atoi(idStr)
	comp, err := h.repo.Get(r.Context(), id)
	if err != nil || comp == nil {
		http.Error(w, "Компьютер не найден", http.StatusNotFound)
		return
	}
	role := GetRole(r.Context())
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	views.Details(comp, role).Render(r.Context(), w)
}