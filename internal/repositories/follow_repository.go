package repositories

import (
	"studybuddy/internal/models"

	"gorm.io/gorm"
)

type FollowRepository struct {
	db *gorm.DB
}

func NewFollowRepository(db *gorm.DB) *FollowRepository {
	return &FollowRepository{db: db}
}

func (r *FollowRepository) Create(follow *models.Follow) error {
	return r.db.Create(follow).Error
}

func (r *FollowRepository) FindByUsers(followerID, followingID uint) (*models.Follow, error) {
	var follow models.Follow
	err := r.db.Where("follower_id = ? AND following_id = ?", followerID, followingID).First(&follow).Error
	if err != nil {
		return nil, err
	}
	return &follow, nil
}

func (r *FollowRepository) FindByID(id uint) (*models.Follow, error) {
	var follow models.Follow
	err := r.db.First(&follow, id).Error
	if err != nil {
		return nil, err
	}
	return &follow, nil
}

func (r *FollowRepository) UpdateStatus(follow *models.Follow) error {
	return r.db.Save(follow).Error
}

func (r *FollowRepository) Delete(id uint) error {
	return r.db.Delete(&models.Follow{}, id).Error
}

func (r *FollowRepository) FindPendingForUser(userID uint) ([]models.Follow, error) {
	var follows []models.Follow
	err := r.db.Preload("Follower").Where("following_id = ? AND status = ?", userID, "pending").Find(&follows).Error
	return follows, err
}
