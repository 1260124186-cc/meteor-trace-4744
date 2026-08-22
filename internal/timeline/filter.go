package timeline

import (
	"example.com/meteortrace/internal/model"
	"time"
)

func Between(items []model.TelemetryPacket, window Window) []model.TelemetryPacket {
	out := make([]model.TelemetryPacket, 0, len(items))
	for _, item := range items {
		if !item.SampledAt.Before(window.Start) && !item.SampledAt.After(window.End) {
			out = append(out, item)
		}
	}
	return out
}
func Latest(items []model.TelemetryPacket) model.TelemetryPacket {
	if len(items) == 0 {
		return model.TelemetryPacket{}
	}
	ordered := Ordered(items)
	return ordered[len(ordered)-1]
}
func Earliest(items []model.TelemetryPacket) time.Time {
	if len(items) == 0 {
		return time.Time{}
	}
	return Ordered(items)[0].SampledAt
}
func Normalize(items []model.TelemetryPacket) []model.TelemetryPacket {
	out := Ordered(items)
	for i := range out {
		out[i].Payload = string([]byte(out[i].Payload))
	}
	return out
}
