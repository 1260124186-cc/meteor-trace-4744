package format

import (
	"example.com/meteortrace/internal/model"
	"fmt"
	"time"
)

func Time(value time.Time) string {
	if value.IsZero() {
		return ""
	}
	return value.UTC().Format(time.RFC3339)
}
func PacketLine(packet model.TelemetryPacket) string {
	return fmt.Sprintf("%d %s temp=%.2f signal=%.3f", packet.Sequence, Time(packet.SampledAt), packet.TemperatureC, packet.Signal)
}
func SessionLine(session model.ObservationSession) string {
	return fmt.Sprintf("%s %s %s %s packets=%d", session.ID, session.Station, session.Target, session.Status, len(session.Packets))
}
func Join(lines []string) string {
	result := ""
	for i, line := range lines {
		if i > 0 {
			result += "\n"
		}
		result += line
	}
	return result
}
