package models

import "time"

type StudySession struct {
	ID              uint      `gorm:"primaryKey" json:"id"`
	CreatorID       uint      `gorm:"not null" json:"creator_id"`
	Title           string    `gorm:"size:150;not null" json:"title"`
	Subject         string    `gorm:"size:100;not null" json:"subject"`
	Description     string    `gorm:"type:text" json:"description"`
	StartTime       time.Time `gorm:"not null" json:"start_time"`
	EndTime         time.Time `gorm:"not null" json:"end_time"`
	MaxParticipants int       `gorm:"not null;default:5" json:"max_participants"`
	Level           string    `gorm:"size:20;not null" json:"level"`
	Mode            string    `gorm:"size:20;not null" json:"mode"`
	CreatedAt       time.Time `json:"created_at"`
	UpdatedAt       time.Time `json:"updated_at"`

	Creator User `gorm:"foreignKey:CreatorID" json:"creator,omitempty"`
}
