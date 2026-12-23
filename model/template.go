package model

type EmailTemplate struct {
	ID        int64
	UserID    int64
	Name      string
	Subject   string
	Body      string
	CreatedAt string
	UpdatedAt string
}
