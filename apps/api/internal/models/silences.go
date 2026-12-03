package models

import "time"

type Silence struct {
	Email    string    `json:"email" doc:"Email"`
	Name     string    `json:"name" doc:"Name"`
	Unit     *string   `json:"unit" nullable:"true" doc:"Slug path of the unit, null when unassigned"`
	Detected time.Time `json:"detected_at" doc:"First daily check that found the member silent"`
	Seen     time.Time `json:"seen_at" doc:"Start of the member's last turn"`
}
