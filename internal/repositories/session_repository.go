package repositories

import (
	"studybuddy/internal/models"

	"gorm.io/gorm"
)

type SessionRepository struct {
	db *gorm.DB
}

func NewSessionRepository(db *gorm.DB) *SessionRepository {
	return &SessionRepository{db: db}
}

func (r *SessionRepository) Create(session *models.StudySession) error {
	return r.db.Create(session).Error
}

func (r *SessionRepository) FindAll(subject string) ([]models.StudySession, error) {
	var sessions []models.StudySession
	query := r.db.Preload("Creator").Order("start_time asc")

	if subject != "" {
		query = query.Where("LOWER(subject) LIKE LOWER(?)", "%"+subject+"%")
	}

	err := query.Find(&sessions).Error
	return sessions, err
}

func (r *SessionRepository) FindByID(id uint) (*models.StudySession, error) {
	var session models.StudySession
	err := r.db.Preload("Creator").First(&session, id).Error
	if err != nil {
		return nil, err
	}
	return &session, nil
}

func (r *SessionRepository) Update(session *models.StudySession) error {
	return r.db.Save(session).Error
}

func (r *SessionRepository) Delete(id uint) error {
	return r.db.Delete(&models.StudySession{}, id).Error
}
