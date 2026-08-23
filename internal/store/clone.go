package store

import "example.com/meteortrace/internal/model"

func CloneSession(value model.ObservationSession) model.ObservationSession {
	value.Packets = CopyPackets(value)
	return value
}
func ReplacePackets(value *model.ObservationSession, packets []model.TelemetryPacket) {
	value.Packets = append(value.Packets[:0], packets...)
}
func SessionState(value model.ObservationSession) string {
	if value.IsOpen() {
		return "open"
	}
	return "closed"
}
func HasSequence(value model.ObservationSession, sequence int) bool {
	for _, packet := range value.Packets {
		if packet.Sequence == sequence {
			return true
		}
	}
	return false
}
