package repositories

import (
	"studybuddy/internal/models"

	"gorm.io/gorm"
)

type JoinRequestRepository struct {
	db *gorm.DB
}

func NewJoinRequestRepository(db *gorm.DB) *JoinRequestRepository {
	return &JoinRequestRepository{db: db}
}

func (r *JoinRequestRepository) Create(req *models.JoinRequest) error {
	return r.db.Create(req).Error
}

func (r *JoinRequestRepository) FindByID(id uint) (*models.JoinRequest, error) {
	var req models.JoinRequest
	err := r.db.Preload("Session").Preload("User").First(&req, id).Error
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *JoinRequestRepository) FindBySessionAndUser(sessionID, userID uint) (*models.JoinRequest, error) {
	var req models.JoinRequest
	err := r.db.Where("session_id = ? AND user_id = ?", sessionID, userID).First(&req).Error
	if err != nil {
		return nil, err
	}
	return &req, nil
}

func (r *JoinRequestRepository) FindBySession(sessionID uint) ([]models.JoinRequest, error) {
	var requests []models.JoinRequest
	err := r.db.Preload("User").Where("session_id =?", sessionID).Order("created_at asc").Find(&requests).Error
	return requests, err
}

func (r *JoinRequestRepository) FindByUser(userID uint) ([]models.JoinRequest, error) {
	var requests []models.JoinRequest
	err := r.db.Preload("Session").Where("user_id = ?", userID).Order("created_at desc").Find(&requests).Error
	return requests, err
}

func (r *JoinRequestRepository) CountAccepted(sessionID uint) (int64, error) {
	var count int64
	err := r.db.Model(&models.JoinRequest{}).Where("session_id = ? AND status = ?", sessionID, "accepted").Count(&count).Error
	return count, err

}

func (r *JoinRequestRepository) Update(req *models.JoinRequest) error {
	return r.db.Save(req).Error
}

func (r *JoinRequestRepository) Delete(id uint) error {
	return r.db.Delete(&models.JoinRequest{}, id).Error
}
