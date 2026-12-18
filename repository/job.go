package repository

import "database/sql"

const (
	createJobQuery = `
		INSERT INTO email_jobs(user_id, organizer_id, to_email, subject, body)
		VALUES (?, ?, ?, ?, ?)
		RETURNING id, user_id, organizer_id, to_email, subject, body, status, error, provider_message_id, attempts, next_attempt_at, created_at, updated_at
	`

	claimNextJobQuery = `
		UPDATE email_jobs
		SET status = 'sending'
		WHERE id = ?
		RETURNING id, user_id, organizer_id, to_email, subject, body, status, error, provider_message_id, attempts, next_attempt_at, created_at, updated_at
	`

	markJobSentQuery = `
		UPDATE email_jobs
		SET status = 'sent'
		WHERE id = ?
		RETURNING id, user_id, organizer_id, to_email, subject, body, status, error, provider_message_id, attempts, next_attempt_at, created_at, updated_at
	`

	markJobRetryQuery = `
	
	`

	markJobFailedQuery = `
		UPDATE email_jobs
		SET status = 'failed'
		WHERE id = ?
		RETURNING id, user_id, organizer_id, to_email, subject, body, status, error, provider_message_id, attempts, next_attempt_at, created_at, updated_at
	`
)

type EmailJobRepository struct {
	DB *sql.DB
}

func NewEmailJobRepository(db *sql.DB) *EmailJobRepository {
	return &EmailJobRepository{DB: db}
}


