package services

import (
	"errors"
	"studybuddy/internal/models"
	"studybuddy/internal/repositories"
	"time"
)

type SessionService struct {
	sessionRepo *repositories.SessionRepository
}

func NewSessionService(sessionRepo *repositories.SessionRepository) *SessionService {
	return &SessionService{sessionRepo: sessionRepo}
}

func (s *SessionService) CreateSession(creatorID uint, title, subject, description, level, mode string, startTime, endTime time.Time, maxParticipants int) (*models.StudySession, error) {
	if startTime.Before(time.Now()) {
		return nil, errors.New("data de inceput trebuie sa fie in viitor")
	}
	if !endTime.After(startTime) {
		return nil, errors.New("data de sfarsit trebuie sa fie dupa data de inceput")
	}

	session := &models.StudySession{
		CreatorID:       creatorID,
		Title:           title,
		Subject:         subject,
		Description:     description,
		StartTime:       startTime,
		EndTime:         endTime,
		MaxParticipants: maxParticipants,
		Level:           level,
		Mode:            mode,
	}

	if err := s.sessionRepo.Create(session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *SessionService) ListSessions(subject, level, mode string, page, limit int) ([]models.StudySession, int64, error) {
	if page < 1 {
		page = 1
	}
	if limit < 1 {
		limit = 10
	}
	if limit > 50 {
		limit = 50
	}

	return s.sessionRepo.FindWithFilters(subject, level, mode, page, limit)
}

func (s *SessionService) GetSessionByID(id uint) (*models.StudySession, error) {
	session, err := s.sessionRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("sesiunea de studiu nu a fost gasita")
	}
	return session, nil
}
func (s *SessionService) UpdateSession(id, currentUserID uint, currentRole string, title, subject, description, level, mode string, startTime, endTime *time.Time, maxParticipants *int) (*models.StudySession, error) {
	session, err := s.sessionRepo.FindByID(id)
	if err != nil {
		return nil, errors.New("sesiunea de studiu nu a fost gasita")
	}

	if session.CreatorID != currentUserID && currentRole != "admin" {
		return nil, errors.New("nu ai permisiunea sa modifici aceasta sesiune")
	}

	if title != "" {
		session.Title = title
	}

	if subject != "" {
		session.Subject = subject
	}

	if description != "" {
		session.Description = description
	}

	if level != "" {
		session.Level = level
	}

	if mode != "" {
		session.Mode = mode
	}

	if startTime != nil {
		if startTime.Before(time.Now()) {
			return nil, errors.New("data de inceput sa fie in viitor")
		}
		session.StartTime = *startTime
	}

	if endTime != nil {
		session.EndTime = *endTime
	}
	if !session.EndTime.After(session.StartTime) {
		return nil, errors.New("data de sfarsit trebuie sa fie dupa data de inceput")
	}
	if maxParticipants != nil {
		session.MaxParticipants = *maxParticipants
	}

	if err := s.sessionRepo.Update(session); err != nil {
		return nil, err
	}
	return session, nil
}

func (s *SessionService) DeleteSession(id, currentUserID uint, currentRole string) error {
	session, err := s.sessionRepo.FindByID(id)
	if err != nil {
		return errors.New("sesiunea de studiu nu a fost gasita")
	}

	if session.CreatorID != currentUserID && currentRole != "admin" {
		return errors.New("nu ai permisiune sa stergi aceasta sesiune")
	}

	return s.sessionRepo.Delete(id)
}
