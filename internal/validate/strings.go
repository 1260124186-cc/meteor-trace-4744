package validate

import (
	"errors"
	"fmt"
	"strings"
)

func Required(value, field string) error {
	if strings.TrimSpace(value) == "" {
		return fmt.Errorf("%s is required", field)
	}
	return nil
}
func MaxLen(value string, limit int, field string) error {
	if len([]rune(value)) > limit {
		return fmt.Errorf("%s exceeds %d characters", field, limit)
	}
	return nil
}
func SessionFields(station, target string) error {
	if err := Required(station, "station"); err != nil {
		return err
	}
	if err := Required(target, "target"); err != nil {
		return err
	}
	if err := MaxLen(station, 80, "station"); err != nil {
		return err
	}
	return MaxLen(target, 120, "target")
}
func Combine(errs ...error) error {
	messages := make([]string, 0, len(errs))
	for _, err := range errs {
		if err != nil {
			messages = append(messages, err.Error())
		}
	}
	if len(messages) == 0 {
		return nil
	}
	return errors.New(strings.Join(messages, "; "))
}
