package validate

func ReachValidate(values ...string) error {
	return Combine(Required(values[0], "value"), MaxLen(values[0], 100, "value"))
}
