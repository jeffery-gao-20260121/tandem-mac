package models

import "time"

type Link struct {
	URL     string    `json:"url" format:"uri" doc:"One-time login link: open it with a top-level navigation, not in an iframe"`
	Expires time.Time `json:"expires_at" doc:"The link expires 60 seconds after it is created and works once"`
}

type LinkPath struct {
	OrganizationPath
	MemberPath
}
