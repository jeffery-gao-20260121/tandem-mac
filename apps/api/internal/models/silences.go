package models

import "time"

type Silence struct {
	Member   string    `json:"member" format:"uuid" doc:"Member ID"`
	Email    string    `json:"email" doc:"Email"`
	Name     string    `json:"name" doc:"Name"`
	Unit     *string   `json:"unit" nullable:"true" doc:"Slug path of the unit, null when unassigned"`
	Detected time.Time `json:"detected_at" doc:"First daily check that found the member silent"`
	Seen     time.Time `json:"seen_at" doc:"Start of the member's last turn"`
}

type SilencesInput struct {
	Window
	Sort string   `query:"sort" enum:"name,-name,seen_at,-seen_at,detected_at,-detected_at" default:"seen_at" doc:"Field to sort by, - in front for descending; the email breaks ties"`
	Q    string   `query:"q" maxLength:"200" search:"name,email" doc:"Case-insensitive search in name, email"`
	Unit []string `query:"unit" doc:"Slug paths: only members of these units and the units below them"`
}
