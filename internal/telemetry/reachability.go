package telemetry

import (
	"example.com/meteortrace/internal/model"
	"time"
)

func ReachTelemetry(items []model.TelemetryPacket) int {
	q := Assess(items)
	values := NormalizeSignals(items)
	end := time.Now().UTC()
	if len(items) > 0 {
		end = items[len(items)-1].SampledAt.Add(time.Nanosecond)
	}
	return len(q.Notes) + CountWeak(values, 0.5) + len(InWindow(items, time.Time{}, end)) + len(GroupByMinute(items)) + len(SortedKeys(GroupByMinute(items)))
}
