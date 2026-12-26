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

type ContactRepository struct {
	DB *sql.DB
}

func NewContactRepository(db *sql.DB) *ContactRepository {
	return &ContactRepository{DB: db}
}

const (
	contactColumns = `id, organizer_id,
		COALESCE(first_name, ''), COALESCE(last_name, ''), COALESCE(email, '')`

	// organizers the user may see / change (args: userID, isAdmin)
	readableOrganizers = `
		SELECT id FROM organizers
		WHERE public_visibility = TRUE
			OR user_id = ?
			OR (user_id IS NULL AND ?)
	`

	writableOrganizers = `
	   SELECT id FROM organizers
	   WHERE user_id = ?
		  OR (user_id IS NULL AND ?)
	`
	// no row is inserted when the organizer isn't writable by the user
	createContactQuery = `
		INSERT INTO contacts(organizer_id, first_name, last_name, email)
		SELECT o.id, NULLIF(TRIM(?), ''), NULLIF(TRIM(?), ''), NULLIF(TRIM(?), '')
		FROM organizers o
		WHERE o.id = ? AND (o.user_id = ? OR (o.user_id IS NULL AND ?))
		RETURNING ` + contactColumns

	getContactQuery = `
		SELECT ` + contactColumns + `
		FROM contacts
		WHERE id = ? AND organizer_id IN (` + readableOrganizers + `)`

	getContactByIDsQuery = `
		SELECT ` + contactColumns + `
		FROM contacts
		WHERE id IN (%s) AND organizer_id IN (` + readableOrganizers + `)
		ORDER BY id ASC`

	listContactsByOrganizerQuery = `
		SELECT ` + contactColumns + `
		FROM contacts
		WHERE organizer_id = ? AND organizer_id IN (` + readableOrganizers + `)
		ORDER BY id ASC`

	listContactsByOrganizersQuery = `
		SELECT ` + contactColumns + `
		FROM contacts
		WHERE organizer_id IN (%s)
		ORDER BY id ASC`

	checkEmailQuery = `
		SELECT EXISTS (
			SELECT 1
			WHERE email = ?  AND organizer_id IN (` + readableOrganizers + `)
		)`

	updateContactQuery = `
		UPDATE contacts
		SET %s
		WHERE id = ? AND organizer_id IN (` + writableOrganizers + `)
		RETURNING ` + contactColumns

	deleteContactQuery = `
		DELETE FROM contacts
		WHERE id = ? AND organizer_id IN (` + writableOrganizers + `)`
)

func (r *ContactRepository) Create(ctx context.Context, db DBTX, userID int64, isAdmin bool, c model.ContactCreate) (model.Contact, error) {
	return scanContact(db.QueryRowContext(ctx, createContactQuery,
		c.FirstName, c.LastName, c.Email, c.OrganizerID, userID, isAdmin))
}

func (r *ContactRepository) Get(ctx context.Context, db DBTX, userID int64, isAdmin bool, id int64) (model.Contact, error) {
	return scanContact(db.QueryRowContext(ctx, getContactQuery, id, userID, isAdmin))
}

func (r *ContactRepository) GetByIDs(ctx context.Context, db DBTX, userID int64, isAdmin bool, ids []int64) ([]model.Contact, error) {
	query, args := buildIDQueryArguments(getContactByIDsQuery, ids)
	args = append(args, userID, isAdmin)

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

func (r *ContactRepository) ListByOrganizer(ctx context.Context, db DBTX, userID int64, isAdmin bool, organizerID int64) ([]model.Contact, error) {
	rows, err := db.QueryContext(ctx, listContactsByOrganizerQuery, organizerID, userID, isAdmin)
	if err != nil {
		return nil, fmt.Errorf("list contacts: %w", err)
	}
	defer rows.Close()

	var contacts []model.Contact
	for rows.Next() {
		c, err := scanContact(rows)
		if err != nil {
			return nil, fmt.Errorf("scan contacts: %w", err)
		}
		contacts = append(contacts, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate contacts: %w", err)
	}
	return contacts, nil
}

func (r *ContactRepository) ListByOrganizers(ctx context.Context, db DBTX, userID int64, isAdmin bool, organizerIDS []int64) ([]model.Contact, error) {
	query, args := buildIDQueryArguments(listContactsByOrganizersQuery, organizerIDS)
	args = append(args, userID, isAdmin)

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list contacts by organizers: %w", err)
	}
	defer rows.Close()

	var contacts []model.Contact
	for rows.Next() {
		c, err := scanContact(rows)
		if err != nil {
			return nil, fmt.Errorf("scan contacts by organizers: %w", err)
		}
		contacts = append(contacts, c)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate contacts by organizers: %w", err)
	}
	return contacts, nil
}

func (r *ContactRepository) Update(ctx context.Context, db DBTX, c model.ContactUpdate) (model.Contact, error) {
	var placeholders []string
	var args []any

	addColumnValue := func(col string, val any) {
		placeholders = append(placeholders, col+" = ?")
		args = append(args, val)
	}

	if c.FirstName != nil {
		addColumnValue("first_name", *c.FirstName)
	}

	if c.LastName != nil {
		addColumnValue("last_name", *c.LastName)
	}

	if c.Email != nil {
		addColumnValue("email", *c.Email)
	}

	if len(args) == 0 {
		return model.Contact{}, ErrNothingToUpdate
	}

	query := fmt.Sprintf(updateContactQuery, strings.Join(placeholders, ", "))

	return scanContact(db.QueryRowContext(ctx, query, append(args, c.ID)...))
}

func (r *ContactRepository) Delete(ctx context.Context, db DBTX, userID int64, isAdmin bool, id int64) error {
	result, err := db.ExecContext(ctx, deleteContactQuery, id, userID, isAdmin)
	if err != nil {
		return fmt.Errorf("delete contact: %w", err)
	}
	n, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("delete contact (rows affected): %w", err)
	}
	if n == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *ContactRepository) CheckEmail(ctx context.Context, db DBTX, userID int64, isAdmin bool, email string) (bool, error) {
	var count bool
	err := db.QueryRowContext(ctx, checkEmailQuery, email, userID, isAdmin).Scan(&count)
	return count, err
}

func scanContact(row rowScanner) (model.Contact, error) {
	var c model.Contact
	err := row.Scan(&c.ID, &c.OrganizerID, &c.FirstName, &c.LastName, &c.Email)
	return c, mapContactErr(err)
}

func mapContactErr(err error) error {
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
