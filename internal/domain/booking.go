package domain

import "time"

type Booking struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_user_session" json:"user_id"`
	SessionID uint      `gorm:"not null;uniqueIndex:idx_user_session" json:"session_id"`
	CreatedAt time.Time `json:"created_at"`

	User    User    `gorm:"foreignKey:UserID" json:"-"`
	Session Session `gorm:"foreignKey:SessionID" json:"-"`
}
