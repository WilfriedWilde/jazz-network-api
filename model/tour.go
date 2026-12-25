package model

type Tour struct {
	ID              int64            `json:"id"`
	UserID          int64            `json:"-"`
	TourName        string           `json:"tour_name"`
	ProjectName     string           `json:"project_name"`
	Start           string           `json:"start"`
	End             string           `json:"end"`
	Stops           []TourStop       `json:"stops"`
	ContactAttempts []ContactAttempt `json:"contact_attempts"`
	ConfirmedGigs   int              `json:"confirmed_gigs"`
}

type TourInput struct {
	TourName    string `json:"tour_name"`
	ProjectName string `json:"project_name"`
	Start       string `json:"start"`
	End         string `json:"end"`
}

type TourUpdate struct {
	TourName    *string `json:"tour_name"`
	ProjectName *string `json:"project_name"`
	Start       *string `json:"start"`
	End         *string `json:"end"`
}

type TourCreate struct {
	UserID      int64
	TourName    string
	ProjectName string
	Start       string
	End         string
}
