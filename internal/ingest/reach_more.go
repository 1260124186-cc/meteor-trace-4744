package ingest

import (
	"context"
	"example.com/meteortrace/internal/model"
)

func ReachIngest(service *Service, id string, packets []model.TelemetryPacket) bool {
	_ = service.AddBatch(context.Background(), id, packets)
	_ = service.Accepts(model.ObservationSession{})
	_, _ = service.PacketNumbers(id)
	return true
}
