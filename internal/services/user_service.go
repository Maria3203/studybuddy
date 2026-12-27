package services

import (
	"errors"
	"studybuddy/internal/models"
	"studybuddy/internal/repositories"

	"gorm.io/gorm"
)

type UserService struct {
	userRepo   *repositories.UserRepository
	followRepo *repositories.FollowRepository
}

func NewUserService(userRepo *repositories.UserRepository, followRepo *repositories.FollowRepository) *UserService {
	return &UserService{
		userRepo:   userRepo,
		followRepo: followRepo,
	}
}

type ProfileResponse struct {
	ID         uint   `json:"id"`
	Name       string `json:"name"`
	Email      string `json:"email,omitempty"`
	Bio        string `json:"bio,omitempty"`
	AvatarURL  string `json:"avatar_url,omitempty"`
	IsPublic   bool   `json:"is_public"`
	IsLimited  bool   `json:"is_limited"` //true daca profilul e privat si vizitatorul nu are acces
	FollowInfo string `json:"follow_status,omitempty"`
}

func (s *UserService) GetProfile(targetUserID, viewerID uint, viewerRole string) (*ProfileResponse, error) {
	target, err := s.userRepo.FindByID(targetUserID)
	if err != nil {
		return nil, errors.New("utilizatorul nu a fost gasit")
	}
	canViewFull := target.IsPublic || target.ID == viewerID || viewerRole == "admin"
	followStatus := ""

	if !canViewFull && viewerID != 0 {
		follow, err := s.followRepo.FindByUsers(viewerID, target.ID)
		if err == nil {
			followStatus = follow.Status
			if follow.Status == "accepted" {
				canViewFull = true
			}
		}
	}

	if !canViewFull {
		return &ProfileResponse{
			ID:         target.ID,
			Name:       target.Name,
			IsPublic:   target.IsPublic,
			IsLimited:  true,
			FollowInfo: followStatus,
		}, nil
	}

	return &ProfileResponse{
		ID:         target.ID,
		Name:       target.Name,
		Email:      target.Email,
		Bio:        target.Bio,
		AvatarURL:  target.AvatarURL,
		IsPublic:   target.IsPublic,
		IsLimited:  false,
		FollowInfo: followStatus,
	}, nil
}

func (s *UserService) UpdateProfile(userID uint, name, bio, avatarURL string, isPublic *bool) (*models.User, error) {
	user, err := s.userRepo.FindByID(userID)
	if err != nil {
		return nil, errors.New("utilizatorul nu a fost gasit")
	}

	if name != "" {
		user.Name = name
	}
	user.Bio = bio
	user.AvatarURL = avatarURL
	if isPublic != nil {
		user.IsPublic = *isPublic
	}

	if err := s.userRepo.Update(user); err != nil {
		return nil, err
	}
	return user, nil
}

func (s *UserService) SendFollowRequest(followerID, followingID uint) (*models.Follow, error) {
	if followerID == followingID {
		return nil, errors.New("nu iti poti trimite cerere de urmarire tie insuti!")
	}

	target, err := s.userRepo.FindByID(followingID)
	if err != nil {
		return nil, errors.New("utilizatorul nu a fost gasit")
	}

	existing, err := s.followRepo.FindByUsers(followerID, followingID)
	if err == nil && existing != nil {
		return nil, errors.New("ai trimis deja o cerere de urmărire acestui utilizator")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	// Dacă profilul e public, urmărirea se acceptă automat; dacă e privat, rămâne pending
	status := "pending"
	if target.IsPublic {
		status = "accepted"
	}

	follow := &models.Follow{
		FollowerID:  followerID,
		FollowingID: followingID,
		Status:      status,
	}

	if err := s.followRepo.Create(follow); err != nil {
		return nil, err
	}
	return follow, nil
}

func (s *UserService) RespondFollowRequest(followID, currentUserID uint, action string) (*models.Follow, error) {
	follow, err := s.followRepo.FindByID(followID)
	if err != nil {
		return nil, errors.New("cererea de urmarire nu a fost gasita")
	}

	if follow.FollowingID != currentUserID {
		return nil, errors.New("nu ai permisiune sa raspunzi la aceasta cerere")
	}

	if action == "accept" {
		follow.Status = "accepted"
		if err := s.followRepo.UpdateStatus(follow); err != nil {
			return nil, err
		}
		return follow, nil
	} else if action == "reject" {
		if err := s.followRepo.Delete(follow.ID); err != nil {
			return nil, err
		}
		return nil, nil
	}

	return nil, errors.New("actiune invalida; foloseste 'accept' sau 'reject'")
}

func (s *UserService) GetPendingRequests(userID uint) ([]models.Follow, error) {
	return s.followRepo.FindPendingForUser(userID)
}
