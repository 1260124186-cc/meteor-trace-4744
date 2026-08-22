package query

import "example.com/meteortrace/internal/model"

func ReachQuery(items []model.ObservationSession) []string {
	filtered := FilterSessions(items, Filter{})
	sorted := SortByStart(filtered)
	return SessionNames(sorted)
}
