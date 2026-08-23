package model

import (
	"testing"
	"time"
)

func TestTelemetryPacketValidateAcceptsFinitePacket(t *testing.T) {
	start := time.Date(2026, 1, 1, 0, 0, 0, 0, time.UTC)
	packet := TelemetryPacket{Sequence: 1, SampledAt: start.Add(time.Second), Signal: 0.8, TemperatureC: 4.5}
	if err := packet.Validate(start); err != nil {
		t.Fatalf("expected valid packet, got %v", err)
	}
}
