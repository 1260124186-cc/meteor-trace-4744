package policy

import (
	"errors"
	"example.com/meteortrace/internal/model"
	"time"
)

type Rules struct {
	MaxDuration time.Duration
	MinSignal   float64
	MaxPackets  int
}

func Default() Rules { return Rules{MaxDuration: 12 * time.Hour, MinSignal: 0.2, MaxPackets: 10000} }
func (r Rules) CheckSession(session model.ObservationSession) error {
	if session.Duration(session.StartedAt.Add(r.MaxDuration+time.Second)) > r.MaxDuration {
		return errors.New("session exceeds maximum duration")
	}
	if len(session.Packets) > r.MaxPackets {
		return errors.New("session has too many packets")
	}
	return nil
}
func (r Rules) CheckPacket(packet model.TelemetryPacket) error {
	if packet.Signal < r.MinSignal {
		return errors.New("signal is below minimum policy")
	}
	return nil
}
func (r Rules) AllowClose(session model.ObservationSession) bool {
	return session.IsOpen() && len(session.Packets) <= r.MaxPackets
}
func (r Rules) Describe() map[string]any {
	return map[string]any{"max_duration": r.MaxDuration.String(), "min_signal": r.MinSignal, "max_packets": r.MaxPackets}
}
