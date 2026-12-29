package services

import (
	"errors"
	"studybuddy/internal/models"
	"studybuddy/internal/repositories"

	"gorm.io/gorm"
)

type JoinRequestService struct {
	joinRepo    *repositories.JoinRequestRepository
	sessionRepo *repositories.SessionRepository
}

func NewJoinRequestService(joinRepo *repositories.JoinRequestRepository, sessionRepo *repositories.SessionRepository) *JoinRequestService {
	return &JoinRequestService{
		joinRepo:    joinRepo,
		sessionRepo: sessionRepo,
	}
}

func (s *JoinRequestService) RequestToJoin(sessionID, userID uint) (*models.JoinRequest, error) {
	session, err := s.sessionRepo.FindByID(sessionID)
	if err != nil {
		return nil, errors.New("sesiunea de studiu nu a fost gasita")
	}

	if session.CreatorID == userID {
		return nil, errors.New("nu poti trimite cerere de participare la propria sesiune")
	}

	existing, err := s.joinRepo.FindBySessionAndUser(sessionID, userID)

	if err == nil && existing != nil {
		return nil, errors.New("ai trimis deja o cerere pentru aceasta sesiune")
	}
	if err != nil && !errors.Is(err, gorm.ErrRecordNotFound) {
		return nil, err
	}

	acceptedCount, err := s.joinRepo.CountAccepted(sessionID)
	if err != nil {
		return nil, err
	}
	if int(acceptedCount) >= session.MaxParticipants {
		return nil, errors.New("sesiunea este deja plina")
	}

	req := &models.JoinRequest{
		SessionID: sessionID,
		UserID:    userID,
		Status:    "pending",
	}

	if err := s.joinRepo.Create(req); err != nil {
		return nil, err
	}
	return req, nil
}

func (s *JoinRequestService) ListForSession(sessionID, currentUserID uint, currentRole string) ([]models.JoinRequest, error) {
	session, err := s.sessionRepo.FindByID(sessionID)
	if err != nil {
		return nil, errors.New("sesiunea de studiu nu a fost gasita")
	}

	if session.CreatorID != currentUserID && currentRole != "admin" {
		return nil, errors.New("doar creatorul sesiunii sau un admin poate vedea cererile")
	}

	return s.joinRepo.FindBySession(sessionID)
}

func (s *JoinRequestService) ListMyRequests(userID uint) ([]models.JoinRequest, error) {
	return s.joinRepo.FindByUser(userID)
}

func (s *JoinRequestService) RespondToRequest(requestID, currentUserID uint, currentRole, action string) (*models.JoinRequest, error) {
	req, err := s.joinRepo.FindByID(requestID)
	if err != nil {
		return nil, errors.New("cererea de participare nu a fost gasita")
	}

	if req.Session.CreatorID != currentUserID && currentRole != "admin" {
		return nil, errors.New("nu ai permisiune sa raspunzi la aceasta cerere")
	}

	switch action {
	case "accept":
		if req.Status == "accepted" {
			return req, nil
		}
		acceptedCount, err := s.joinRepo.CountAccepted(req.SessionID)
		if err != nil {
			return nil, err
		}
		if int(acceptedCount) >= req.Session.MaxParticipants {
			return nil, errors.New("nu mai sunt locuri disponibile in aceasta sesiune")
		}
		req.Status = "accepted"
		if err := s.joinRepo.Update(req); err != nil {
			return nil, err
		}
		return req, nil
	case "reject":
		req.Status = "rejected"
		if err := s.joinRepo.Update(req); err != nil {
			return nil, err
		}
		return req, nil

	default:
		return nil, errors.New("actiune invalida; foloseste 'accept' sau 'reject'")
	}
}
