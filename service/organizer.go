package service

import (
	"context"
	"fmt"
	m "jazz-network-api/middleware"
	"jazz-network-api/model"
	"jazz-network-api/repository"
	"jazz-network-api/validation"
)

type OrganizerService struct {
	org *repository.OrganizerRepository
	con *repository.ContactRepository
}

func NewOrganizerService(org *repository.OrganizerRepository, con *repository.ContactRepository) *OrganizerService {
	return &OrganizerService{
		org: org,
		con: con,
	}
}

func (s *OrganizerService) Read(ctx context.Context, organizerID int64) (model.Organizer, error) {
	user, ok := m.UserFromContext(ctx)
	if !ok {
		return model.Organizer{}, fmt.Errorf("get user from context")
	}

	isAdmin := user.AccessLevel == adminAccessLevel

	organizer, err := s.org.Read(ctx, s.org.DB, organizerID, user.ID, isAdmin)
	if err != nil {
		return model.Organizer{}, convertToServiceError("read", "organizer", err)
	}

	list := []model.Organizer{organizer}
	if err := s.attachContacts(ctx, s.con.DB, user.ID, isAdmin, list); err != nil {
		return model.Organizer{}, convertToServiceError("attach contacts", "organizer", err)
	}

	return list[0], nil
}

func (s *OrganizerService) ReadAll(ctx context.Context) ([]model.Organizer, error) {
	user, ok := m.UserFromContext(ctx)
	if !ok {
		return nil, fmt.Errorf("get user from context")
	}

	isAdmin := user.AccessLevel == adminAccessLevel

	organizers, err := s.org.ReadAll(ctx, s.org.DB, user.ID, isAdmin)
	if err != nil {
		return nil, convertToServiceError("read all", "organizers", err)
	}

	if err := s.attachContacts(ctx, s.con.DB, user.ID, isAdmin, organizers); err != nil {
		return nil, convertToServiceError("attach contacts", "organizer", err)
	}

	return organizers, nil
}

func (s *OrganizerService) Create(ctx context.Context, input model.OrganizerInput) (model.Organizer, error) {
	user, ok := m.UserFromContext(ctx)
	if !ok {
		return model.Organizer{}, fmt.Errorf("get user from context")
	}

	isAdmin := user.AccessLevel == adminAccessLevel

	if err := validation.ValidateOrganizerInput(ctx, s.con, user.ID, isAdmin, input); err != nil {
		return model.Organizer{}, err
	}

	tx, err := s.org.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.Organizer{}, fmt.Errorf("begin tx create organizer: %w", err)
	}
	defer tx.Rollback()

	createOrganizer := input.ToOrganizerCreate()
	if !isAdmin {
		createOrganizer.UserID = &user.ID
	}

	organizer, err := s.org.Create(ctx, tx, createOrganizer)
	if err != nil {
		return model.Organizer{}, convertToServiceError("create", "organizer", err)
	}

	organizer.Contacts = make([]model.Contact, 0, len(input.Contacts))
	for _, c := range input.Contacts {
		contact, err := s.con.Create(ctx, tx, user.ID, isAdmin, model.ContactCreate{
			OrganizerID: organizer.ID,
			FirstName:   c.FirstName,
			LastName:    c.LastName,
			Email:       c.Email,
		})
		if err != nil {
			return model.Organizer{}, convertToServiceError("create", "contact", err)
		}

		organizer.Contacts = append(organizer.Contacts, contact)
	}

	if err := tx.Commit(); err != nil {
		return model.Organizer{}, fmt.Errorf("commit create organizer: %w", err)
	}

	return organizer, nil
}

