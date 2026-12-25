package model

type EmailJob struct {
	ID                int64
	UserID            int64
	OrganizerID       int64
	ContactID         int64
	ToEmail           string
	Subject           string
	Body              string
	Status            string
	Error             *string
	ProviderMessageID *string
	Attempts          int
	NextAttemptAt     string
	CreatedAt         string
	UpdatedAt         string
}
