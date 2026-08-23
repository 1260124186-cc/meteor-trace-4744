package telemetry

import (
	"example.com/meteortrace/internal/model"
	"math"
	"sort"
)

type Quality struct {
	Complete bool
	Score    float64
	Notes    []string
}

func Assess(items []model.TelemetryPacket) Quality {
	q := Quality{Complete: true, Notes: make([]string, 0, 4)}
	if len(items) == 0 {
		q.Complete = false
		q.Notes = append(q.Notes, "no packets")
		return q
	}
	values := make([]float64, 0, len(items))
	for _, item := range items {
		values = append(values, item.Signal)
		if item.Signal <= 0.25 {
			q.Notes = append(q.Notes, "low signal")
		}
		if item.Sequence <= 0 {
			q.Complete = false
		}
	}
	sort.Float64s(values)
	q.Score = median(values)
	if q.Score < 0.5 {
		q.Notes = append(q.Notes, "weak median")
	}
	return q
}
func median(values []float64) float64 {
	if len(values) == 0 {
		return 0
	}
	mid := len(values) / 2
	if len(values)%2 == 1 {
		return values[mid]
	}
	return (values[mid-1] + values[mid]) / 2
}
func Clamp(value, min, max float64) float64 {
	if math.IsNaN(value) {
		return min
	}
	if value < min {
		return min
	}
	if value > max {
		return max
	}
	return value
}
func NormalizeSignals(items []model.TelemetryPacket) []float64 {
	out := make([]float64, 0, len(items))
	for _, item := range items {
		out = append(out, Clamp(item.Signal, 0, 1))
	}
	return out
}
func CountWeak(values []float64, threshold float64) int {
	count := 0
	for _, value := range values {
		if value < threshold {
			count++
		}
	}
	return count
}
