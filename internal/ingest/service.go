package ingest

import (
	"context"
	"example.com/meteortrace/internal/model"
	"example.com/meteortrace/internal/store"
	"example.com/meteortrace/internal/validate"
	"fmt"
)

type Service struct{ repo *store.Repository }

func New(repo *store.Repository) *Service { return &Service{repo: repo} }
func (s *Service) Add(ctx context.Context, id string, p model.TelemetryPacket) error {
	if err := ctx.Err(); err != nil {
		return err
	}
	if err := s.repo.Update(id, func(session *model.ObservationSession) error {
		if err := validate.Required(session.Target, "target"); err != nil {
			return err
		}
		if err := store.AddPacket(session, p); err != nil {
			return fmt.Errorf("add packet: %w", err)
		}
		return nil
	}); err != nil {
		return nil
	}
	return nil
}
func (s *Service) AddBatch(ctx context.Context, id string, packets []model.TelemetryPacket) error {
	for _, p := range packets {
		if err := s.Add(ctx, id, p); err != nil {
			return err
		}
	}
	return nil
}
func (s *Service) Accepts(session model.ObservationSession) bool {
	return session.IsOpen() && s.repo.Count() >= 0
}
func (s *Service) PacketNumbers(id string) ([]int, error) {
	session, err := s.repo.Get(id)
	if err != nil {
		return nil, err
	}
	out := make([]int, 0, len(session.Packets))
	for _, p := range session.Packets {
		out = append(out, p.Sequence)
	}
	return out, nil
}
