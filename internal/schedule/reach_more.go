package schedule

func ReachScheduleExtra(slots []Slot) bool {
	if len(slots) > 1 {
		_ = Overlaps(slots[0], slots[1])
	}
	return true
}
