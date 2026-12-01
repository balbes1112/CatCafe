package handlers

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"strconv"
	"strings"

	"CatCafe/internal/domain"
	"CatCafe/internal/repository"

	"gorm.io/gorm"
)

type CatHandler struct {
	Repo *repository.CatRepository
}

func NewCatHandler(repo *repository.CatRepository) *CatHandler {
	return &CatHandler{Repo: repo}
}

func (h *CatHandler) List(w http.ResponseWriter, r *http.Request) {
	cats, err := h.Repo.List(r.Context())
	if err != nil {
		http.Error(w, "Ошибка получения котов", http.StatusInternalServerError)
		return
	}

	if cats == nil {
		cats = []domain.Cat{}
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cats)
}

func (h *CatHandler) Get(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}

	cat, err := h.Repo.Get(r.Context(), uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Кот не найден", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Ошибка получения кота", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cat)
}

func (h *CatHandler) Create(w http.ResponseWriter, r *http.Request) {
	var cat domain.Cat

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&cat); err != nil {
		http.Error(w, "Некорректные данные", http.StatusBadRequest)
		return
	}

	cat.ID = 0
	cat.Name = strings.TrimSpace(cat.Name)

	if cat.Name == "" || cat.Age < 0 {
		http.Error(w, "Проверьте кличку и возраст кота", http.StatusBadRequest)
		return
	}

	if err := h.Repo.Create(r.Context(), &cat); err != nil {
		http.Error(w, "Ошибка добавления кота", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.Header().Set("Location", fmt.Sprintf("/cats/%d", cat.ID))
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(cat)
}

func (h *CatHandler) Update(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}

	cat, err := h.Repo.Get(r.Context(), uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Кот не найден", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Ошибка получения кота", http.StatusInternalServerError)
		return
	}

	var input struct {
		Name        *string `json:"name"`
		Age         *int    `json:"age"`
		Breed       *string `json:"breed"`
		Description *string `json:"description"`
		PhotoURL    *string `json:"photo_url"`
		Available   *bool   `json:"available"`
	}

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "Некорректные данные", http.StatusBadRequest)
		return
	}

	if input.Name == nil && input.Age == nil &&
		input.Breed == nil && input.Description == nil &&
		input.PhotoURL == nil && input.Available == nil {
		http.Error(w, "Нет полей для изменения", http.StatusBadRequest)
		return
	}

	if input.Name != nil {
		cat.Name = strings.TrimSpace(*input.Name)
		if cat.Name == "" {
			http.Error(w, "Кличка не может быть пустой", http.StatusBadRequest)
			return
		}
	}
	if input.Age != nil {
		if *input.Age < 0 {
			http.Error(w, "Возраст не может быть отрицательным", http.StatusBadRequest)
			return
		}
		cat.Age = *input.Age
	}
	if input.Breed != nil {
		cat.Breed = *input.Breed
	}
	if input.Description != nil {
		cat.Description = *input.Description
	}
	if input.PhotoURL != nil {
		cat.PhotoURL = *input.PhotoURL
	}
	if input.Available != nil {
		cat.Available = *input.Available
	}

	if err := h.Repo.Update(r.Context(), &cat); err != nil {
		http.Error(w, "Ошибка обновления кота", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(cat)
}

func (h *CatHandler) Delete(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseUint(r.PathValue("id"), 10, 64)
	if err != nil || id == 0 {
		http.Error(w, "Некорректный ID", http.StatusBadRequest)
		return
	}

	err = h.Repo.Delete(r.Context(), uint(id))
	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Кот не найден", http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, "Ошибка удаления кота", http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusNoContent)
}
