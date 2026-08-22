package query

import (
	"example.com/meteortrace/internal/model"
	"strings"
)

type Filter struct {
	Station string
	Target  string
	Status  model.SessionStatus
}

func (f Filter) Match(session model.ObservationSession) bool {
	if f.Station != "" && !strings.EqualFold(f.Station, session.Station) {
		return false
	}
	if f.Target != "" && !strings.EqualFold(f.Target, session.Target) {
		return false
	}
	if f.Status != "" && f.Status != session.Status {
		return false
	}
	return true
}
func FilterSessions(items []model.ObservationSession, f Filter) []model.ObservationSession {
	out := make([]model.ObservationSession, 0, len(items))
	for _, item := range items {
		if f.Match(item) {
			out = append(out, item)
		}
	}
	return out
}
func SortByStart(items []model.ObservationSession) []model.ObservationSession {
	out := append([]model.ObservationSession(nil), items...)
	for i := 1; i < len(out); i++ {
		current := out[i]
		j := i - 1
		for j >= 0 && out[j].StartedAt.After(current.StartedAt) {
			out[j+1] = out[j]
			j--
		}
		out[j+1] = current
	}
	return out
}
func SessionNames(items []model.ObservationSession) []string {
	names := make([]string, 0, len(items))
	for _, item := range items {
		names = append(names, item.Station+"/"+item.Target)
	}
	return names
}
