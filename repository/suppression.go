package repository

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
)

const (
	listSuppressedQuery = `
		SELECT email
		FROM suppressions
		WHERE user_id = ? AND email in (%s)
	`

	addSuppressionQuery = `
		INSERT OR IGNORE INTO suppressions(user_id, email)
		VALUES (?, ?)
	`
)

type SuppressionRepository struct {
	DB *sql.DB
}

func NewSuppressionRepository(db *sql.DB) *SuppressionRepository {
	return &SuppressionRepository{DB: db}
}

func (r *SuppressionRepository) ListSuppressedEmails(ctx context.Context, db DBTX, userID int64, emails []string) ([]string, error) {
	if len(emails) == 0 {
		return nil, nil
	}

	placeholders := strings.TrimSuffix(strings.Repeat("?,", len(emails)), ",")
	query := fmt.Sprintf(listSuppressedQuery, placeholders)

	args := make([]any, 0, len(emails)+1)
	args = append(args, userID)
	for _, e := range emails {
		args = append(args, normalizeEmail(e))
	}

	rows, err := db.QueryContext(ctx, query, args...)
	if err != nil {
		return nil, fmt.Errorf("list suppressed: %w", err)
	}
	defer rows.Close()

	var suppressed []string
	for rows.Next() {
		var s string

		if err := rows.Scan(&s); err != nil {
			return nil, fmt.Errorf("scan suppressed: %w", err)
		}

		suppressed = append(suppressed, s)
	}
	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate suppressed: %w", err)
	}

	return suppressed, nil
}

func (r *SuppressionRepository) AddSuppression(ctx context.Context, db DBTX, userID int64, email string) error {
	_, err := db.ExecContext(ctx, addSuppressionQuery, userID, normalizeEmail(email))
	return err
}
