package models

import "time"

type Token struct {
	ID      string     `json:"id" format:"uuid" doc:"Token ID"`
	Email   string     `json:"email" doc:"Email of the member the token belongs to"`
	Name    string     `json:"name" doc:"Name of the member"`
	Unit    *string    `json:"unit" nullable:"true" doc:"Slug path of the member's unit, null when unassigned"`
	Hint    string     `json:"hint" doc:"Last 4 characters of the token"`
	Created time.Time  `json:"created_at" doc:"Creation time"`
	Seen    *time.Time `json:"seen_at" nullable:"true" doc:"Last request of the plugin, null when the token was never used"`
	IP      *string    `json:"ip" nullable:"true" doc:"IP address of the last request"`
	Plugin  *string    `json:"plugin_version" nullable:"true" doc:"Plugin version reported by the last request"`
	Client  *string    `json:"client_version" nullable:"true" doc:"Claude Code version reported by the last request"`
	Revoked *time.Time `json:"revoked_at" nullable:"true" doc:"Revocation time, null while the token is valid"`
}

type TokenPath struct {
	ID string `path:"id" format:"uuid" doc:"Token ID"`
}
