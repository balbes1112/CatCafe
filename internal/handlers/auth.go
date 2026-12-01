package handlers

import (
	"CatCafe/internal/middleware"
	"encoding/json"
	"errors"
	"net/http"
	"strings"

	"CatCafe/internal/auth"
	"CatCafe/internal/domain"
	"CatCafe/internal/repository"

	"golang.org/x/crypto/bcrypt"
	"gorm.io/gorm"
)

type AuthHandler struct {
	Repo      *repository.UserRepository
	JWTSecret []byte
}

type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

func NewAuthHandler(repo *repository.UserRepository, secret []byte) *AuthHandler {
	return &AuthHandler{
		Repo:      repo,
		JWTSecret: secret,
	}
}

func (h *AuthHandler) Register(w http.ResponseWriter, r *http.Request) {
	var input Credentials

	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "Некорректные данные", http.StatusBadRequest)
		return
	}

	input.Username = strings.TrimSpace(input.Username)

	if len(input.Username) < 3 || len(input.Username) > 32 {
		http.Error(w, "Логин должен содержать от 3 до 32 символов", http.StatusBadRequest)
		return
	}

	if len(input.Password) < 8 || len([]byte(input.Password)) > 72 {
		http.Error(w, "Пароль должен содержать от 8 до 72 байт", http.StatusBadRequest)
		return
	}

	hash, err := bcrypt.GenerateFromPassword(
		[]byte(input.Password),
		bcrypt.DefaultCost,
	)
	if err != nil {
		http.Error(w, "Ошибка обработки пароля", http.StatusInternalServerError)
		return
	}

	user := domain.User{
		Username:     input.Username,
		PasswordHash: string(hash),
		Role:         "client",
	}

	err = h.Repo.Create(r.Context(), &user)
	if errors.Is(err, gorm.ErrDuplicatedKey) {
		http.Error(w, "Такой логин уже существует", http.StatusConflict)
		return
	}
	if err != nil {
		http.Error(w, "Ошибка регистрации", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(user)
}

func (h *AuthHandler) Login(w http.ResponseWriter, r *http.Request) {
	var input Credentials

	r.Body = http.MaxBytesReader(w, r.Body, 1024*1024)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()

	if err := decoder.Decode(&input); err != nil {
		http.Error(w, "Некорректные данные", http.StatusBadRequest)
		return
	}

	user, err := h.Repo.GetByUsername(
		r.Context(),
		strings.TrimSpace(input.Username),
	)

	if errors.Is(err, gorm.ErrRecordNotFound) {
		http.Error(w, "Неверный логин или пароль", http.StatusUnauthorized)
		return
	}
	if err != nil {
		http.Error(w, "Ошибка авторизации", http.StatusInternalServerError)
		return
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(input.Password),
	)
	if err != nil {
		http.Error(w, "Неверный логин или пароль", http.StatusUnauthorized)
		return
	}

	token, err := auth.GenerateToken(user.ID, h.JWTSecret)
	if err != nil {
		http.Error(w, "Ошибка создания токена", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(map[string]interface{}{
		"token": token,
		"user":  user,
	})
}

func (h *AuthHandler) Me(w http.ResponseWriter, r *http.Request) {
	user, ok := middleware.UserFromContext(r.Context())
	if !ok {
		http.Error(w, "Необходима авторизация", http.StatusUnauthorized)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(user)
}
