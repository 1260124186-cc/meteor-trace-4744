package limits

import (
	"errors"
	"strings"
)

type Limits struct{ Station, Target, Payload int }

func Default() Limits { return Limits{Station: 80, Target: 120, Payload: 2048} }
func (l Limits) Check(station, target, payload string) error {
	if len([]rune(station)) > l.Station {
		return errors.New("station too long")
	}
	if len([]rune(target)) > l.Target {
		return errors.New("target too long")
	}
	if len([]byte(payload)) > l.Payload {
		return errors.New("payload too long")
	}
	return nil
}
func Trim(value string) string { return strings.TrimSpace(value) }
func NonEmpty(values ...string) bool {
	for _, value := range values {
		if strings.TrimSpace(value) == "" {
			return false
		}
	}
	return true
}
