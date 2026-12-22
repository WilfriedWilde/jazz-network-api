package mailer

import (
	"context"
	"errors"
	"jazz-network-api/model"
	"net/smtp"
	"net/textproto"
	"strconv"
	"time"
)

type SMTPSender struct {
	Addr string
	Auth smtp.Auth
}

func (s SMTPSender) Send(ctx context.Context, m model.Message) (string, error) {
	if err := smtp.SendMail(s.Addr, s.Auth, m.From, []string{m.To}, buildMsg(m)); err != nil {
		return "", classifyMailerError(err)
	}

	return "", nil
}

func buildMsg(m model.Message) []byte {
	const blankLine = "\r\n"

	headers := "From: " + m.From + blankLine +
		"To: " + m.To + blankLine +
		"Subject: " + m.Subject + blankLine +
		"Date: " + time.Now().Format(time.RFC1123Z) + blankLine +
		"Message-ID: <" + strconv.FormatInt(time.Now().UnixNano(), 10) + "@gmail.com>" + blankLine +
		"MIME-Version: 1.0" + blankLine +
		"Content-Type: text/plain; charset=UTF-8" + blankLine

	return []byte(headers + blankLine + m.Body + blankLine)
}

func classifyMailerError(err error) error {
	var tpError *textproto.Error

	if errors.As(err, &tpError) {
		if tpError.Code >= 400 && tpError.Code < 500 {
			return model.TemporaryError{Err: err}
		}
		return model.PermanentError{Err: err}
	}

	return model.TemporaryError{Err: err}
}
