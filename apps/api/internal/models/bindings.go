package models

type Binding struct {
	ID          int64    `json:"id" doc:"Binding ID"`
	Principal   string   `json:"principal" doc:"user:<email> or group:<slug>"`
	Name        string   `json:"name" doc:"Name of the member or the group"`
	Size        *int64   `json:"size" nullable:"true" doc:"Members of the group, null for a user"`
	Role        string   `json:"role" doc:"Slug of the role"`
	Scope       string   `json:"scope" doc:"organization, unit:<slug path>, project:<slug>, or the relative self, unit and reports"`
	Permissions []string `json:"permissions" doc:"Permissions of the role in effect on this scope for this principal"`
	Relation    *string  `json:"relation" nullable:"true" enum:"own,inherited,descendant" doc:"With node: own on the node, inherited from above it, or on a descendant; null without node"`
}

type BindingsInput struct {
	Node      string `query:"node" doc:"organization, unit:<slug path> or project:<slug>: only bindings on it, above it and below it, each marked with its relation"`
	Principal string `query:"principal" doc:"Only bindings of user:<email> or group:<slug>"`
	Role      string `query:"role" pattern:"^[a-z0-9-]{1,64}$" doc:"Only bindings of this role"`
}

type BindingInput struct {
	Principal string `json:"principal" maxLength:"300" doc:"user:<email> or group:<slug>"`
	Role      string `json:"role" pattern:"^[a-z0-9-]{1,64}$" doc:"Slug of a predefined or custom role"`
	Scope     string `json:"scope" maxLength:"800" doc:"organization, unit:<slug path>, project:<slug>, or the relative self, unit (the member's own unit) and reports (the member's reporting line)"`
}

type BindingRequest struct {
	Body BindingInput
}

type BindingPath struct {
	ID int64 `path:"id" doc:"Binding ID"`
}

type Principal struct {
	Principal string  `json:"principal" doc:"user:<email> or group:<slug>"`
	Name      string  `json:"name" doc:"Name of the member or the group"`
	Unit      *string `json:"unit" nullable:"true" doc:"Slug path of the member's unit, null for groups and unassigned members"`
	Size      *int64  `json:"size" nullable:"true" doc:"Members of the group, null for a user"`
}

type PrincipalsInput struct {
	Query string `query:"query" maxLength:"200" doc:"Part of a name, email or group slug"`
}
