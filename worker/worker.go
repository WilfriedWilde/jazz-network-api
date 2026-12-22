package worker

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"jazz-network-api/model"
	"jazz-network-api/repository"
	"log"
	"math/rand/v2"
	"time"
)

type Worker struct {
	DB           *repository.EmailJobRepository
	Users        *repository.UserRepository
	Sender       model.Sender
	MaxAttempts  int
	PollInterval time.Duration
}

func NewWorker(db *repository.EmailJobRepository, users *repository.UserRepository, sender model.Sender, maxAttempts int, pollInterval time.Duration) *Worker {
	return &Worker{
		DB:           db,
		Users:        users,
		Sender:       sender,
		MaxAttempts:  maxAttempts,
		PollInterval: pollInterval,
	}
}

func (w *Worker) Run(ctx context.Context) error {
	for ctx.Err() == nil {
		ok, err := w.ProcessOne(ctx)
		if err != nil {
			log.Printf("worker: %v", err)
		}

		if ok && err == nil {
			continue
		}

		select {
		case <-time.After(w.PollInterval):
		case <-ctx.Done():
			return ctx.Err()
		}
	}

	return ctx.Err()
}

func (w *Worker) ProcessOne(ctx context.Context) (bool, error) {
	job, err := w.DB.ClaimNextJob(ctx, now())

	jobCtx := context.WithoutCancel(ctx)
	sendCtx, cancel := context.WithTimeout(jobCtx, 30*time.Second)
	defer cancel()

	if errors.Is(err, sql.ErrNoRows) {
		return false, nil
	}
	if err != nil {
		return false, err
	}

	suppressed, err := w.DB.IsSuppressed(sendCtx, job.UserID, job.ToEmail)
	if err != nil {
		return true, w.handleFailure(jobCtx, job, err)
	}
	if suppressed {
		_, err = w.DB.MarkJobFailed(jobCtx, job.ID, "recipient is suppressed", now())
		return true, err
	}

	message, err := w.toMsg(sendCtx, job)
	if err != nil {
		return true, w.handleFailure(jobCtx, job, err)
	}

	providerID, err := w.Sender.Send(sendCtx, message)
	if err != nil {
		return true, w.handleFailure(jobCtx, job, err)
	}

	_, err = w.DB.MarkJobSent(jobCtx, job.ID, providerID, now())
	return true, err
}

func (w *Worker) handleFailure(ctx context.Context, job model.EmailJob, cause error) error {
	var permErr *model.PermanentError

	if errors.As(cause, &permErr) || job.Attempts+1 >= w.MaxAttempts {
		_, err := w.DB.MarkJobFailed(ctx, job.ID, cause.Error(), now())
		return err
	}

	next := nextAttempt(job.Attempts).UTC().Format("2006-01-02 15:04:05")
	_, err := w.DB.MarkJobRetry(ctx, job.ID, cause.Error(), next, now())
	return err
}

func (w *Worker) toMsg(ctx context.Context, j model.EmailJob) (model.Message, error) {
	user, err := w.Users.GetByID(ctx, j.UserID)
	if err != nil {
		return model.Message{}, fmt.Errorf("get user %d: %w", j.UserID, err)
	}

	return model.Message{
		From:    user.Email,
		ReplyTo: user.Email,
		To:      j.ToEmail,
		Subject: j.Subject,
		Body:    j.Body,
	}, nil
}

func now() string {
	return time.Now().UTC().Format("2006-01-02 15:04:05")
}

const (
	baseDelay = time.Minute
	maxDelay  = time.Hour
)

func nextAttempt(attempts int) time.Time {
	delay := baseDelay
	for i := 0; i < attempts && delay < maxDelay; i++ {
		delay *= 2
	}
	delay = min(delay, maxDelay)
	delay -= rand.N(delay / 10) // up to 10% jitter, never above the cap

	return time.Now().Add(delay)
}
