package database

import (
	"bytes"
	"context"
	"database/sql"
	_ "embed"
	"encoding/csv"
	"fmt"
	"strconv"
	"strings"

	"jazz-network-api/model"
	r "jazz-network-api/repository"
	"jazz-network-api/spreadsheet"
)

//go:embed seedData.sql
var seedData string

func seed(ctx context.Context, db *sql.DB) error {
	if _, err := db.ExecContext(ctx, seedData); err != nil {
		return fmt.Errorf("seed data: %w", err)
	}

	organizerRepo := r.NewOrganizerRepository(db)
	contactRepo := r.NewContactRepository(db)

	organizers, err := getOrganizersFromCSV()
	if err != nil {
		return fmt.Errorf("seed: get organizers from csv file: %w", err)
	}

	for _, o := range organizers {
		if _, err := organizerRepo.Create(ctx, db, o); err != nil {
			return err
		}
	}

	contacts, err := getContactsFromCSV(ctx, organizerRepo)
	if err != nil {
		return fmt.Errorf("get contacts from csv file: %w", err)
	}

	for _, c := range contacts {
		if _, err := contactRepo.Create(ctx, db, 1, true, c); err != nil {
			return err
		}
	}

	return nil
}

func getOrganizersFromCSV() ([]model.OrganizerCreate, error) {
	file := bytes.NewReader(spreadsheet.JazzNetworkCSV)

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("error reading jazz_network.csv: %w", err)
	}

	organizers := make([]model.OrganizerCreate, len(records)-1)

	for rowID, row := range records[1:] {
		latitude, err := strconv.ParseFloat(row[11], 64)
		if err != nil {
			return nil, fmt.Errorf("error parsing latitude: %w", err)
		}
		longitude, err := strconv.ParseFloat(row[12], 64)
		if err != nil {
			return nil, fmt.Errorf("error parsing longitude: %w", err)
		}

		organizers[rowID] = model.OrganizerCreate{
			Type:             strings.TrimSpace(strings.ToLower(row[0])),
			Name:             strings.TrimSpace(row[1]),
			Country:          strings.TrimSpace(row[2]),
			City:             strings.TrimSpace(row[3]),
			Address:          strings.TrimSpace(row[4]),
			Websites:         strings.TrimSpace(strings.ToLower(row[5])),
			PhoneNumbers:     strings.TrimSpace(row[7]),
			Schedule:         strings.TrimSpace(strings.ToLower(row[9])),
			Notes:            strings.TrimSpace(row[10]),
			Latitude:         latitude,
			Longitude:        longitude,
			PublicVisibility: false,
		}
	}

	return organizers, nil
}

func getContactsFromCSV(ctx context.Context, org *r.OrganizerRepository) ([]model.ContactCreate, error) {
	personEmail := bytes.NewReader(spreadsheet.ContactsPersonEmail)
	onlyEmail := bytes.NewReader(spreadsheet.ContactsOnlyEmail)

	personEmailRecords, err := csv.NewReader(personEmail).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("error reading contacts_person_email.csv: %w", err)
	}

	emailRecords, err := csv.NewReader(onlyEmail).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("error reading contacts_only_email.csv: %w", err)
	}

	contacts := make([]model.ContactCreate, 0)

	for _, row := range personEmailRecords[1:] {
		organizerID, err := org.GetIDByName(ctx, org.DB, strings.TrimSpace(row[0]))
		if err != nil {
			return nil, fmt.Errorf("get organizer ID by name: %w", err)
		}

		contacts = append(contacts, model.ContactCreate{
			OrganizerID: organizerID,
			FirstName:   strings.TrimSpace(row[1]),
			LastName:    strings.TrimSpace(row[2]),
			Email:       strings.TrimSpace(strings.ToLower(row[3])),
		})
	}

	for _, row := range emailRecords[1:] {
		organizerID, err := org.GetIDByName(ctx, org.DB, strings.TrimSpace(row[0]))
		if err != nil {
			return nil, fmt.Errorf("get organizer ID by name: %w", err)
		}

		contacts = append(contacts, model.ContactCreate{
			OrganizerID: organizerID,
			Email:       strings.TrimSpace(strings.ToLower(row[1])),
		})
	}

	return contacts, nil
}
