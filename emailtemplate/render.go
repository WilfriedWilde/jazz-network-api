package emailtemplate

import (
	"bytes"
	"errors"
	"fmt"
	"jazz-network-api/model"
	"strings"
	"text/template"
)

var ErrNilField = errors.New("template uses an empty optional field")

var singleLine = strings.NewReplacer("\r", " ", "\n", " ")

func Render(tpl model.EmailTemplate, data model.EmailTemplateData) (subject, body string, err error) {
	subject, err = renderPart("subject", tpl.Name, tpl.Subject, data)
	if err != nil {
		return "", "", err
	}

	body, err = renderPart("body", tpl.Name, tpl.Body, data)
	if err != nil {
		return "", "", err
	}

	subject = strings.TrimSpace(singleLine.Replace(subject))

	return subject, body, nil
}

func renderPart(part, name, text string, data model.EmailTemplateData) (string, error) {
	t, err := template.New(name).Parse(text)
	if err != nil {
		return "", fmt.Errorf("parse %s: %w", part, err)
	}

	var buf bytes.Buffer
	if err := t.Execute(&buf, data); err != nil {
		return "", fmt.Errorf("execute %s: %w", part, err)
	}

	out := buf.String()
	if n := strings.Count(out, "<nil>"); n > 0 {
		return "", fmt.Errorf("%s contains %d nil field(s): %w", part, n, ErrNilField)
	}

	return out, nil
}
