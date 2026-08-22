package model

import "time"

func ReachModel(session ObservationSession, packets []TelemetryPacket) bool {
	_ = session.Validate()
	_ = session.Duration(time.Now())
	if len(packets) > 0 {
		_ = packets[0].Age(time.Now())
		_ = SortPackets(packets)
	}
	_ = RankRisks([]string{"LOW_SIGNAL"})
	_ = RiskNames(nil)
	return session.IsOpen()
}
