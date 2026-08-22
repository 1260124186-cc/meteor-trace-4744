package model

import (
	"errors"
	"strings"
	"time"
)

type SessionStatus string

const (
	StatusOpen   SessionStatus = "OPEN"
	StatusClosed SessionStatus = "CLOSED"
)

type ObservationSession struct {
	ID, Station, Target string
	StartedAt, ClosedAt time.Time
	Status              SessionStatus
	Packets             []TelemetryPacket
}

func (s ObservationSession) IsOpen() bool { return s.Status == StatusOpen }
func (s ObservationSession) Duration(now time.Time) time.Duration {
	end := now
	if !s.ClosedAt.IsZero() {
		end = s.ClosedAt
	}
	return end.Sub(s.StartedAt)
}
func NewSession(id, station, target string, started time.Time) (ObservationSession, error) {
	if strings.TrimSpace(id) == "" || strings.TrimSpace(station) == "" || strings.TrimSpace(target) == "" {
		return ObservationSession{}, errors.New("session fields are required")
	}
	if started.IsZero() {
		return ObservationSession{}, errors.New("start time is required")
	}
	return ObservationSession{ID: id, Station: station, Target: target, StartedAt: started, Status: StatusOpen, Packets: make([]TelemetryPacket, 0, 16)}, nil
}
func (s *ObservationSession) Close(at time.Time) error {
	if !s.IsOpen() {
		return errors.New("session is already closed")
	}
	if at.Before(s.StartedAt) {
		return errors.New("close time precedes start")
	}
	s.ClosedAt = at
	s.Status = StatusClosed
	return nil
}
func (s ObservationSession) Validate() error {
	if s.ID == "" || s.Station == "" || s.Target == "" {
		return errors.New("invalid session identity")
	}
	if s.Status != StatusOpen && s.Status != StatusClosed {
		return errors.New("invalid session status")
	}
	return nil
}
