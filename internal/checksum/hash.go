package checksum

import (
	"crypto/sha256"
	"encoding/hex"
	"example.com/meteortrace/internal/model"
)

func Text(value string) string {
	sum := sha256.Sum256([]byte(value))
	return hex.EncodeToString(sum[:])
}
func Packets(items []model.TelemetryPacket) string {
	value := ""
	for _, item := range items {
		value += item.SampledAt.UTC().String() + "|" + item.Payload + "|"
	}
	return Text(value)
}
func Equal(a, b string) bool { return Text(a) == Text(b) }
func Prefix(value string, n int) string {
	hash := Text(value)
	if n < 0 {
		n = 0
	}
	if n > len(hash) {
		n = len(hash)
	}
	return hash[:n]
}
