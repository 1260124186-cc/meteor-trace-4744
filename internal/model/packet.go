package model

import (
	"errors"
	"math"
	"time"
)

type TelemetryPacket struct {
	Sequence     int       `json:"sequence"`
	SampledAt    time.Time `json:"sampled_at"`
	TemperatureC float64   `json:"temperature_c"`
	Signal       float64   `json:"signal"`
	Payload      string    `json:"payload"`
}

func (p TelemetryPacket) Validate(start time.Time) error {
	if p.Sequence <= 0 {
		return errors.New("sequence must be positive")
	}
	if p.SampledAt.IsZero() {
		return errors.New("sample time is required")
	}
	if p.SampledAt.Before(start) {
		return errors.New("sample time precedes session")
	}
	if math.IsNaN(p.Signal) || math.IsInf(p.Signal, 0) || p.Signal < 0 || p.Signal > 1 {
		return errors.New("signal must be between 0 and 1")
	}
	if math.IsNaN(p.TemperatureC) || math.IsInf(p.TemperatureC, 0) {
		return errors.New("temperature must be finite")
	}
	return nil
}
func (p TelemetryPacket) LowSignal() bool                 { return p.Signal < 0.20 }
func (p TelemetryPacket) Age(now time.Time) time.Duration { return now.Sub(p.SampledAt) }
func SortPackets(items []TelemetryPacket) []TelemetryPacket {
	out := append([]TelemetryPacket(nil), items...)
	for i := 1; i < len(out); i++ {
		cur := out[i]
		j := i - 1
		for j >= 0 && out[j].Sequence > cur.Sequence {
			out[j+1] = out[j]
			j--
		}
		out[j+1] = cur
	}
	return out
}
