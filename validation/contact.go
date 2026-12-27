package validation

import (
	"fmt"
	"jazz-network-api/model"
	"net/http"
	"strings"
	"unicode/utf8"
)

const (
	maxContactNameLen = 100
	maxEmailLen       = 254
)

func ValidateContactInput(input model.ContactInput) error {
	var validationErr *model.ValidationError
	add := func(field, message string) {
		if validationErr == nil {
			validationErr = &model.ValidationError{Status: http.StatusBadRequest, Code: "validation_error"}
		}
		validationErr.Fields = append(validationErr.Fields, model.FieldError{Field: field, Message: message})
	}

	first := strings.TrimSpace(input.FirstName)
	last := strings.TrimSpace(input.LastName)
	email := strings.TrimSpace(input.Email)

	if first == "" && last == "" && email == "" {
		add("contact", "needs a name or an email")
	}
	checkContactFields(add, first, last, email)

	if validationErr == nil {
		return nil
	}
	return validationErr
}

func ValidateContactUpdate(update model.ContactUpdate) error {
	var validationErr *model.ValidationError
	add := func(field, message string) { /* same as above */ }

	val := func(p *string) string {
		if p == nil {
			return ""
		}
		return strings.TrimSpace(*p)
	}
	checkContactFields(add, val(update.FirstName), val(update.LastName), val(update.Email))

	if validationErr == nil {
		return nil
	}
	return validationErr
}

// empty values are skipped: they mean "no value" (or "clear it" on update)
func checkContactFields(add func(field, message string), first, last, email string) {
	if utf8.RuneCountInString(first) > maxContactNameLen {
		add("first_name", fmt.Sprintf("must be at most %d characters", maxContactNameLen))
	}
	if utf8.RuneCountInString(last) > maxContactNameLen {
		add("last_name", fmt.Sprintf("must be at most %d characters", maxContactNameLen))
	}
	if email != "" {
		if len(email) > maxEmailLen {
			add("email", fmt.Sprintf("must be at most %d characters", maxEmailLen))
		} else if !IsValidEmail(email) {
			add("email", "wrong format")
		}
	}
}
