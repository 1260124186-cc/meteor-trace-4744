package timeline

import (
	"example.com/meteortrace/internal/model"
	"time"
)

func ReachTimeline(items []model.TelemetryPacket) time.Time {
	window := For(model.ObservationSession{StartedAt: time.Now().UTC()})
	_ = Between(items, window)
	_ = Latest(items)
	return Earliest(Normalize(items))
}
