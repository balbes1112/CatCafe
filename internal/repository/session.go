package repository

import (
	"CatCafe/internal/domain"
	"context"
	"errors"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

const sessionColumns = `sessions.*,
    (sessions.capacity - (
        SELECT COUNT(*)
        FROM bookings
        WHERE bookings.session_id = sessions.id
    )) AS available_places`

var ErrCapacityTooSmall = errors.New("вместимость меньше количества бронирований")
var ErrSessionHasBookings = errors.New("сеанс имеет бронирования")

type SessionRepository struct {
	DB *gorm.DB
}

func NewSessionRepository(db *gorm.DB) *SessionRepository {
	return &SessionRepository{DB: db}
}

func (r *SessionRepository) List(ctx context.Context) ([]domain.Session, error) {
	var sessions []domain.Session

	err := r.DB.WithContext(ctx).
		Select(sessionColumns).
		Order("starts_at ASC").
		Find(&sessions).Error

	return sessions, err
}

func (r *SessionRepository) Get(ctx context.Context, id uint) (domain.Session, error) {
	var session domain.Session

	err := r.DB.WithContext(ctx).
		Select(sessionColumns).
		First(&session, id).Error

	return session, err
}

func (r *SessionRepository) Create(ctx context.Context, session *domain.Session) error {
	err := r.DB.WithContext(ctx).Create(session).Error
	if err != nil {
		return err
	}

	session.AvailablePlaces = int64(session.Capacity)

	return nil
}

func (r *SessionRepository) Update(ctx context.Context, session *domain.Session, changes map[string]interface{}) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var current domain.Session

		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&current, session.ID).Error

		if err != nil {
			return err
		}

		var count int64

		err = tx.Model(&domain.Booking{}).
			Where("session_id = ?", session.ID).
			Count(&count).Error

		if err != nil {
			return err
		}

		if capacity, ok := changes["capacity"].(int); ok {
			if int64(capacity) < count {
				return ErrCapacityTooSmall
			}
		}

		if err := tx.Model(&current).Updates(changes).Error; err != nil {
			return err
		}

		return tx.Select(sessionColumns).
			First(session, current.ID).Error
	})
}

func (r *SessionRepository) Delete(ctx context.Context, id uint) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var session domain.Session

		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&session, id).Error

		if err != nil {
			return err
		}

		var count int64

		err = tx.Model(&domain.Booking{}).
			Where("session_id = ?", id).
			Count(&count).Error

		if err != nil {
			return err
		}

		if count > 0 {
			return ErrSessionHasBookings
		}

		return tx.Delete(&session).Error
	})
}
