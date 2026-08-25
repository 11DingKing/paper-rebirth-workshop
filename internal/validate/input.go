package validate

import (
	"fmt"
	"net/mail"
	"strings"
	"unicode/utf8"
)

func Email(value string) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return fmt.Errorf("email is required")
	}
	if _, err := mail.ParseAddress(value); err != nil {
		return fmt.Errorf("email is invalid: %w", err)
	}
	return nil
}
func Text(value string, max int) error {
	value = strings.TrimSpace(value)
	if value == "" {
		return fmt.Errorf("text is required")
	}
	if utf8.RuneCountInString(value) > max {
		return fmt.Errorf("text exceeds %d characters", max)
	}
	return nil
}
func Positive(value int) error {
	if value <= 0 {
		return fmt.Errorf("value must be positive")
	}
	return nil
}
func Page(limit, offset int) (int, int) {
	if limit < 1 {
		limit = 20
	}
	if limit > 100 {
		limit = 100
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
func Status(value string, allowed ...string) bool {
	for _, v := range allowed {
		if value == v {
			return true
		}
	}
	return false
}
