package service

import (
	"context"
	"errors"
	"fmt"
	"strings"

	m "jazz-network-api/middleware"
	"jazz-network-api/model"
	"jazz-network-api/repository"
	"jazz-network-api/validation"
)

type EmailTemplateService struct {
	repo *repository.EmailTemplateRepository
}

func NewEmailTemplateService(r *repository.EmailTemplateRepository) *EmailTemplateService {
	return &EmailTemplateService{repo: r}
}

func (s *EmailTemplateService) Create(ctx context.Context, input model.EmailTemplateInput) (model.EmailTemplate, error) {
	user, ok := m.UserFromContext(ctx)
	if !ok {
		return model.EmailTemplate{}, fmt.Errorf("get user from context")
	}

	input.Name = strings.TrimSpace(input.Name)
	input.Subject = strings.TrimSpace(input.Subject)
	input.Body = strings.TrimSpace(input.Body)

	if err := validation.ValidateTemplate(input); err != nil {
		return model.EmailTemplate{}, err
	}

	t, err := s.repo.Create(ctx, s.repo.DB, model.EmailTemplateCreate{
		UserID:  user.ID,
		Name:    input.Name,
		Subject: input.Subject,
		Body:    input.Body,
	})
	if err != nil {
		return model.EmailTemplate{}, mapTemplateErr(err)
	}

	return t, nil
}

func (s *EmailTemplateService) Get(ctx context.Context, id int64) (model.EmailTemplate, error) {
	user, ok := m.UserFromContext(ctx)
	if !ok {
		return model.EmailTemplate{}, fmt.Errorf("get user from context")
	}

	t, err := s.repo.GetByID(ctx, s.repo.DB, user.ID, id)
	if err != nil {
		return model.EmailTemplate{}, mapTemplateErr(err)
	}
	return t, nil
}

func (s *EmailTemplateService) List(ctx context.Context) ([]model.EmailTemplate, error) {
	user, ok := m.UserFromContext(ctx)
	if !ok {
		return nil, fmt.Errorf("get user from context")
	}

	list, err := s.repo.List(ctx, s.repo.DB, user.ID)
	if err != nil {
		return nil, mapTemplateErr(err)
	}
	if list == nil {
		list = []model.EmailTemplate{}
	}
	return list, nil
}

func (s *EmailTemplateService) Update(ctx context.Context, id int64, u model.EmailTemplateUpdate) (model.EmailTemplate, error) {
	user, ok := m.UserFromContext(ctx)
	if !ok {
		return model.EmailTemplate{}, fmt.Errorf("get user from context")
	}

	trim(u.Name)
	trim(u.Subject)
	trim(u.Body)

	tx, err := s.repo.DB.BeginTx(ctx, nil)
	if err != nil {
		return model.EmailTemplate{}, err
	}
	defer tx.Rollback()

	cur, err := s.repo.GetByID(ctx, tx, user.ID, id)
	if err != nil {
		return model.EmailTemplate{}, mapTemplateErr(err)
	}

	merged := model.EmailTemplateInput{Name: cur.Name, Subject: cur.Subject, Body: cur.Body}
	if u.Name != nil {
		merged.Name = *u.Name
	}
	if u.Subject != nil {
		merged.Subject = *u.Subject
	}
	if u.Body != nil {
		merged.Body = *u.Body
	}

	if err := validation.ValidateTemplate(merged); err != nil {
		return model.EmailTemplate{}, err
	}

	updated, err := s.repo.Update(ctx, tx, u, user.ID, id)
	if err != nil {
		return model.EmailTemplate{}, mapTemplateErr(err)
	}

	if err := tx.Commit(); err != nil {
		return model.EmailTemplate{}, err
	}

	return updated, nil
}

func (s *EmailTemplateService) Delete(ctx context.Context, id int64) error {
	user, ok := m.UserFromContext(ctx)
	if !ok {
		return fmt.Errorf("get user from context")
	}

	return mapTemplateErr(s.repo.Delete(ctx, s.repo.DB, user.ID, id))
}

func trim(p *string) {
	if p != nil {
		*p = strings.TrimSpace(*p)
	}
}

func mapTemplateErr(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, repository.ErrNotFound):
		return ErrNotFound
	case errors.Is(err, repository.ErrDuplicate):
		return ErrDuplicate
	case errors.Is(err, repository.ErrNothingToUpdate):
		return ErrNothingToUpdate
	}
	return err
}
