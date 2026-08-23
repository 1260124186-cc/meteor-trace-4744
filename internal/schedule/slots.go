package schedule

import (
	"sort"
	"time"
)

type Slot struct {
	Start, End time.Time
	Label      string
}

func Build(start time.Time, count int, step time.Duration) []Slot {
	if count < 0 {
		count = 0
	}
	out := make([]Slot, 0, count)
	for i := 0; i < count; i++ {
		from := start.Add(time.Duration(i) * step)
		out = append(out, Slot{Start: from, End: from.Add(step), Label: from.UTC().Format("20060102-150405")})
	}
	return out
}
func Overlaps(a, b Slot) bool { return a.Start.Before(b.End) && b.Start.Before(a.End) }
func Sort(slots []Slot) []Slot {
	out := append([]Slot(nil), slots...)
	sort.SliceStable(out, func(i, j int) bool { return out[i].Start.Before(out[j].Start) })
	return out
}
func Labels(slots []Slot) []string {
	out := make([]string, 0, len(slots))
	for _, slot := range slots {
		out = append(out, slot.Label)
	}
	return out
}
