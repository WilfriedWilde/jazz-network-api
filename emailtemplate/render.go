package emailtemplate

import (
	"bytes"
	"fmt"
	"jazz-network-api/model"
	"text/template"
)

func Render(tpl model.EmailTemplate, data model.EmailTemplateData) (subject, body string, err error) {
	var subjectBuffer bytes.Buffer
	var bodyBuffer bytes.Buffer

	subjectTpl, err := template.New(tpl.Name).Parse(tpl.Subject)
	if err != nil {
		return "", "", fmt.Errorf("parse subject: %w", err)
	}

	bodyTpl, err := template.New(tpl.Name).Parse(tpl.Body)
	if err != nil {
		return "", "", fmt.Errorf("parse body: %w", err)
	}

	if err := subjectTpl.Execute(&subjectBuffer, data); err != nil {
		return "", "", fmt.Errorf("execute subject: %w", err)
	}

	if err := bodyTpl.Execute(&bodyBuffer, data); err != nil {
		return "", "", fmt.Errorf("execute body: %w", err)
	}

	return subjectBuffer.String(), bodyBuffer.String(), nil
}
