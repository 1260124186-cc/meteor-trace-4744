package metrics

import "sync/atomic"

type Counters struct{ created, packets, closed uint64 }

func (c *Counters) Created() { atomic.AddUint64(&c.created, 1) }
func (c *Counters) Packet()  { atomic.AddUint64(&c.packets, 1) }
func (c *Counters) Closed()  { atomic.AddUint64(&c.closed, 1) }

type Snapshot struct{ Created, Packets, Closed uint64 }

func (c *Counters) Snapshot() Snapshot {
	return Snapshot{Created: atomic.LoadUint64(&c.created), Packets: atomic.LoadUint64(&c.packets), Closed: atomic.LoadUint64(&c.closed)}
}
