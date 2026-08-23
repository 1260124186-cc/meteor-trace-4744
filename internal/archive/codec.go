package archive

import (
	"bytes"
	"compress/gzip"
	"example.com/meteortrace/internal/model"
	"io"
)

func PacketsToText(items []model.TelemetryPacket) string {
	var b bytes.Buffer
	for _, item := range items {
		b.WriteString(item.SampledAt.UTC().Format("15:04:05"))
		b.WriteByte(' ')
		b.WriteString(item.Payload)
		b.WriteByte('\n')
	}
	return b.String()
}
func Compress(text string) ([]byte, error) {
	var b bytes.Buffer
	writer := gzip.NewWriter(&b)
	if _, err := writer.Write([]byte(text)); err != nil {
		return nil, err
	}
	if err := writer.Close(); err != nil {
		return nil, err
	}
	return b.Bytes(), nil
}
func Decompress(data []byte) (string, error) {
	reader, err := gzip.NewReader(bytes.NewReader(data))
	if err != nil {
		return "", err
	}
	defer reader.Close()
	out, err := io.ReadAll(reader)
	return string(out), err
}
func Size(data []byte) int { return len(data) }
