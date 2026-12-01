package domain

import "time"

type Session struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	StartsAt        time.Time `gorm:"not null" json:"starts_at"`
	DurationMinutes int       `gorm:"not null" json:"duration_minutes"`
	Capacity        int       `gorm:"not null" json:"capacity"`
	PriceRub        int       `gorm:"not null" json:"price_rub"`
	AvailablePlaces int64     `gorm:"->;-:migration" json:"available_places"`
}
