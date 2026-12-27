package model

type Contact struct {
	ID          int64  `json:"id"`
	OrganizerID int64  `json:"organizer_id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
}

type ContactCreate struct {
	OrganizerID int64
	FirstName   string
	LastName    string
	Email       string
}

type ContactInput struct {
	OrganizerID int64  `json:"organizer_id"`
	FirstName   string `json:"first_name"`
	LastName    string `json:"last_name"`
	Email       string `json:"email"`
}

type ContactUpdate struct {
	ID          int64   `json:"id"`
	OrganizerID int64   `json:"organizer_id"`
	FirstName   *string `json:"first_name"`
	LastName    *string `json:"last_name"`
	Email       *string `json:"email"`
}
