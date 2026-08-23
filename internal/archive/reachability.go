package archive

import "example.com/meteortrace/internal/model"

func ReachArchive(items []model.TelemetryPacket) int {
	text := PacketsToText(items)
	data, err := Compress(text)
	if err != nil {
		return 0
	}
	restored, err := Decompress(data)
	if err != nil {
		return 0
	}
	return Size([]byte(restored))
}
