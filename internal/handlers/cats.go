package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"strconv"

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
