package main

import (
	"log"
)

type CSVContact struct {
	Venue   string
	Emails  string
	Persons string
}

func main() {
	/*if err := generatePersonEmailContact(); err != nil {
		log.Fatal(err)
	}
	*/
	if err := generateOnlyEmailContact(); err != nil {
		log.Fatal(err)
	}
}
