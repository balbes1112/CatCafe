package middleware

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"CatCafe/internal/auth"
	"CatCafe/internal/domain"
	"CatCafe/internal/repository"

	"gorm.io/gorm"
)

type AuthMiddleware struct {
	Repo      *repository.UserRepository
	JWTSecret []byte
}

type contextKey string

const userKey contextKey = "user"

func NewAuthMiddleware(repo *repository.UserRepository, secret []byte) *AuthMiddleware {
	return &AuthMiddleware{
		Repo:      repo,
		JWTSecret: secret,
	}
}

func UserFromContext(ctx context.Context) (domain.User, bool) {
	user, ok := ctx.Value(userKey).(domain.User)
	return user, ok
}

func (m *AuthMiddleware) RequireUser(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		header := strings.Fields(r.Header.Get("Authorization"))

		if len(header) != 2 || !strings.EqualFold(header[0], "Bearer") {
			http.Error(w, "Необходима авторизация", http.StatusUnauthorized)
			return
		}

		userID, err := auth.ParseToken(header[1], m.JWTSecret)
		if err != nil {
			http.Error(w, "Недействительный токен", http.StatusUnauthorized)
			return
		}

		user, err := m.Repo.GetByID(r.Context(), userID)
		if errors.Is(err, gorm.ErrRecordNotFound) {
			http.Error(w, "Пользователь не найден", http.StatusUnauthorized)
			return
		}
		if err != nil {
			http.Error(w, "Ошибка получения пользователя", http.StatusInternalServerError)
			return
		}

		ctx := context.WithValue(r.Context(), userKey, user)
		next(w, r.WithContext(ctx))
	}
}

func (m *AuthMiddleware) RequireAdmin(next http.HandlerFunc) http.HandlerFunc {
	return m.RequireUser(func(w http.ResponseWriter, r *http.Request) {
		user, ok := UserFromContext(r.Context())

		if !ok || user.Role != "admin" {
			http.Error(w, "Доступ запрещён", http.StatusForbidden)
			return
		}

		next(w, r)
	})
}
