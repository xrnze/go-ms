package handlers

import (
	"database/sql"
	"encoding/json"
	"net/http"

	"masterslave/internal/models"
)

type DBRouter interface {
	Write() *sql.DB
	Read() *sql.DB
}

type Handler struct {
	Router DBRouter
}

func NewHandler(router DBRouter) *Handler {
	return &Handler{Router: router}
}

func (h *Handler) CreateItem(w http.ResponseWriter, r *http.Request) {
	var item models.Item
	if err := json.NewDecoder(r.Body).Decode(&item); err != nil {
		http.Error(w, "invalid request body: "+err.Error(), http.StatusBadRequest)
		return
	}

	created, err := models.Create(r.Context(), h.Router.Write(), &item)
	if err != nil {
		http.Error(w, "failed to create item: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(created)
}

func (h *Handler) ListItems(w http.ResponseWriter, r *http.Request) {
	items, err := models.List(r.Context(), h.Router.Read())
	if err != nil {
		http.Error(w, "failed to list items: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(items)
}

func (h *Handler) Health(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}
