package model

import "context"

type Message struct {
	From    string
	ReplyTo string
	To      string
	Subject string
	Body    string
}

type Sender interface {
	Send(ctx context.Context, msg Message) (providerID string, err error)
}

type TemporaryError struct {
	Err error
}

func (e TemporaryError) Error() string {
	return "temporary: " + e.Err.Error()
}
func (e TemporaryError) Unwrap() error {
	return e.Err
}

type PermanentError struct {
	Err error
}

func (e PermanentError) Error() string {
	return "permanent: " + e.Err.Error()
}
func (e PermanentError) Unwrap() error {
	return e.Err
}
