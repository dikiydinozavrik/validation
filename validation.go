package validation

import "strconv"

type ValidationError struct {
	Msg string
}

type PermissionError struct {
	Msg string
}

func (e ValidationError) Error() string {
	return e.Msg
}

func (e PermissionError) Error() string {
	return e.Msg
}

func AdValidation(fieldName, field string, maxLen int) error {
	if len(field) == 0 {
		return ValidationError{Msg: "empty" + fieldName}
	}
	if len([]rune(field)) >= maxLen {
		return ValidationError{Msg: fieldName + "is longer than" + strconv.Itoa(maxLen) + "symbols"}
	}
	return nil
}
