package timeline

import (
	"example.com/meteortrace/internal/model"
	"sort"
	"time"
)

type Window struct{ Start, End time.Time }

func For(session model.ObservationSession) Window {
	end := session.ClosedAt
	if end.IsZero() {
		end = time.Now().UTC()
	}
	return Window{Start: session.StartedAt, End: end}
}
func Ordered(items []model.TelemetryPacket) []model.TelemetryPacket {
	out := append([]model.TelemetryPacket(nil), items...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].SampledAt.Before(out[j].SampledAt) })
	return out
}
func Span(items []model.TelemetryPacket) time.Duration {
	if len(items) < 2 {
		return 0
	}
	ordered := Ordered(items)
	return ordered[len(ordered)-1].SampledAt.Sub(ordered[0].SampledAt)
}
func Gaps(items []model.TelemetryPacket) []int {
	if len(items) < 2 {
		return nil
	}
	numbers := make([]int, 0, len(items))
	for _, p := range items {
		numbers = append(numbers, p.Sequence)
	}
	sort.Ints(numbers)
	gaps := make([]int, 0)
	for i := 1; i < len(numbers); i++ {
		for n := numbers[i-1] + 1; n < numbers[i]; n++ {
			gaps = append(gaps, n)
		}
	}
	return gaps
}
