package repository

import (
	"context"
	"database/sql"
	"fmt"
	"jazz-network-api/model"
)

const (
	jobColumns = `id, user_id, organizer_id, contact_id, to_email, subject, body, status,
		error, provider_message_id, attempts, next_attempt_at, created_at, updated_at`

	createJobQuery = `
		INSERT INTO email_jobs(user_id, organizer_id, contact_id, to_email, subject, body)
		VALUES (?, ?, ?, ?, ?, ?)
		RETURNING ` + jobColumns

	claimNextJobQuery = `
		UPDATE email_jobs
		SET status = 'sending', updated_at = ?
		WHERE id = (
			SELECT id from email_jobs
			WHERE status = 'queued' AND next_attempt_at <= ?
			ORDER BY next_attempt_at
			LIMIT 1
		)
		RETURNING ` + jobColumns

	markJobSentQuery = `
		UPDATE email_jobs
		SET status = 'sent', provider_message_id = ?, updated_at = ?
		WHERE id = ?
		RETURNING ` + jobColumns

	markJobRetryQuery = `
		UPDATE email_jobs
		SET status = 'queued', error = ?, attempts = attempts + 1,
			next_attempt_at = ?, updated_at = ?
		WHERE id = ?
		RETURNING ` + jobColumns

	markJobFailedQuery = `
		UPDATE email_jobs
		SET status = 'failed', error = ?, attempts = attempts + 1, updated_at = ?
		WHERE id = ?
		RETURNING ` + jobColumns

	isSuppressedQuery = `
		SELECT EXISTS(
			SELECT 1 FROM suppressions
			WHERE user_id = ? AND email = ?
	`

	countJobsSinceQuery = `
		SELECT COUNT(*)
		FROM email_jobs
		WHERE user_id = ? AND created_at >= ?
	`
)

type EmailJobRepository struct {
	DB *sql.DB
}

func NewEmailJobRepository(db *sql.DB) *EmailJobRepository {
	return &EmailJobRepository{DB: db}
}

func (r *EmailJobRepository) CreateJob(ctx context.Context, db DBTX, userID, organizerID, contactID int64, m model.Message) (model.EmailJob, error) {
	return scanJob(db.QueryRowContext(ctx, createJobQuery, userID, organizerID, contactID, m.To, m.Subject, m.Body))
}

func (r *EmailJobRepository) ClaimNextJob(ctx context.Context, now string) (model.EmailJob, error) {
	return scanJob(r.DB.QueryRowContext(ctx, claimNextJobQuery, now, now))
}

func (r *EmailJobRepository) MarkJobSent(ctx context.Context, id int64, providerID, now string) (model.EmailJob, error) {
	return scanJob(r.DB.QueryRowContext(ctx, markJobSentQuery, providerID, now, id))
}

func (r *EmailJobRepository) MarkJobRetry(ctx context.Context, id int64, errMsg, nextAttempt, now string) (model.EmailJob, error) {
	return scanJob(r.DB.QueryRowContext(ctx, markJobRetryQuery, errMsg, nextAttempt, now, id))
}

func (r *EmailJobRepository) MarkJobFailed(ctx context.Context, id int64, errMsg, now string) (model.EmailJob, error) {
	return scanJob(r.DB.QueryRowContext(ctx, markJobFailedQuery, errMsg, now, id))
}

func scanJob(row *sql.Row) (model.EmailJob, error) {
	var j model.EmailJob
	err := row.Scan(&j.ID, &j.UserID, &j.OrganizerID, &j.ToEmail, &j.Subject, &j.Body,
		&j.Status, &j.Error, &j.ProviderMessageID, &j.Attempts,
		&j.NextAttemptAt, &j.CreatedAt, &j.UpdatedAt)
	return j, err
}

func (r *EmailJobRepository) ResetSendingJobs(ctx context.Context, now string) error {
	_, err := r.DB.ExecContext(ctx,
		`UPDATE email_jobs SET status = 'queued', updated_at = ? WHERE status = 'sending'`, now)
	return err
}

func (r *EmailJobRepository) IsSuppressed(ctx context.Context, userID int64, email string) (bool, error) {
	var found bool
	err := r.DB.QueryRowContext(ctx, isSuppressedQuery, userID, normalizeEmail(email)).Scan(&found)
	return found, err
}

func (r *EmailJobRepository) CountJobsSince(ctx context.Context, db DBTX, userID int64, since string) (int, error) {
	var count int
	if err := db.QueryRowContext(ctx, countJobsSinceQuery, userID, since).Scan(&count); err != nil {
		return 0, fmt.Errorf("count jobs since: %w", err)
	}
	return count, nil
}
