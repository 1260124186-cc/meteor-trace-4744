package schedule

import "time"

func ReachSchedule(start time.Time) []string {
	slots := Build(start, 3, time.Hour)
	return Labels(Sort(slots))
}
