package worker

import (
	"context"
	"database/sql"
	"errors"
	"path/filepath"
	"testing"
	"time"

	"jazz-network-api/database"
	"jazz-network-api/model"
	"jazz-network-api/repository"
)

type stubSender struct{ err error }

func (s stubSender) Send(context.Context, model.Message) (string, error) {
	return "provider-1", s.err
}

// newTestWorker builds a seeded temp DB containing exactly one queued job.
func newTestWorker(t *testing.T, sendErr error) (*Worker, *sql.DB, int64) {
	t.Helper()
	ctx := context.Background()

	t.Chdir("..")

	db, err := database.InitDB(ctx, filepath.Join(t.TempDir(), "test.db"))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })

	if _, err := db.Exec("DELETE FROM email_jobs"); err != nil {
		t.Fatal(err)
	}

	var userID, organizerID, contactID int64
	if err := db.QueryRow("SELECT id FROM users LIMIT 1").Scan(&userID); err != nil {
		t.Fatalf("seeded user: %v", err)
	}
	if err := db.QueryRow("SELECT id FROM organizers LIMIT 1").Scan(&organizerID); err != nil {
		t.Fatalf("seeded organizer: %v", err)
	}
	if err := db.QueryRow("SELECT id FROM contacts LIMIT 1").Scan(&contactID); err != nil {
		t.Fatalf("seeded contact: %v", err)
	}

	jobs := repository.NewEmailJobRepository(db)
	job, err := jobs.CreateJob(ctx, db, userID, organizerID, contactID,
		model.Message{To: "to@example.com", Subject: "Hi", Body: "Hello"})
	if err != nil {
		t.Fatal(err)
	}

	users := &repository.UserRepository{DB: db}
	return NewWorker(jobs, users, stubSender{sendErr}, 3, time.Millisecond), db, job.ID
}

func TestProcessOne(t *testing.T) {
	boom := errors.New("boom")
	temp := &model.TemporaryError{Err: boom}

	tests := []struct {
		name         string
		sendErr      error
		attempts     int
		wantStatus   string
		wantAttempts int
		wantLater    bool
	}{
		{"sent", nil, 0, "sent", 0, false},
		{"temporary", temp, 0, "queued", 1, true},
		{"permanent", &model.PermanentError{Err: boom}, 0, "failed", 1, false},
		{"max attempts", temp, 2, "failed", 3, false},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			w, db, id := newTestWorker(t, tc.sendErr)

			if _, err := db.Exec("UPDATE email_jobs SET attempts = ? WHERE id = ?", tc.attempts, id); err != nil {
				t.Fatal(err)
			}

			ok, err := w.ProcessOne(context.Background())
			if !ok || err != nil {
				t.Fatalf("ProcessOne = %v, %v", ok, err)
			}

			var status string
			var attempts int
			var later bool
			err = db.QueryRow(`SELECT status, attempts, next_attempt_at > datetime('now')
				FROM email_jobs WHERE id = ?`, id).Scan(&status, &attempts, &later)
			if err != nil {
				t.Fatal(err)
			}

			if status != tc.wantStatus || attempts != tc.wantAttempts || later != tc.wantLater {
				t.Errorf("got %s, %d, later=%v; want %s, %d, later=%v",
					status, attempts, later, tc.wantStatus, tc.wantAttempts, tc.wantLater)
			}
		})
	}
}
