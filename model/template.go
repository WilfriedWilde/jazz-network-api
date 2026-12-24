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

type EmailTemplateCreate struct {
	UserID  int64
	Name    string
	Subject string
	Body    string
}

type EmailTemplateUpdate struct {
	Name    *string
	Subject *string
	Body    *string
}

type EmailTemplateData struct {
	SenderName    string
	BandName      string
	TourName      string
	OrganizerName *string
	VenueName     string
	City          *string
	Country       *string
	Date          *string
}

type EmailTemplateInput struct {
	Name    string `json:"template_name"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}
