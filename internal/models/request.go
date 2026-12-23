package models

import "time"

type JoinRequest struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	SessionID uint      `gorm:"not null;uniqueIndex:idx_session_user" json:"session_id"`
	UserID    uint      `gorm:"not null;uniqueIndex:idx_session_user" json:"user_id"`
	Status    string    `gorm:"size:20;default:'pending';not null" json:"status"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

	Session StudySession `gorm:"foreignKey:SessionID" json:"session,omitempty"`
	User    User         `gorm:"foreignKey:UserID" json:"user,omitempty"`
}
