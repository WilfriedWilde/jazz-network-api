package service

import (
	"context"
	"fmt"
	m "jazz-network-api/middleware"
	"jazz-network-api/model"
	"jazz-network-api/repository"
	"jazz-network-api/validation"
	"net/http"
	"strings"
)

type ContactService struct {
	repo *repository.ContactRepository
}

func NewContactService(r *repository.ContactRepository) *ContactService {
	return &ContactService{repo: r}
}

func (s *ContactService) Create(ctx context.Context, input model.ContactInput) (model.Contact, error) {
	user, ok := m.UserFromContext(ctx)
	if !ok {
		return model.Contact{}, fmt.Errorf("get user from context")
	}

	isAdmin := user.AccessLevel == adminAccessLevel

	input.FirstName = strings.TrimSpace(input.FirstName)
	input.LastName = strings.TrimSpace(input.LastName)
	input.Email = strings.TrimSpace(input.Email)

	if err := validation.ValidateContactInput(input); err != nil {
		return model.Contact{}, err
	}

	t, err := s.repo.Create(ctx, s.repo.DB, user.ID, isAdmin, model.ContactCreate{
		OrganizerID: input.OrganizerID,
		FirstName:   input.FirstName,
		LastName:    input.LastName,
		Email:       input.Email,
	})
	if err != nil {
		return model.Contact{}, mapTemplateErr(err)
	}

	return t, nil
}

func (s *ContactService) Update(ctx context.Context, id int64, u model.ContactUpdate) (model.Contact, error) {
	user, ok := m.UserFromContext(ctx)
	if !ok {
		return model.Contact{}, fmt.Errorf("get user from context")
	}
	isAdmin := user.AccessLevel == adminAccessLevel

	trim(u.FirstName)
	trim(u.LastName)
	trim(u.Email)

	if err := validation.ValidateContactUpdate(u); err != nil {
		return model.Contact{}, err
	}

	tx, err := s.repo.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.Contact{}, fmt.Errorf("begin tx update contact: %w", err)
	}
	defer tx.Rollback()

	cur, err := s.repo.Get(ctx, tx, user.ID, isAdmin, id)
	if err != nil {
		return model.Contact{}, convertToServiceError("read", "contact", err)
	}

	first, last, email := cur.FirstName, cur.LastName, cur.Email
	if u.FirstName != nil {
		first = *u.FirstName
	}
	if u.LastName != nil {
		last = *u.LastName
	}
	if u.Email != nil {
		email = *u.Email
	}
	if first == "" && last == "" && email == "" {
		return model.Contact{}, &model.ValidationError{
			Status: http.StatusBadRequest,
			Code:   "validation_error",
			Fields: []model.FieldError{{Field: "contact", Message: "needs a name or an email"}},
		}
	}

	updated, err := s.repo.Update(ctx, tx, user.ID, isAdmin, id, u)
	if err != nil {
		return model.Contact{}, convertToServiceError("update", "contact", err)
	}

	if err := tx.Commit(); err != nil {
		return model.Contact{}, fmt.Errorf("commit update contact: %w", err)
	}

	return updated, nil
}

func (s *ContactService) Delete(ctx context.Context, id int64) error {
	user, ok := m.UserFromContext(ctx)
	if !ok {
		return fmt.Errorf("get user from context")
	}

	isAdmin := user.AccessLevel == adminAccessLevel

	return mapTemplateErr(s.repo.Delete(ctx, s.repo.DB, user.ID, isAdmin, id))
}
