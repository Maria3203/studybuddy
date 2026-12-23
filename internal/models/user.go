package models

import "time"

type User struct {
	ID           uint      `gorm:"primaryKey" json:"id"`
	Name         string    `gorm:"size:100;not nul" json:"name"`
	Email        string    `gorm:"size:150;uniqueIndex;not null" json:"email"`
	PasswordHash string    `gorm:"size:255;not null" json:"-"`
	Role         string    `gorm:"size:20;default:'member';not null" json:"role"`
	Bio          string    `gorm:"type:text" json:"bio"`
	AvatarURL    string    `gorm:"size:255" json:"avatar_url"`
	IsPublic     bool      `gorm:"default:true;not null" json:"is_public"`
	CreatedAt    time.Time `json:"created-at"`
	UpdatedAt    time.Time `json:"updated_at"`
}
