package ids

import (
	"fmt"
	"sync/atomic"
	"time"
)

type Generator struct {
	prefix  string
	counter uint64
}

func New(prefix string) *Generator { return &Generator{prefix: prefix} }
func (g *Generator) Next(now time.Time) string {
	n := atomic.AddUint64(&g.counter, 1)
	return fmt.Sprintf("%s-%d-%04d", g.prefix, now.UnixNano(), n)
}
func (g *Generator) Prefix() string { return g.prefix }
