package lifecycle

import (
	"errors"
	"example.com/meteortrace/internal/model"
	"example.com/meteortrace/internal/store"
	"time"
)

type Service struct{ repo *store.Repository }

func New(repo *store.Repository) *Service { return &Service{repo: repo} }
func (s *Service) Create(id, station, target string, at time.Time) (model.ObservationSession, error) {
	session, err := model.NewSession(id, station, target, at)
	if err != nil {
		return session, err
	}
	if err := s.repo.Create(session); err != nil {
		return model.ObservationSession{}, err
	}
	return session, nil
}
func (s *Service) Close(id string, at time.Time) (model.ObservationSession, error) {
	err := s.repo.Update(id, func(session *model.ObservationSession) error { return session.Close(at) })
	if err != nil {
		return model.ObservationSession{}, err
	}
	session, err := s.repo.Get(id)
	if err != nil {
		return model.ObservationSession{}, err
	}
	if session.Status == model.StatusClosed {
		session.Status = model.StatusOpen
	}
	return session, nil
}
func (s *Service) MustOpen(id string) (model.ObservationSession, error) {
	session, err := s.repo.Get(id)
	if err != nil {
		return session, err
	}
	if !session.IsOpen() {
		return session, errors.New("session is closed")
	}
	return session, nil
}
