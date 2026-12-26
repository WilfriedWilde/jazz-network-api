package service

import (
	"context"
	"errors"
	"fmt"
	e "jazz-network-api/emailtemplate"
	m "jazz-network-api/middleware"
	"jazz-network-api/model"
	"jazz-network-api/repository"
	"slices"
	"strings"
	"time"
)

type EmailService struct {
	tpl             *repository.EmailTemplateRepository
	tou             *repository.TourRepository
	org             *repository.OrganizerRepository
	con             *repository.ContactRepository
	sup             *repository.SuppressionRepository
	job             *repository.EmailJobRepository
	maxEmailsPerDay int
}

func newEmailService(
	tpl *repository.EmailTemplateRepository,
	tou *repository.TourRepository,
	org *repository.OrganizerRepository,
	con *repository.ContactRepository,
	sup *repository.SuppressionRepository,
	job *repository.EmailJobRepository,
	limit int,
) *EmailService {
	return &EmailService{
		tpl:             tpl,
		tou:             tou,
		org:             org,
		con:             con,
		sup:             sup,
		job:             job,
		maxEmailsPerDay: limit,
	}
}

func (s *EmailService) SendToContacts(ctx context.Context, templateID, tourID int64, contactIDS []int64) (created []model.EmailJob, skipped []model.SkippedContact, err error) {
	user, ok := m.UserFromContext(ctx)
	if !ok {
		return nil, nil, fmt.Errorf("get user from context")
	}

	isAdmin := user.AccessLevel == adminAccessLevel

	tx, err := s.tpl.DB.BeginTx(ctx, nil)
	if err != nil {
		return nil, nil, fmt.Errorf("send emails: begin tx: %w", err)
	}
	defer tx.Rollback()

	template, err := s.tpl.GetByID(ctx, tx, user.ID, templateID)
	if err != nil {
		return nil, nil, fmt.Errorf("send emails: get template: %w", err)
	}

	tour, err := s.tou.Read(ctx, tx, tourID)
	if err != nil {
		return nil, nil, fmt.Errorf("send emails: get tour: %w", err)
	}

	if tour.UserID != user.ID && !isAdmin {
		return nil, nil, repository.ErrNotFound
	}

	contacts, err := s.con.GetByIDs(ctx, tx, user.ID, isAdmin, contactIDS)
	if err != nil {
		return nil, nil, fmt.Errorf("send emails: get contacts: %w", err)
	}

	found := make(map[int64]bool, len(contacts))
	for _, o := range contacts {
		found[o.ID] = true
	}
	for _, id := range contactIDS {
		if !found[id] {
			skipped = append(skipped, model.SkippedContact{
				ContactID: id,
				Reason:    "contact not found",
			})
		}
	}

	var addresses []string
	var organizerIDS []int64
	for _, c := range contacts {
		addr := c.Email

		if addr == "" {
			continue
		}
		addresses = append(addresses, addr)

		if !slices.Contains(organizerIDS, c.OrganizerID) {
			organizerIDS = append(organizerIDS, c.OrganizerID)
		}
	}

	suppressedList, err := s.sup.ListSuppressedEmails(ctx, tx, user.ID, addresses)
	if err != nil {
		return nil, nil, fmt.Errorf("send emails: get suppressed: %w", err)
	}

	suppressed := make(map[string]bool, len(suppressedList))
	for _, addr := range suppressedList {
		suppressed[addr] = true
	}

	countSent, err := s.job.CountJobsSince(ctx, tx, user.ID, startOfDay())
	if err != nil {
		return nil, nil, fmt.Errorf("send emails: count sent emails: %w", err)
	}

	organizers, err := s.org.GetByIDs(ctx, tx, user.ID, isAdmin, organizerIDS)
	if err != nil {
		return nil, nil, fmt.Errorf("send emails: get organizers: %w", err)
	}

	organizerByID := make(map[int64]model.Organizer)
	for _, o := range organizers {
		organizerByID[o.ID] = o
	}

	seen := make(map[string]bool, len(contacts))

	for _, c := range contacts {
		addr := c.Email

		if addr == "" {
			skipped = append(skipped, model.SkippedContact{ContactID: c.ID, Reason: "organizer doesn't have email"})
			continue
		}
		if suppressed[addr] {
			skipped = append(skipped, model.SkippedContact{ContactID: c.ID, Reason: "email suppressed"})
			continue
		}
		if seen[addr] {
			skipped = append(skipped, model.SkippedContact{ContactID: c.ID, Reason: "same email as another selected contact"})
			continue
		}

		o := organizerByID[c.OrganizerID]

		data := model.EmailTemplateData{
			SenderName:       user.Username,
			BandName:         tour.ProjectName,
			TourName:         tour.TourName,
			ContactFirstName: c.FirstName,
			ContactLastName:  c.LastName,
			VenueName:        o.Name,
			City:             o.City,
			Country:          o.Country,
			StartDate:        formatTourDate(tour.Start),
			EndDate:          formatTourDate(tour.End),
		}

		subject, body, err := e.Render(template, data)
		if err != nil {
			if errors.Is(err, e.ErrEmptyField) {
				skipped = append(skipped, model.SkippedContact{
					ContactID: c.ID,
					Reason:    "template needs a field this contact doesn't have",
				})
				continue
			}
			return nil, nil, fmt.Errorf("send emails: render template: %w", err)
		}

		job, err := s.job.CreateJob(ctx, tx, user.ID, o.ID, c.ID, model.Message{
			From:    user.Email,
			ReplyTo: user.Email,
			To:      addr,
			Subject: subject,
			Body:    body,
		})
		if err != nil {
			return nil, nil, fmt.Errorf("send emails: create job: %w", err)
		}

		seen[addr] = true
		created = append(created, job)
	}

	if countSent+len(created) > s.maxEmailsPerDay {
		return nil, nil, ErrMaxMailsPerDay
	}

	if err := tx.Commit(); err != nil {
		return nil, nil, fmt.Errorf("send emails: commit tx: %w", err)
	}

	return created, skipped, nil
}

func startOfDay() string {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Format("2006-01-02 15:04:05")
}

func formatTourDate(d string) string {
	s := strings.Split(d, "-")
	slices.Reverse(s)
	return strings.Join(s, ".")
}
