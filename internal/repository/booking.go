package repository

import (
	"context"
	"errors"
	"time"

	"CatCafe/internal/domain"

	"gorm.io/gorm"
	"gorm.io/gorm/clause"
)

var (
	ErrSessionFull    = errors.New("нет свободных мест")
	ErrSessionStarted = errors.New("сеанс уже начался")
	ErrAlreadyBooked  = errors.New("сеанс уже забронирован")
)

type BookingRepository struct {
	DB *gorm.DB
}

func NewBookingRepository(db *gorm.DB) *BookingRepository {
	return &BookingRepository{DB: db}
}

func (r *BookingRepository) Create(ctx context.Context, booking *domain.Booking) error {
	return r.DB.WithContext(ctx).Transaction(func(tx *gorm.DB) error {
		var session domain.Session

		err := tx.Clauses(clause.Locking{Strength: "UPDATE"}).
			First(&session, booking.SessionID).Error

		if err != nil {
			return err
		}

		if !session.StartsAt.After(time.Now()) {
			return ErrSessionStarted
		}

		var existing int64

		err = tx.Model(&domain.Booking{}).
			Where("user_id = ? AND session_id = ?",
				booking.UserID, booking.SessionID).
			Count(&existing).Error

		if err != nil {
			return err
		}

		if existing > 0 {
			return ErrAlreadyBooked
		}

		var count int64

		err = tx.Model(&domain.Booking{}).
			Where("session_id = ?", booking.SessionID).
			Count(&count).Error

		if err != nil {
			return err
		}

		if count >= int64(session.Capacity) {
			return ErrSessionFull
		}

		return tx.Create(booking).Error
	})
}

func (r *BookingRepository) ListByUser(ctx context.Context, userID uint) ([]domain.Booking, error) {
	var bookings []domain.Booking

	err := r.DB.WithContext(ctx).
		Where("user_id = ?", userID).
		Order("created_at DESC").
		Find(&bookings).Error

	return bookings, err
}

func (r *BookingRepository) List(ctx context.Context) ([]domain.Booking, error) {
	var bookings []domain.Booking

	err := r.DB.WithContext(ctx).
		Preload("User").
		Preload("Session").
		Order("created_at DESC").
		Find(&bookings).Error

	return bookings, err
}

func (r *BookingRepository) Delete(ctx context.Context, id uint, userID uint) error {
	result := r.DB.WithContext(ctx).
		Where("id = ? AND user_id = ?", id, userID).
		Delete(&domain.Booking{})

	if result.Error != nil {
		return result.Error
	}

	if result.RowsAffected == 0 {
		return gorm.ErrRecordNotFound
	}

	return nil
}
