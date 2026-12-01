package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"time"

	"CatCafe/internal/domain"
	"CatCafe/internal/repository"

	"gorm.io/gorm"
)

type SessionHandler struct {
	Repo *repository.SessionRepository
}

func NewSessionHandler(repo *repository.SessionRepository) *SessionHandler {
	return &SessionHandler{Repo: repo}
}

func (h *SessionHandler) List(w http.ResponseWriter, r *http.Request) {
	sessions, err := h.Repo.List(r.Context())
	if err != nil {
		http.Error(w, "Ошибка получения сеансов", http.StatusInternalServerError)
		return
	}

	if sessions == nil {
		sessions = []domain.Session{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(sessions)
}

func (h *SessionHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}

	session, err := h.Repo.Get(r.Context(), uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Сеанс не найден", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Ошибка получения сеанса", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(session)
}

func (h *SessionHandler) Create(w http.ResponseWriter, r *http.Request) {
	var session domain.Session

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&session); err != nil {
		http.Error(w, "Некорректные данные", http.StatusBadRequest)
		return
	}

	session.ID = 0

	if session.StartsAt.IsZero() || !session.StartsAt.After(time.Now()) {
		http.Error(w, "Укажите будущую дату сеанса", http.StatusBadRequest)
		return
	}

	if session.DurationMinutes <= 0 {
		http.Error(w, "Некорректная продолжительность", http.StatusBadRequest)
		return
	}

	if session.Capacity <= 0 {
		http.Error(w, "Количество мест должно быть больше нуля", http.StatusBadRequest)
		return
	}

	if session.PriceRub < 0 {
		http.Error(w, "Стоимость не может быть отрицательной", http.StatusBadRequest)
		return
	}

	if err := h.Repo.Create(r.Context(), &session); err != nil {
		http.Error(w, "Ошибка создания сеанса", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", fmt.Sprintf("/sessions/%d", session.ID))
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(session)
}

func (h *SessionHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}

	session, err := h.Repo.Get(r.Context(), uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Сеанс не найден", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Ошибка получения сеанса", http.StatusInternalServerError)
		return
	}

	var input struct {
		StartsAt        *time.Time `json:"starts_at"`
		DurationMinutes *int       `json:"duration_minutes"`
		Capacity        *int       `json:"capacity"`
		PriceRub        *int       `json:"price_rub"`
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "Некорректные данные", http.StatusBadRequest)
		return
	}

	if input.StartsAt == nil && input.DurationMinutes == nil &&
		input.Capacity == nil && input.PriceRub == nil {
		http.Error(w, "Нет полей для изменения", http.StatusBadRequest)
		return
	}

	changes := make(map[string]interface{})

	if input.StartsAt != nil {
		if !input.StartsAt.After(time.Now()) {
			http.Error(w, "Дата должна быть в будущем", http.StatusBadRequest)
			return
		}
		changes["starts_at"] = *input.StartsAt
	}

	if input.DurationMinutes != nil {
		if *input.DurationMinutes <= 0 {
			http.Error(w, "Некорректная продолжительность", http.StatusBadRequest)
			return
		}
		changes["duration_minutes"] = *input.DurationMinutes
	}

	if input.Capacity != nil {
		if *input.Capacity <= 0 {
			http.Error(w, "Количество мест должно быть больше нуля", http.StatusBadRequest)
			return
		}
		changes["capacity"] = *input.Capacity
	}

	if input.PriceRub != nil {
		if *input.PriceRub < 0 {
			http.Error(w, "Стоимость не может быть отрицательной", http.StatusBadRequest)
			return
		}
		changes["price_rub"] = *input.PriceRub
	}

	err = h.Repo.Update(r.Context(), &session, changes)

	if errors.Is(err, repository.ErrCapacityTooSmall) {
		http.Error(w, "Вместимость меньше количества бронирований", http.StatusConflict)
		return
	}

	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Сеанс не найден", http.StatusNotFound)
		return
	}

	if err != nil {
		http.Error(w, "Ошибка обновления сеанса", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(session)
}

func (h *SessionHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}

	err = h.Repo.Delete(r.Context(), uint(id))
	if errors.Is(err, repository.ErrSessionHasBookings) ||
		errors.Is(err, gorm.ErrForeignKeyViolated) {
		http.Error(w, "Нельзя удалить сеанс с бронированиями", http.StatusConflict)
		return
	}
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Сеанс не найден", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Ошибка удаления сеанса", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
