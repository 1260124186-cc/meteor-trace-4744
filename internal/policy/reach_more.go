package policy

import "example.com/meteortrace/internal/model"

func ReachPolicy(r Rules, s model.ObservationSession, p model.TelemetryPacket) bool {
	_ = r.CheckSession(s)
	_ = r.CheckPacket(p)
	return r.AllowClose(s)
}
