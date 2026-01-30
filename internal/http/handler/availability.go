package handler

import (
	"encoding/json"
	"github.com/go-chi/chi/v5"
	"hotelBook/internal/service"
	"net/http"
	"strconv"
	"time"
)

type AvailabilityHandler struct {
	service *service.AvailabilityService
}

func NewAvailabilityHandler(service *service.AvailabilityService) *AvailabilityHandler {
	return &AvailabilityHandler{service: service}
}

// ADMIN
func (h *AvailabilityHandler) Add(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	hotelID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid hotel id", http.StatusBadRequest)
		return
	}

	var req struct {
		From string `json:"from"`
		To   string `json:"to"`
	}

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, "bad request", http.StatusBadRequest)
		return
	}

	from, err1 := time.Parse("2006-01-02", req.From)
	to, err2 := time.Parse("2006-01-02", req.To)
	if err1 != nil || err2 != nil {
		http.Error(w, "invalid date format", http.StatusBadRequest)
		return
	}

	if err := h.service.Add(r.Context(), hotelID, from, to); err != nil {
		http.Error(w, err.Error(), http.StatusBadRequest)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

// CLIENT
func (h *AvailabilityHandler) List(w http.ResponseWriter, r *http.Request) {
	idStr := chi.URLParam(r, "id")
	hotelID, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		http.Error(w, "invalid hotel id", http.StatusBadRequest)
		return
	}

	res, err := h.service.ListByHotel(r.Context(), hotelID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(res)
}
