package handler

import (
	"encoding/json"
	"net/http"

	"hotelBook/internal/http/middleware"
	"hotelBook/internal/service"
)

type MeHandler struct {
	booking *service.BookingService
}

func NewMeHandler(booking *service.BookingService) *MeHandler {
	return &MeHandler{booking: booking}
}

func (h *MeHandler) Bookings(w http.ResponseWriter, r *http.Request) {
	userID, ok := middleware.UserIDFromContext(r.Context())
	if !ok {
		http.Error(w, "unauthorized", http.StatusUnauthorized)
		return
	}

	res, err := h.booking.GetUserBookings(r.Context(), userID)
	if err != nil {
		http.Error(w, "internal error", http.StatusInternalServerError)
		return
	}

	json.NewEncoder(w).Encode(res)
}
