package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

	"CatCafe/internal/domain"
	"CatCafe/internal/middleware"
	"CatCafe/internal/repository"

	"gorm.io/gorm"
)

type BookingHandler struct {
	Repo *repository.BookingRepository
}

func NewBookingHandler(repo *repository.BookingRepository) *BookingHandler {
	return &BookingHandler{Repo: repo}
}

func (h *BookingHandler) Create(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r.Context())

	if user.Role != "client" {
		http.Error(w, "Бронирование доступно только клиентам", http.StatusForbidden)
		return
	}

	var input struct {
		SessionID uint `json:"session_id"`
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil || input.SessionID == 0 {
		http.Error(w, "Некорректные данные", http.StatusBadRequest)
		return
	}

	booking := domain.Booking{
		UserID:    user.ID,
		SessionID: input.SessionID,
	}

	err := h.Repo.Create(r.Context(), &booking)

	switch {
	case errors.Is(err, gorm.ErrRecordNotFound):
		http.Error(w, "Сеанс не найден", http.StatusNotFound)
		return

	case errors.Is(err, repository.ErrSessionFull):
		http.Error(w, "Нет свободных мест", http.StatusConflict)
		return

	case errors.Is(err, repository.ErrSessionStarted):
		http.Error(w, "Сеанс уже начался", http.StatusConflict)
		return

	case errors.Is(err, repository.ErrAlreadyBooked),
		errors.Is(err, gorm.ErrDuplicatedKey):
		http.Error(w, "Вы уже забронировали этот сеанс", http.StatusConflict)
		return

	case err != nil:
		http.Error(w, "Ошибка бронирования", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(booking)
}

func (h *BookingHandler) ListMy(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r.Context())

	bookings, err := h.Repo.ListByUser(r.Context(), user.ID)
	if err != nil {
		http.Error(w, "Ошибка получения бронирований", http.StatusInternalServerError)
		return
	}

	if bookings == nil {
		bookings = []domain.Booking{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookings)
}

func (h *BookingHandler) ListAll(w http.ResponseWriter, r *http.Request) {
	bookings, err := h.Repo.List(r.Context())
	if err != nil {
		http.Error(w, "Ошибка получения бронирований", http.StatusInternalServerError)
		return
	}

	if bookings == nil {
		bookings = []domain.Booking{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(bookings)
}

func (h *BookingHandler) Delete(w http.ResponseWriter, r *http.Request) {
	user, _ := middleware.UserFromContext(r.Context())

	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}

	err = h.Repo.Delete(r.Context(), uint(id), user.ID)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Бронирование не найдено", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "Ошибка отмены бронирования", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