func (s *OrganizerService) Delete(ctx context.Context, organizerID int64, force bool) error {
	user, ok := m.UserFromContext(ctx)
	if !ok {
		return fmt.Errorf("get user from context")
	}
	isAdmin := user.AccessLevel == adminAccessLevel

	tx, err := s.org.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx delete organizer: %w", err)
	}
	defer tx.Rollback()

	allowed, err := s.org.CanModify(ctx, tx, organizerID, user.ID, isAdmin)
	if err != nil {
		return convertToServiceError("check ownership", "organizer", err)
	}
	if !allowed {
		return ErrNotFound
	}

	// other users' tours block the deletion, whatever `force` says
	others, err := s.org.CountOtherUsersTourStops(ctx, tx, organizerID, user.ID)
	if err != nil {
		return convertToServiceError("count", "other users' tour_stops (organizer)", err)
	}
	if others > 0 {
		return ErrOrganizerInUse
	}

	// the user's own tour stops: need `force`, and only these are cleaned up
	tourStopIDs, err := s.org.ReadOwnTourStopIDsByOrganizerID(ctx, tx, organizerID, user.ID)
	if err != nil {
		return convertToServiceError("read", "tour_stops IDs by organizer ID", err)
	}

	if len(tourStopIDs) > 0 {
		if !force {
			return ErrOrganizerConflict
		}

		if err := s.org.ResetOrganizerTourStops(ctx, tx, tourStopIDs); err != nil {
			return convertToServiceError("update", "tour_stops (organizer)", err)
		}
		if err := s.org.DeleteOrganizerContactTourStops(ctx, tx, tourStopIDs); err != nil {
			return convertToServiceError("delete", "contact_tour_stops by tour_stops IDs (organizer)", err)
		}
		if err := s.org.DeleteOrganizerTourStopFinances(ctx, tx, tourStopIDs); err != nil {
			return convertToServiceError("delete", "tour_stop_finances by tour_stops IDs (organizer)", err)
		}
		if err := s.org.DeleteOrganizerTravels(ctx, tx, tourStopIDs); err != nil {
			return convertToServiceError("delete", "travels by tour_stops IDs (organizer)", err)
		}
		if err := s.org.DeleteOrganizerAccommodations(ctx, tx, tourStopIDs); err != nil {
			return convertToServiceError("delete", "accommodations by tour_stops IDs (organizer)", err)
		}
	}

	if err := s.org.Delete(ctx, tx, organizerID, user.ID, isAdmin); err != nil {
		return convertToServiceError("delete", "organizer", err)
	}

	return tx.Commit()
}

func (s *OrganizerService) Update(ctx context.Context, id int64, update model.OrganizerUpdate) (model.Organizer, error) {
	user, ok := m.UserFromContext(ctx)
	if !ok {
		return model.Organizer{}, fmt.Errorf("get user from context")
	}
	isAdmin := user.AccessLevel == adminAccessLevel

	if err := validation.ValidateOrganizerUpdate(update); err != nil {
		return model.Organizer{}, err
	}

	tx, err := s.org.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.Organizer{}, fmt.Errorf("begin tx update organizer: %w", err)
	}
	defer tx.Rollback()

	organizer, err := s.org.Update(ctx, tx, id, user.ID, isAdmin, update)
	if err != nil {
		return model.Organizer{}, convertToServiceError("update", "organizer", err)
	}

	list := []model.Organizer{organizer}
	if err := s.attachContacts(ctx, tx, user.ID, isAdmin, list); err != nil {
		return model.Organizer{}, convertToServiceError("attach contacts", "organizer", err)
	}

	if err := tx.Commit(); err != nil {
		return model.Organizer{}, fmt.Errorf("commit update organizer: %w", err)
	}

	return list[0], nil
}

func (s *OrganizerService) attachContacts(ctx context.Context, db repository.DBTX, userID int64, isAdmin bool, organizers []model.Organizer) error {
	organizerIDS := make([]int64, len(organizers))
	for i, o := range organizers {
		organizerIDS[i] = o.ID
	}

	contacts, err := s.con.ListByOrganizers(ctx, db, userID, isAdmin, organizerIDS)
	if err != nil {
		return fmt.Errorf("attach organizers: %w", err)
	}

	byOrganizerIDS := make(map[int64][]model.Contact, len(organizers))
	for _, c := range contacts {
		byOrganizerIDS[c.OrganizerID] = append(byOrganizerIDS[c.OrganizerID], c)
	}

	for i, o := range organizers {
		organizers[i].Contacts = byOrganizerIDS[o.ID]
		if organizers[i].Contacts == nil {
			organizers[i].Contacts = []model.Contact{}
		}
	}

	return nil
}
