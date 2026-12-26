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

func NewOrganizerService(r *repository.OrganizerRepository) *OrganizerService {
	return &OrganizerService{org: r}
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

	if err := s.attachContacts(ctx, s.con.DB, user.ID, isAdmin, []model.Organizer{organizer}); err != nil {
		convertToServiceError("attach contacts", "organizer", err)
	}

	return organizer, nil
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
		convertToServiceError("attach contacts", "organizer", err)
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
			return model.Organizer{}, fmt.Errorf("create contact: %w", err)
		}

		organizer.Contacts = append(organizer.Contacts, contact)
	}

	if err := tx.Commit(); err != nil {
		return model.Organizer{}, fmt.Errorf("commit create organizer: %w", err)
	}

	return organizer, nil
}

func (s *OrganizerService) Delete(ctx context.Context, organizerID int64, force bool) error {
	tx, err := s.org.DB.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("begin tx delete organizer: %w", err)
	}
	defer tx.Rollback()

	// check if organizer is referenced by tour_stop
	tourStopIDs, err := s.org.ReadTourStopIDsByOrganizerID(ctx, tx, organizerID)
	if err != nil {
		return convertToServiceError("read", "tour_stops IDs by organizer ID", err)
	}

	if len(tourStopIDs) > 0 {
		// on delete force:
		// reset referencing tour_stops to organizer_id = NULL and type = free_day
		// delete tour_stop referencers: contact_tour_stops, tour_stop_finances, travels and accommodations
		if force {
			if err := s.org.ResetOrganizerTourStops(ctx, tx, tourStopIDs); err != nil {
				return convertToServiceError("update", "tour_stops (organizer)", err)
			}

			if err := s.org.DeleteOrganizerContactTourStops(ctx, tx, tourStopIDs); err != nil {
				return convertToServiceError("delete", "tour_stop_finances by tour_stops IDs (organizer)", err)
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
		} else {
			return ErrOrganizerConflict
		}

	}

	// delete organizer
	if err := s.org.Delete(ctx, tx, organizerID); err != nil {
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

	if err := validation.ValidateOrganizerUpdate(ctx, s.con, user.ID, isAdmin, update); err != nil {
		return model.Organizer{}, err
	}

	tx, err := s.org.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.Organizer{}, fmt.Errorf("begin tx update organizer: %w", err)
	}
	defer tx.Rollback()

	exists, err := s.org.Exists(ctx, tx, id)
	if err != nil {
		return model.Organizer{}, convertToServiceError("check existence", "organizer", err)
	}

	if !exists {
		return model.Organizer{}, ErrNotFound
	}

	organizer, err := s.org.Update(ctx, tx, id, update)
	if err != nil {
		return model.Organizer{}, convertToServiceError("update", "organizer", err)
	}

	organizer.Contacts = make([]model.Contact, 0, len(update.Contacts))

	if update.Contacts != nil {
		for i, c := range update.Contacts {
			contact, err := s.con.Update(ctx, tx, c)
			if err != nil {
				return model.Organizer{}, convertToServiceError("update", "contact", err)
			}

			organizer.Contacts[i] = contact
		}
	}

	if err := tx.Commit(); err != nil {
		return model.Organizer{}, fmt.Errorf("commit update organizer: %w", err)
	}

	return organizer, nil
}

func (s *OrganizerService) attachContacts(ctx context.Context, db repository.DBTX, userID int64, isAdmin bool, organizers []model.Organizer) error {
	organizerIDS := make([]int64, 0, len(organizers))
	for i, o := range organizers {
		organizers[i].Contacts = make([]model.Contact, 0)
		organizerIDS[i] = o.ID
	}

	contacts, err := s.con.ListByOrganizers(ctx, db, userID, isAdmin, organizerIDS)
	if err != nil {
		return fmt.Errorf("attach organizers: %w", err)
	}

	byOrganizerIDS := make(map[int64]model.Contact)
	for _, c := range contacts {
		byOrganizerIDS[c.OrganizerID] = c
	}

	for i, o := range organizers {
		organizers[i].Contacts = append(organizers[i].Contacts, byOrganizerIDS[o.ID])
	}

	return nil
}
