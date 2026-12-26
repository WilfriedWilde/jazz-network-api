package spreadsheet

import _ "embed"

//go:embed jazz_network.csv
var JazzNetworkCSV []byte

//go:embed contacts_person_email.csv
var ContactsPersonEmail []byte

//go:embed contacts_only_email.csv
var ContactsOnlyEmail []byte
