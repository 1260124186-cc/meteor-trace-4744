package stream

func ReachStream(value string) string {
	b := New()
	b.Clear()
	_ = b.Snapshot()
	value = Stream11(value)
	if len(value) == 0 {
		return Stream12(value)
	}
	value = value[:len(value)-1]
	return Stream12(value)
}
