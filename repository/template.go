package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"jazz-network-api/model"
	"strings"

	"github.com/mattn/go-sqlite3"
)

const (
	templateColumns = `id, user_id, name, subject,
		body, created_at, updated_at`

	createTemplateQuery = `
		INSERT INTO email_templates(user_id, name, subject, body)
		VALUES (?, ?, ?, ?)
		RETURNING ` + templateColumns

	getTemplateByIDQuery = `
		SELECT ` + templateColumns + `
		FROM email_templates
		WHERE user_id = ? AND id = ?
	`

	listTemplatesQuery = `
		SELECT ` + templateColumns + `
		FROM email_templates
		WHERE user_id = ?
		ORDER BY name
	`

	updateTemplateQuery = `
		UPDATE email_templates
		SET %s
		WHERE user_id = ? and id = ?
		RETURNING ` + templateColumns

	deleteTemplateQuery = `
		DELETE FROM email_templates
		WHERE user_id = ? AND id = ?
	`
)

type rowScanner interface {
	Scan(dest ...any) error
}

type EmailTemplateRepository struct {
	DB *sql.DB
}

func NewEmailTemplateRepository(db *sql.DB) *EmailTemplateRepository {
	return &EmailTemplateRepository{DB: db}
}

func (r *EmailTemplateRepository) Create(ctx context.Context, db DBTX, t model.EmailTemplateCreate) (model.EmailTemplate, error) {
	return scanEmailTemplate(db.QueryRowContext(ctx, createTemplateQuery, t.UserID, t.Name, t.Subject, t.Body))
}

func (r *EmailTemplateRepository) GetByID(ctx context.Context, db DBTX, userID, id int64) (model.EmailTemplate, error) {
	return scanEmailTemplate(db.QueryRowContext(ctx, getTemplateByIDQuery, userID, id))
}

func (r *EmailTemplateRepository) List(ctx context.Context, db DBTX, userID int64) ([]model.EmailTemplate, error) {
	var templates []model.EmailTemplate

	rows, err := db.QueryContext(ctx, listTemplatesQuery, userID)
	if err != nil {
		return nil, fmt.Errorf("list email templates: %w", err)
	}

	for rows.Next() {
		t, err := scanEmailTemplate(rows)
		if err != nil {
			return nil, fmt.Errorf("scan email template: %w", err)
		}
		templates = append(templates, t)
	}
	if rows.Err() != nil {
		return nil, fmt.Errorf("iterate email templates: %w", err)
	}

	return templates, nil
}

func (r *EmailTemplateRepository) Update(ctx context.Context, db DBTX, t model.EmailTemplateUpdate, userID, id int64) (model.EmailTemplate, error) {
	var placeholders []string
	var args []any

	addColumnValue := func(col string, val any) {
		placeholders = append(placeholders, col+" = ?")
		args = append(args, val)
	}

	if t.Name != nil {
		addColumnValue("name", *t.Name)
	}

	if t.Subject != nil {
		addColumnValue("subject", *t.Subject)
	}

	if t.Body != nil {
		addColumnValue("body", *t.Body)
	}

	if len(args) == 0 {
		return model.EmailTemplate{}, ErrNothingToUpdate
	}

	placeholders = append(placeholders, "updated_at = CURRENT_TIMESTAMP")
	query := fmt.Sprintf(updateTemplateQuery, strings.Join(placeholders, ", "))

	return scanEmailTemplate(db.QueryRowContext(ctx, query, append(args, userID, id)...))
}

func (r *EmailTemplateRepository) Delete(ctx context.Context, db DBTX, userID, id int64) error {
	result, err := db.ExecContext(ctx, deleteTemplateQuery, userID, id)
	if err != nil {
		return fmt.Errorf("delete email template: %w", err)
	}

	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete email template (rows affected): %w", err)
	}

	if n == 0 {
		return ErrNotFound
	}

	return nil
}

func scanEmailTemplate(row rowScanner) (model.EmailTemplate, error) {
	var t model.EmailTemplate

	err := row.Scan(
		&t.ID, &t.UserID, &t.Name, &t.Subject,
		&t.Body, &t.CreatedAt, &t.UpdatedAt,
	)

	return t, mapTemplateErr(err)
}

func mapTemplateErr(err error) error {
	if err == nil {
		return nil
	}

	if errors.Is(err, sql.ErrNoRows) {
		return ErrNotFound
	}

	var se sqlite3.Error
	if errors.As(err, &se) && se.ExtendedCode == sqlite3.ErrConstraintUnique {
		return ErrDuplicate
	}

	return err
}
