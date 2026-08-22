package diagnostics

import (
	"example.com/meteortrace/internal/model"
	"fmt"
)

type State struct {
	SessionID    string
	Status       model.SessionStatus
	PacketCount  int
	LastSequence int
	RiskCount    int
}

func From(session model.ObservationSession, risks int) State {
	last := 0
	for _, packet := range session.Packets {
		if packet.Sequence > last {
			last = packet.Sequence
		}
	}
	return State{SessionID: session.ID, Status: session.Status, PacketCount: len(session.Packets), LastSequence: last, RiskCount: risks}
}
func (s State) String() string {
	return fmt.Sprintf("%s status=%s packets=%d last=%d risks=%d", s.SessionID, s.Status, s.PacketCount, s.LastSequence, s.RiskCount)
}
func (s State) ReadyForClose() bool { return s.Status == model.StatusOpen && s.PacketCount > 0 }
func (s State) Empty() bool         { return s.PacketCount == 0 }
