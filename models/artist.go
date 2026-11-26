package models

type Artist struct {
	ID int `gorm:"primaryKey" json:"artist_id"`
	Name string `gorm:"not null" json:"artist_name"`
	Genre string `gorm:"not null" json:"artist_genre"`
}