package model

type EmailTemplate struct {
	ID        int64  `json:"id"`
	UserID    int64  `json:"-"`
	Name      string `json:"name"`
	Subject   string `json:"subject"`
	Body      string `json:"body"`
	CreatedAt string `json:"created_at"`
	UpdatedAt string `json:"updated_at"`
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
	SenderName       string
	BandName         string
	TourName         string
	ContactFirstName string
	ContactLastName  string
	VenueName        string
	City             string
	Country          string
	StartDate        string
	EndDate          string
}

type EmailTemplateInput struct {
	Name    string `json:"name"`
	Subject string `json:"subject"`
	Body    string `json:"body"`
}
