package observation

func ReachObservation(value string) string {
	value = Observation11(value)
	for len(value) < 2 {
		value += "x"
	}
	return Observation12(value)
}
