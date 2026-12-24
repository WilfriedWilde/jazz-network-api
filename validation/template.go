package validation

import (
	"errors"
	"fmt"
	e "jazz-network-api/emailtemplate"
	"jazz-network-api/model"
	"net/http"
	"strings"
	"unicode/utf8"
)

const (
	maxNameLen    = 100
	maxSubjectLen = 200
	maxBodyBytes  = 10_000
)

func ptr[T any](v T) *T {
	return &v
}

func ValidateTemplate(input model.EmailTemplateInput) error {
	var validationErr *model.ValidationError

	addFieldErr := func(field, message string) {
		if validationErr == nil {
			validationErr = &model.ValidationError{
				Status: http.StatusBadRequest,
				Code:   "validation_error",
			}
		}

		validationErr.Fields = append(validationErr.Fields, model.FieldError{
			Field:   field,
			Message: message,
		})
	}

	// template_name required
	input.Name = strings.TrimSpace(input.Name)
	if input.Name == "" {
		addFieldErr("template_name", "required")
	} else if utf8.RuneCountInString(input.Name) > maxNameLen {
		addFieldErr("template_name", fmt.Sprintf("must be at most %d characters", maxNameLen))
	}

	// subject required
	input.Subject = strings.TrimSpace(input.Subject)
	if input.Subject == "" {
		addFieldErr("subject", "required")
	} else if utf8.RuneCountInString(input.Subject) > maxSubjectLen {
		addFieldErr("subject", fmt.Sprintf("must be at most %d characters", maxSubjectLen))
	}

	// body required
	input.Body = strings.TrimSpace(input.Body)
	if input.Body == "" {
		addFieldErr("body", "required")
	} else if len(input.Body) > maxBodyBytes {
		addFieldErr("body", fmt.Sprintf("must be at most %d bytes", maxBodyBytes))
	}

	// should parse and render
	dummyData := model.EmailTemplateData{
		SenderName:    "a",
		BandName:      "b",
		TourName:      "c",
		OrganizerName: ptr("d"),
		VenueName:     "e",
		City:          ptr("f"),
		Country:       ptr("g"),
		Date:          ptr("h"),
	}

	dummyDataNil := model.EmailTemplateData{
		SenderName:    "a",
		BandName:      "b",
		TourName:      "c",
		OrganizerName: nil,
		VenueName:     "e",
		City:          nil,
		Country:       nil,
		Date:          nil,
	}

	if validationErr == nil {
		tpl := model.EmailTemplate{
			Name:    input.Name,
			Subject: input.Subject,
			Body:    input.Body,
		}

		if _, _, err := e.Render(tpl, dummyData); err != nil {
			addFieldErr("template", err.Error())
		}

		if _, _, err := e.Render(tpl, dummyDataNil); err != nil {
			if errors.Is(err, e.ErrNilField) {
				addFieldErr("template", "optional fields (organizer name, city, country, date) must be wrapped in {{ if }}: "+err.Error())
			} else {
				addFieldErr("template", err.Error())
			}
		}
	}

	if validationErr == nil {
		return nil
	}

	return validationErr
}
