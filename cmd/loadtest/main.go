package main

import (
	"context"
	"fmt"
	"jazz-network-api/database"
	"jazz-network-api/mailer"
	"jazz-network-api/model"
	"jazz-network-api/repository"
	"jazz-network-api/worker"
	"log"
	"os"
	"strconv"
	"sync"
	"time"
)

const (
	serverAddress = "localhost:1025"
	maxAttempts   = 5
	pollInterval  = 20 * time.Millisecond
)

func main() {
	workers, err := strconv.Atoi(os.Args[1])
	if err != nil || workers <= 0 || workers > 10 {
		log.Fatal("workers should be 0 > workers >= 10")
	}

	os.Remove("loadtest.db")

	db, err := database.InitDB(context.Background(), "loadtest.db")
	if err != nil {
		log.Fatal(err)
	}
	defer db.Close()

	repo := repository.NewEmailJobRepository(db)
	sender := &mailer.SMTPSender{Addr: serverAddress}

	var userID, organizerID, contactID int64
	if err := db.QueryRow("SELECT id FROM users LIMIT 1").Scan(&userID); err != nil {
		log.Fatalf("seeded user: %v", err)
	}
	if err := db.QueryRow("SELECT id FROM organizers LIMIT 1").Scan(&organizerID); err != nil {
		log.Fatalf("seeded organizer: %v", err)
	}
	if err := db.QueryRow("SELECT id FROM contacts LIMIT 1").Scan(&contactID); err != nil {
		log.Fatalf("seeded contact: %v", err)
	}

	for i := 0; i < 1000; i++ {
		_, err := repo.CreateJob(context.Background(), db, userID, organizerID, contactID, model.Message{
			To:      fmt.Sprintf("user%d@example.com", i),
			Subject: fmt.Sprintf("Load test %d", i),
			Body:    "Hello",
		})
		if err != nil {
			log.Fatalf("create job: %v", err)
		}
	}

	w := worker.NewWorker(repo, &repository.UserRepository{DB: db}, sender, maxAttempts, pollInterval)

	start := time.Now()

	workerCtx, cancel := context.WithCancel(context.Background())
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = w.Run(workerCtx)
		}()
	}

	for {
		var pending int

		if err := db.QueryRowContext(context.Background(), "SELECT COUNT(*) FROM email_jobs WHERE status IN ('queued', 'sending')").Scan(&pending); err != nil {
			log.Fatal(err)
		}

		if pending == 0 {
			break
		}

		time.Sleep(100 * time.Millisecond)
	}

	elapsed := time.Since(start)

	cancel()
	wg.Wait()

	var sent, failed int
	db.QueryRow("SELECT COUNT(*) FROM email_jobs WHERE status = 'sent'").Scan(&sent)
	db.QueryRow("SELECT COUNT(*) FROM email_jobs WHERE status = 'failed'").Scan(&failed)
	fmt.Printf("workers=%d, sent=%d, failed=%d, time=%s, rate=%.0f/s\n", workers, sent, failed, elapsed, float64(sent)/elapsed.Seconds())
}
