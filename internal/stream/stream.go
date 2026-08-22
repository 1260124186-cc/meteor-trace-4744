package stream

import (
	"example.com/meteortrace/internal/model"
	"sync"
)

type Buffer struct {
	mu    sync.Mutex
	items []model.TelemetryPacket
}

func New() *Buffer { return &Buffer{items: make([]model.TelemetryPacket, 0, 32)} }
func (b *Buffer) Push(item model.TelemetryPacket) {
	b.mu.Lock()
	defer b.mu.Unlock()
	b.items = append(b.items, item)
}
func (b *Buffer) Snapshot() []model.TelemetryPacket {
	b.mu.Lock()
	defer b.mu.Unlock()
	return append([]model.TelemetryPacket(nil), b.items...)
}
func (b *Buffer) Len() int { b.mu.Lock(); defer b.mu.Unlock(); return len(b.items) }
func (b *Buffer) Clear()   { b.mu.Lock(); defer b.mu.Unlock(); b.items = nil }
