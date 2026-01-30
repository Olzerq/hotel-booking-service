package handler

import (
	"encoding/json"
	"hotelBook/internal/service"
	"net/http"
	"time"

	"hotelBook/internal/http/middleware"
)

type BookingHandler struct {
	service *service.BookingService
}

func NewBookingHandler(service *service.BookingService) *BookingHandler {
	return &BookingHandler{service: service}
}

func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	var req struct {
		HotelID int64  `json:"hotel_id"`
		From    string `json:"from"`
		To      string `json:"to"`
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

	err := h.service.Create(
		r.Context(),
		userID,
		req.HotelID,
		from,
		to,
	)

	if err != nil {
		if err == service.ErrBookingConflict {
			http.Error(w, err.Error(), http.StatusConflict)
			return
		}
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
}
