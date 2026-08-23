package store

import (
	"errors"
	"example.com/meteortrace/internal/model"
	"sync"
)

type Repository struct {
	mu       sync.RWMutex
	sessions map[string]model.ObservationSession
}

func New() *Repository { return &Repository{sessions: make(map[string]model.ObservationSession)} }
func (r *Repository) Create(s model.ObservationSession) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	if _, ok := r.sessions[s.ID]; ok {
		return errors.New("session already exists")
	}
	r.sessions[s.ID] = s
	return nil
}
func (r *Repository) Get(id string) (model.ObservationSession, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()
	s, ok := r.sessions[id]
	if !ok {
		return model.ObservationSession{}, errors.New("session not found")
	}
	s.Packets = append([]model.TelemetryPacket(nil), s.Packets...)
	return s, nil
}
func (r *Repository) Update(id string, fn func(*model.ObservationSession) error) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.sessions[id]
	if !ok {
		return errors.New("session not found")
	}
	if err := fn(&s); err != nil {
		return err
	}
	r.sessions[id] = s
	return nil
}
func (r *Repository) UpdateBatch(id string, fns []func(*model.ObservationSession) error) error {
	for _, fn := range fns {
		if err := r.Update(id, fn); err != nil {
			return err
		}
	}
	return nil
}
func (r *Repository) Count() int { r.mu.RLock(); defer r.mu.RUnlock(); return len(r.sessions) }
func (r *Repository) IDs() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()
	out := make([]string, 0, len(r.sessions))
	for id := range r.sessions {
		out = append(out, id)
	}
	return out
}
