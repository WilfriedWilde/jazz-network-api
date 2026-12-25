package repository

import (
	"context"
	"database/sql"
	"fmt"
	"jazz-network-api/model"
)

const (
	contactColumns = "id, organizer_id, first_name, last_name, email"

	createContactQuery = `
		INSERT INTO contacts(organizer_id, first_name, last_name, email)
		VALUES (?, ?, ?, ?)
		RETURNING ` + contactColumns

	getContactQuery = `
		SELECT ` + contactColumns + `
		FROM contacts
		WHERE id = ?
	`

	getContactByIDsQuery = `
		SELECT ` + contactColumns + `
		FROM contacts
		WHERE id IN (%s)
		ORDER BY id ASC
	`
)

type ContactRepository struct {
	DB *sql.DB
}

func NewContactRepository(db *sql.DB) *ContactRepository {
	return &ContactRepository{DB: db}
}

func (r *ContactRepository) CreateContact(ctx context.Context, db DBTX, c model.ContactCreate) (model.Contact, error) {
	return scanContact(db.QueryRowContext(ctx, createContactQuery, c.OrganizerID, c.FirstName, c.LastName, c.Email))
}

func (r *ContactRepository) Get(ctx context.Context, db DBTX, id int64) (model.Contact, error) {
	return scanContact(db.QueryRowContext(ctx, getContactQuery, id))
}

func (r *ContactRepository) GetByIDs(ctx context.Context, db DBTX, ids []int64) ([]model.Contact, error) {
	query, args := buildIDQueryArguments(getContactByIDsQuery, ids)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("get contacts by ids: %w", err)
	}
	defer rows.Close()

	var contacts []model.Contact
	for rows.Next() {
		c, err := scanContact(rows)
		if err != nil {
			return nil, fmt.Errorf("scan contacts by ids: %w", err)
		}

		contacts = append(contacts, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate contacts by ids: %w", err)
	}

	return contacts, nil
}

func scanContact(row rowScanner) (model.Contact, error) {
	var c model.Contact
	err := row.Scan(&c.ID, &c.OrganizerID, &c.FirstName, &c.LastName, &c.Email)
	return c, err
}
