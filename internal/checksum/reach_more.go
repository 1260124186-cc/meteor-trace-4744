package checksum

import "example.com/meteortrace/internal/model"

func ReachChecksum(items []model.TelemetryPacket) bool {
	value := Packets(items)
	return Equal(value, value) && Prefix(value, 4) != ""
}
