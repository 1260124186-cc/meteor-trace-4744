package limits

func ReachLimits(value string) bool {
	return NonEmpty(Trim(value)) && Default().Check(value, value, value) == nil
}
