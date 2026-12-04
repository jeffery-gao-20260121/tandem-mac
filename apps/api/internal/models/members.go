package models

type Member struct {
	Email      string            `json:"email" doc:"Lowercase email"`
	Name       string            `json:"name" doc:"Name"`
	Unit       *string           `json:"unit" nullable:"true" doc:"Slug path of the unit, null when unassigned"`
	Manager    *string           `json:"manager" nullable:"true" doc:"Email of the manager, null when none"`
	Timezone   string            `json:"timezone" doc:"IANA time zone"`
	Account    string            `json:"account" enum:"none,team,api" doc:"Claude account type"`
	Status     string            `json:"status" enum:"active,inactive" doc:"Active or inactive"`
	Source     string            `json:"source" enum:"manual,external,synced" doc:"Who maintains the member: the website, an external application or SCIM"`
	ExternalID *string           `json:"external_id" nullable:"true" doc:"ID of the member in the external application or identity provider"`
	Attributes map[string]string `json:"attributes" doc:"Extension attributes, not interpreted"`
	Groups     []string          `json:"groups" doc:"Slugs of the groups the member belongs to"`
}

type MemberPath struct {
	Email string `path:"email" format:"email" doc:"Email of the member"`
}

type MemberInput struct {
	Name       string            `json:"name" minLength:"1" maxLength:"200" doc:"Name"`
	Unit       *string           `json:"unit,omitempty" pattern:"^[a-z0-9-]{1,64}(/[a-z0-9-]{1,64})*$" doc:"Slug path of the unit; unassigned when omitted"`
	Manager    *string           `json:"manager,omitempty" format:"email" doc:"Email of the manager"`
	Timezone   string            `json:"timezone,omitempty" maxLength:"64" doc:"IANA time zone; the organization's default when omitted"`
	Account    string            `json:"account,omitempty" enum:"none,team,api" doc:"Claude account type, none by default"`
	Status     string            `json:"status,omitempty" enum:"active,inactive" doc:"active by default; inactive revokes the member's plugin tokens"`
	Attributes map[string]string `json:"attributes,omitempty" doc:"Extension attributes: at most 50, keys up to 64 and values up to 256 characters"`
}

type MemberRequest struct {
	MemberPath
	Body MemberInput
}

type ApplicationMember struct {
	Name       *string                     `json:"name,omitempty" minLength:"1" maxLength:"200" doc:"Name"`
	Unit       Nullable[string]            `json:"unit,omitempty" pattern:"^[a-z0-9-]{1,64}(/[a-z0-9-]{1,64})*$" doc:"Slug path of the unit, null for unassigned; missing units are created with their parents"`
	Manager    Nullable[string]            `json:"manager,omitempty" format:"email" doc:"Email of the manager, null for none"`
	Timezone   *string                     `json:"timezone,omitempty" maxLength:"64" doc:"IANA time zone"`
	Account    *string                     `json:"account,omitempty" enum:"none,team,api" doc:"Claude account type"`
	Status     *string                     `json:"status,omitempty" enum:"active,inactive" doc:"inactive revokes the member's plugin tokens"`
	ExternalID Nullable[string]            `json:"external_id,omitempty" maxLength:"200" doc:"ID of the member in the external application"`
	Attributes Nullable[map[string]string] `json:"attributes,omitempty" doc:"Extension attributes, replacing the current ones"`
	Admin      *bool                       `json:"admin,omitempty" doc:"true binds the admin role on the organization to the member, false removes that binding"`
}

type ApplicationMemberRequest struct {
	OrganizationPath
	MemberPath
	Body ApplicationMember
}

type MembersInput struct {
	Window
	Sort       string   `query:"sort" enum:"name,-name,email,-email,unit,-unit,status,-status,account,-account,source,-source" default:"name" doc:"Field to sort by, - in front for descending; the email breaks ties"`
	Q          string   `query:"q" maxLength:"200" search:"name,email" doc:"Case-insensitive search in name, email"`
	Unit       []string `query:"unit" doc:"Slug paths: only members of these units and the units below them"`
	Unassigned bool     `query:"unassigned" doc:"Only unassigned members"`
	Status     []string `query:"status" enum:"active,inactive" facet:"true" doc:"active, inactive"`
	Source     []string `query:"source" enum:"manual,external,synced" facet:"true" doc:"manual, external, synced"`
	Account    []string `query:"account" enum:"none,team,api" facet:"true" doc:"none, team, api"`
}

type ImportInput struct {
	Mode string `json:"mode" enum:"merge,replace" doc:"merge creates or updates the members in the file by email; replace also deactivates the manual members in your scope that the file leaves out"`
	CSV  string `json:"csv" minLength:"1" doc:"CSV with a header row and the columns email, name, unit, manager, timezone, account and status; email and name are required"`
}

type ImportRequest struct {
	Body ImportInput
}

type Entry struct {
	Email    string  `json:"email" doc:"Email"`
	Name     string  `json:"name" doc:"Name"`
	Unit     *string `json:"unit" nullable:"true" doc:"Slug path of the unit, null when unassigned"`
	Manager  *string `json:"manager" nullable:"true" doc:"Email of the manager"`
	Timezone string  `json:"timezone" doc:"IANA time zone"`
	Account  string  `json:"account" enum:"none,team,api" doc:"Claude account type"`
	Status   string  `json:"status" enum:"active,inactive" doc:"Status"`
}

type Change struct {
	Action string `json:"action" enum:"create,update,deactivate" doc:"create adds the member, update changes the fields of the file, deactivate is replace deactivating someone the file leaves out"`
	Line   int    `json:"line" doc:"Line of the file, 0 for deactivate"`
	Before *Entry `json:"before,omitempty" doc:"The member before the import, absent for create"`
	After  Entry  `json:"after" doc:"The member after the import"`
}

type Issue struct {
	Line    int    `json:"line" doc:"Line of the file"`
	Message string `json:"message" doc:"What is wrong"`
}

type Import struct {
	Changes   []Change `json:"changes" doc:"Members who change, in file order, then the deactivated"`
	Unchanged int      `json:"unchanged" doc:"Rows that change nothing"`
	Units     []string `json:"units" doc:"Slug paths of the units that are created, parents included"`
	Issues    []Issue  `json:"issues" doc:"Invalid rows; an import with issues changes nothing"`
}
