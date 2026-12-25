package model

type Contact struct {
	ID          int64
	OrganizerID int64
	FirstName   string
	LastName    string
	Email       string
}

type ContactCreate struct {
	OrganizerID int64
	FirstName   string
	LastName    string
	Email       string
}
