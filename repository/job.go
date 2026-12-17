package repository

const (
	createJobQuery = `
		INSERT INTO email_jobs(user_id, organizer_id, to_email, subject, body)
		VALUES (?, ?, ?, ?, ?)
		RETURNING id, user_id, organizer_id, to_email, subject, body, status, error, provider_message_id, attempts, next_attempt_at, created_at, updated_at
	`

	claimNextJobQuery = `
	
	`

	markJobSentQuery = `
	
	`

	markJobRetryQuery = `
	
	`

	markJobFailedQuery = `
	
	`
)
