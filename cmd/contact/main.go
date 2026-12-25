package main

import (
	"bytes"
	"encoding/csv"
	"fmt"
	"jazz-network-api/spreadsheet"
	"log"
	"os"
	"strings"
)

type CSVContact struct {
	Venue   string
	Emails  string
	Persons string
}

func main() {
	/*if err := GeneratePersonEmailContact(); err != nil {
		log.Fatal(err)
	}
	*/
	if err := generateOnlyEmailContact(); err != nil {
		log.Fatal(err)
	}
}

func generatePersonEmailContact() error {
	file := bytes.NewReader(spreadsheet.JazzNetworkCSV)

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return fmt.Errorf("error reading jazz_network.csv: %w\n", err)
	}

	var contacts []CSVContact

	for _, row := range records[1:] {
		venue := strings.TrimSpace(row[1])
		emails := strings.TrimSpace(row[6])
		persons := strings.TrimSpace(row[8])

		if persons == "" {
			continue
		}

		contacts = append(contacts, CSVContact{
			Venue:   venue,
			Emails:  emails,
			Persons: persons,
		})
	}

	outputFile, err := os.OpenFile("cmd/contact/contacts.csv", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("error creating/opening contacts.csv: %w\n", err)
	}
	defer outputFile.Close()

	writer := csv.NewWriter(outputFile)
	headers := []string{"VENUE", "EMAILS", "PERSONS"}
	if err := writer.Write(headers); err != nil {
		return fmt.Errorf("error writing headers to output file: %w\n", err)
	}

	for _, c := range contacts {
		newRecord := []string{
			c.Venue,
			c.Emails,
			c.Persons,
		}

		if err := writer.Write(newRecord); err != nil {
			return fmt.Errorf("error writing new record to output file: %w\n", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("error writing to contacts.csv: %w\n", err)
	}

	return nil
}

func generateOnlyEmailContact() error {
	file := bytes.NewReader(spreadsheet.JazzNetworkCSV)

	records, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return fmt.Errorf("error reading jazz_network.csv: %w\n", err)
	}

	var contacts []CSVContact

	for _, row := range records[1:] {
		venue := strings.TrimSpace(row[1])
		emails := strings.TrimSpace(row[6])
		persons := strings.TrimSpace(row[8])

		if persons != "" || emails == "" {
			continue
		}

		contacts = append(contacts, CSVContact{
			Venue:   venue,
			Emails:  emails,
			Persons: persons,
		})
	}

	outputFile, err := os.OpenFile("cmd/contact/contacts_only_email.csv", os.O_RDWR|os.O_CREATE|os.O_APPEND, 0644)
	if err != nil {
		return fmt.Errorf("error creating/opening contacts_only_email.csv: %w\n", err)
	}
	defer outputFile.Close()

	writer := csv.NewWriter(outputFile)
	headers := []string{"VENUE", "EMAILS", "PERSONS"}
	if err := writer.Write(headers); err != nil {
		return fmt.Errorf("error writing headers to contacts_only_email.csv: %w\n", err)
	}

	for _, c := range contacts {
		newRecord := []string{
			c.Venue,
			c.Emails,
			c.Persons,
		}

		if err := writer.Write(newRecord); err != nil {
			return fmt.Errorf("error writing new record to contacts_only_email.csv: %w\n", err)
		}
	}

	writer.Flush()
	if err := writer.Error(); err != nil {
		return fmt.Errorf("error writing to contacts_only_email.csv: %w\n", err)
	}

	return nil
}
