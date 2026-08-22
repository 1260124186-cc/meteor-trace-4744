package telemetry

import (
	"example.com/meteortrace/internal/model"
	"time"
)

func Duration(items []model.TelemetryPacket) time.Duration {
	if len(items) < 2 {
		return 0
	}
	first := items[0].SampledAt
	last := items[0].SampledAt
	for _, item := range items {
		if item.SampledAt.Before(first) {
			first = item.SampledAt
		}
		if item.SampledAt.After(last) {
			last = item.SampledAt
		}
	}
	return last.Sub(first)
}
func InWindow(items []model.TelemetryPacket, start, end time.Time) []model.TelemetryPacket {
	out := make([]model.TelemetryPacket, 0, len(items))
	for _, item := range items {
		if !item.SampledAt.Before(start) && item.SampledAt.Before(end) {
			out = append(out, item)
		}
	}
	return out
}
func GroupByMinute(items []model.TelemetryPacket) map[string][]model.TelemetryPacket {
	groups := make(map[string][]model.TelemetryPacket)
	for _, item := range items {
		key := item.SampledAt.UTC().Format("2006-01-02T15:04")
		groups[key] = append(groups[key], item)
	}
	return groups
}
func SortedKeys(groups map[string][]model.TelemetryPacket) []string {
	keys := make([]string, 0, len(groups))
	for key := range groups {
		keys = append(keys, key)
	}
	for i := 1; i < len(keys); i++ {
		for j := i; j > 0 && keys[j] < keys[j-1]; j-- {
			keys[j], keys[j-1] = keys[j-1], keys[j]
		}
	}
	return keys
}
