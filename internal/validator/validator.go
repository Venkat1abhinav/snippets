package validator

import (
	"strings"
	"unicode/utf8"
)

type Validator struct {
	FieldErrors map[string]string
}

func (v *Validator) Valid() bool {
	return len(v.FieldErrors) == 0
}

func (v *Validator) AddFields(key, value string) {
	if v.FieldErrors == nil {
		v.FieldErrors = make(map[string]string)
	}

	if _, exists := v.FieldErrors[key]; !exists {
		v.FieldErrors[key] = value
	}
}

func (v *Validator) CheckFields(ok bool, key, value string) {
	if !ok {
		v.AddFields(key, value)
	}
}

func (v *Validator) NonBlank(value string) bool {
	return strings.TrimSpace(value) != ""
}

func (v *Validator) MaxChars(value string, max int) bool {
	return utf8.RuneCountInString(value) <= max
}

func (v *Validator) PermittedInt(value int, permittedInt ...int) bool {
	for _, i := range permittedInt {
		if value == i {
			return true
		}
	}
	return false
}
