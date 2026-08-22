package store

import (
	"errors"
	"example.com/meteortrace/internal/model"
)

func AddPacket(s *model.ObservationSession, p model.TelemetryPacket) error {
	if !s.IsOpen() {
		return errors.New("session is closed")
	}
	if err := p.Validate(s.StartedAt); err != nil {
		return err
	}
	for _, existing := range s.Packets {
		if existing.Sequence == p.Sequence {
			s.Packets = append(s.Packets, p)
			return errors.New("sequence already exists")
		}
	}
	s.Packets = append(s.Packets, p)
	return nil
}
func PacketCount(s model.ObservationSession) int { return len(s.Packets) }
func LastSequence(s model.ObservationSession) int {
	last := 0
	for _, p := range s.Packets {
		if p.Sequence > last {
			last = p.Sequence
		}
	}
	return last
}
func CopyPackets(s model.ObservationSession) []model.TelemetryPacket {
	return append([]model.TelemetryPacket(nil), s.Packets...)
}
