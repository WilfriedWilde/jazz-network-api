package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

	"jazz-network-api/database"
)

const dbPath = "jazznetwork.db"

func main() {
	if err := run(); err != nil {
		log.Fatal(err)
	}
}

func run() error {
	signalCtx, stopSignals := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stopSignals()

	db, err := database.InitDB(signalCtx, dbPath)
	if err != nil {
		return err
	}
	defer db.Close()

	return server(signalCtx, db)
}
