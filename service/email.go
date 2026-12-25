package service

import (
	"context"
	"errors"
	"fmt"
	e "jazz-network-api/emailtemplate"
	m "jazz-network-api/middleware"
	"jazz-network-api/model"
	"jazz-network-api/repository"
	"strings"
	"time"
)

type EmailService struct {
	tpl             *repository.EmailTemplateRepository
	tou             *repository.TourRepository
	org             *repository.OrganizerRepository
	sup             *repository.SuppressionRepository
	job             *repository.EmailJobRepository
	maxEmailsPerDay int
}

func newEmailService(
	tpl *repository.EmailTemplateRepository,
	tou *repository.TourRepository,
	org *repository.OrganizerRepository,
	sup *repository.SuppressionRepository,
	job *repository.EmailJobRepository,
	limit int,
) *EmailService {
	return &EmailService{
		tpl:             tpl,
		tou:             tou,
		org:             org,
		sup:             sup,
		job:             job,
		maxEmailsPerDay: limit,
	}
}

func (s *EmailService) SendToOrganizers(ctx context.Context, templateID, tourID int64, organizerIDS []int64) (created []model.EmailJob, skipped []model.SkippedOrganizer, err error) {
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

	organizers, err := s.org.GetByIDs(ctx, tx, user.ID, isAdmin, organizerIDS)
	if err != nil {
		return nil, nil, fmt.Errorf("send emails: get organizers: %w", err)
	}

	found := make(map[int64]bool, len(organizers))
	for _, o := range organizers {
		found[o.ID] = true
	}
	for _, id := range organizerIDS {
		if !found[id] {
			skipped = append(skipped, model.SkippedOrganizer{
				OrganizerID: id,
				Reason:      "organizer not found",
			})
		}
	}

	emailOf := make(map[int64]string, len(organizers))
	var addresses []string
	for _, o := range organizers {
		addr := firstEmailOf(o.Emails)
		if addr == "" {
			continue
		}
		emailOf[o.ID] = addr
		addresses = append(addresses, addr)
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

	seen := make(map[string]bool, len(organizers))

	for _, o := range organizers {
		addr := emailOf[o.ID]

		if addr == "" {
			skipped = append(skipped, model.SkippedOrganizer{OrganizerID: o.ID, Reason: "organizer doesn't have email"})
			continue
		}
		if suppressed[addr] {
			skipped = append(skipped, model.SkippedOrganizer{OrganizerID: o.ID, Reason: "email suppressed"})
			continue
		}
		if seen[addr] {
			skipped = append(skipped, model.SkippedOrganizer{OrganizerID: o.ID, Reason: "same email as another selected organizer"})
			continue
		}

		data := model.EmailTemplateData{
			SenderName:    user.Username,
			BandName:      tour.ProjectName,
			TourName:      tour.TourName,
			OrganizerName: optional(o.ContactPersons),
			VenueName:     o.Name,
			City:          optional(o.City),
			Country:       optional(o.Country),
			Date:          nil,
		}

		subject, body, err := e.Render(template, data)
		if err != nil {
			if errors.Is(err, e.ErrNilField) {
				skipped = append(skipped, model.SkippedOrganizer{
					OrganizerID: o.ID,
					Reason:      "template needs a field this organizer doesn't have",
				})
				continue
			}
			return nil, nil, fmt.Errorf("send emails: render template: %w", err)
		}

		job, err := s.job.CreateJob(ctx, tx, user.ID, o.ID, model.Message{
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

func optional(s string) *string {
	s = strings.TrimSpace(s)
	if s == "" {
		return nil
	}
	return &s
}

func firstEmailOf(s string) string {
	return strings.ToLower(strings.TrimSpace(strings.Split(s, ";")[0]))
}

func startOfDay() string {
	now := time.Now().UTC()
	return time.Date(now.Year(), now.Month(), now.Day(), 0, 0, 0, 0, time.UTC).Format("2006-01-02 15:04:05")
}
