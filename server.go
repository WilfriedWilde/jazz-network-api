package main

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"jazz-network-api/mailer"
	m "jazz-network-api/middleware"
	"jazz-network-api/repository"
	"jazz-network-api/worker"
	"log"
	"net/http"
	"sync"
	"time"
)

const (
	serverAddress     = ":8080"
	readHeaderTimeout = time.Second * 5
	shutDownTimeout   = time.Second * 10
	maxAttempts       = 5
	pollInterval      = 2 * time.Second
	workerCount       = 3
	maxEmailsPerDay   = 50
)

func server(ctx context.Context, db *sql.DB) error {
	handler := m.CorsMiddleWare(newRouter(db, maxEmailsPerDay))
	srv := &http.Server{
		Addr:              serverAddress,
		ReadHeaderTimeout: readHeaderTimeout,
		Handler:           handler,
	}

	jobs := repository.NewEmailJobRepository(db)
	if err := jobs.ResetSendingJobs(ctx, time.Now().UTC().Format("2006-01-02 15:04:05")); err != nil {
		return fmt.Errorf("reset sending jobs: %w", err)
	}

	sender := &mailer.SMTPSender{Addr: "localhost:1025"}
	w := worker.NewWorker(jobs, &repository.UserRepository{DB: db}, sender, maxAttempts, pollInterval)

	workerCtx, cancel := context.WithCancel(ctx)
	var wg sync.WaitGroup
	for range workerCount {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_ = w.Run(workerCtx)
		}()
	}

	err := serve(ctx, srv)
	cancel()
	wg.Wait()
	return err
}

func serve(ctx context.Context, server *http.Server) error {
	fmt.Printf("Server listening and serving HTTP on http://localhost%s\n", serverAddress)

	serverErr := make(chan error, 1)

	go func() {
		serverErr <- server.ListenAndServe()
	}()

	select {
	case err := <-serverErr:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}
	case <-ctx.Done():
		log.Println("shutdown request")
	}

	shutdDownCtx, cancelShutdown := context.WithTimeout(context.Background(), shutDownTimeout)
	defer cancelShutdown()

	if err := server.Shutdown(shutdDownCtx); err != nil {
		shutdownErr := fmt.Errorf("gracefully shut down HTTP server: %w", err)

		if closeErr := server.Close(); closeErr != nil {
			return errors.Join(shutdownErr, fmt.Errorf("force-close HTTP server: %w", closeErr))
		}

		return shutdownErr
	}

	err := <-serverErr

	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		return fmt.Errorf("HTTP server stopped unexpectedly: %w", err)
	}

	log.Printf("HTTP server stopped")

	return nil
}
