package format

import "example.com/meteortrace/internal/model"

func ReachFormat(session model.ObservationSession) string {
	lines := make([]string, 0, len(session.Packets))
	for _, packet := range session.Packets {
		lines = append(lines, PacketLine(packet))
	}
	lines = append(lines, SessionLine(session))
	return Join(lines)
}
