package sample

import "time"

type Todo struct {
	Id        string    `gorm:"type:char(36);primaryKey" json:"id"`
	Title     string    `gorm:"size:256;not null" json:"title"`
	Completed bool      `gorm:"not null;default:false" json:"completed"`
	CreatedAt time.Time `gorm:"autoCreateTime" json:"createdAt"`
	UpdatedAt time.Time `gorm:"autoUpdateTime" json:"updatedAt"`
}
