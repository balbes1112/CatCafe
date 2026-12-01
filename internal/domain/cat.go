package domain

type Cat struct {
	ID          uint   `gorm:"primaryKey" json:"id"`
	Name        string `gorm:"not null" json:"name"`
	Age         int    `gorm:"not null" json:"age"`
	Breed       string `json:"breed"`
	Description string `json:"description"`
	PhotoURL    string `json:"photo_url"`
	Available   bool   `gorm:"not null" json:"available"`
}
