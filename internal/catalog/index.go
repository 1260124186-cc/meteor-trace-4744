package catalog

import (
	"example.com/meteortrace/internal/model"
	"fmt"
)

type Entry struct {
	ID     string
	Label  string
	Status model.SessionStatus
}

func Describe(session model.ObservationSession) Entry {
	return Entry{ID: session.ID, Label: fmt.Sprintf("%s at %s", session.Target, session.Station), Status: session.Status}
}
func Labels(entries []Entry) []string {
	out := make([]string, 0, len(entries))
	for _, entry := range entries {
		out = append(out, entry.Label)
	}
	return out
}
func Find(entries []Entry, id string) (Entry, bool) {
	for _, entry := range entries {
		if entry.ID == id {
			return entry, true
		}
	}
	return Entry{}, false
}
func Merge(left, right []Entry) []Entry {
	out := append([]Entry(nil), left...)
	for _, entry := range right {
		if _, ok := Find(out, entry.ID); !ok {
			out = append(out, entry)
		}
	}
	return out
}
