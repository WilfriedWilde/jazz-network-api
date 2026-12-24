package emailtemplate

import (
	"bytes"
	"jazz-network-api/model"
	"text/template"
)

func Render(tpl model.EmailTemplate, data model.EmailTemplateData) (subject, body string, err error) {
	var subjectBuffer bytes.Buffer
	var bodyBuffer bytes.Buffer

	subjectTpl, err := template.New(tpl.Name).Parse(tpl.Subject)
	if err != nil {
		return "", "", err
	}

	bodyTpl, err := template.New(tpl.Name).Parse(tpl.Body)
	if err != nil {
		return "", "", err
	}

	if err := subjectTpl.Execute(&subjectBuffer, data); err != nil {
		return "", "", err
	}

	if err := bodyTpl.Execute(&bodyBuffer, data); err != nil {
		return "", "", err
	}

	return subjectBuffer.String(), bodyBuffer.String(), nil
}
