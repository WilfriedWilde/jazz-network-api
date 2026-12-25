package emailtemplate

import (
	"fmt"
	"jazz-network-api/model"
	"slices"
	"strings"
	"testing"
)

func ptr[T any](v T) *T {
	return &v
}

func TestRender(t *testing.T) {
	tests := map[string]struct {
		tpl     model.EmailTemplate
		data    model.EmailTemplateData
		subject string
		body    string
		ok      bool
		err     error
	}{
		"Organizer Name": {
			tpl: model.EmailTemplate{
				Name:    "test",
				Subject: "Booking inquiry: {{ .BandName }} {{ .TourName }}",
				Body:    "Dear {{ .ContactFirstName }} {{ .ContactLastName }},\r\nMy name is {{ .SenderName }}. I'm touring from {{ .StartDate }} until {{ .EndDate }} and I want to play at the {{ .VenueName }}.\n",
			},
			data: model.EmailTemplateData{
				SenderName:       "Wilfried Wilde",
				BandName:         "Quite Vivian",
				TourName:         "Europe Tour 2027",
				ContactFirstName: "Jean-Michel",
				ContactLastName:  "Jaimelejazz",
				VenueName:        "Village Vanguard",
				StartDate:        formatTourDate("2026-12-25"),
				EndDate:          formatTourDate("2027-01-21"),
			},
			subject: "Booking inquiry: Quite Vivian Europe Tour 2027",
			body:    "Dear Jean-Michel Jaimelejazz,\r\nMy name is Wilfried Wilde. I'm touring from 25.12.2026 until 21.01.2027 and I want to play at the Village Vanguard.\n",
			ok:      true,
			err:     nil,
		},
		"No Organizer Name": {
			tpl: model.EmailTemplate{
				Name:    "test",
				Subject: "Booking inquiry: {{ .BandName }} {{ .TourName }}",
				Body:    "{{ if and .ContactFirstName .ContactLastName }}Dear {{ .ContactFirstName }} {{ .ContactLastName }}{{ else }}To Whom It May Concern{{ end }},\r\nMy name is {{ .SenderName }}. I'm touring from {{ .StartDate }} until {{ .EndDate }} and I want to play at the {{ .VenueName }}.\n",
			},
			data: model.EmailTemplateData{
				SenderName:       "Wilfried Wilde",
				BandName:         "Quite Vivian",
				TourName:         "Europe Tour 2027",
				ContactFirstName: "",
				ContactLastName:  "Jaimelejazz",
				VenueName:        "Village Vanguard",
				StartDate:        formatTourDate("2026-12-25"),
				EndDate:          formatTourDate("2027-01-21"),
			},
			subject: "Booking inquiry: Quite Vivian Europe Tour 2027",
			body:    "To Whom It May Concern,\r\nMy name is Wilfried Wilde. I'm touring from 25.12.2026 until 21.01.2027 and I want to play at the Village Vanguard.\n",
			ok:      true,
			err:     nil,
		},
		"Missing field": {
			tpl: model.EmailTemplate{
				Name:    "test",
				Subject: "Booking inquiry: {{ .BandName }} {{ .TourName }} {{ .Missing }}",
				Body:    "{{ if and .ContactFirstName .ContactLastName }}Dear {{ .ContactFirstName }} {{ .ContactLastName }}{{ else }}To Whom It May Concern{{ end }},\r\nMy name is {{ .SenderName }}. I'm touring from {{ .StartDate }} until {{ .EndDate }} and I want to play at the {{ .VenueName }}.\n",
			},
			data: model.EmailTemplateData{
				SenderName:       "Wilfried Wilde",
				BandName:         "Quite Vivian",
				TourName:         "Europe Tour 2027",
				ContactFirstName: "Jean-Michel",
				ContactLastName:  "Jaimelejazz",
				VenueName:        "Village Vanguard",
				StartDate:        formatTourDate("2026-12-25"),
				EndDate:          formatTourDate("2027-01-21"),
			},
			subject: "",
			body:    "",
			ok:      false,
			err:     fmt.Errorf("missing key"),
		},
	}

	for name, test := range tests {
		t.Run(name, func(t *testing.T) {
			subject, body, err := Render(test.tpl, test.data)

			if test.ok {
				if subject != test.subject || body != test.body || err != nil {
					t.Errorf("got:\nsubject:%s\nbody:%s\nerr:%v\nexpected:\nsubject:%s\nbody:%s\nerr:%v\n", subject, body, err, test.subject, test.body, test.err)
				}
			} else {
				if subject != test.subject || body != test.body || err == nil {
					t.Errorf("got:\nsubject:%s\nbody:%s\nerrIsNil:%v\nexpected:\nsubject:%s\nbody:%s\nerrIsNil:%v\n", subject, body, err == nil, test.subject, test.body, err == nil)
				}
			}
		})
	}
}

func formatTourDate(d string) string {
	s := strings.Split(d, "-")
	slices.Reverse(s)
	return strings.Join(s, ".")
}
