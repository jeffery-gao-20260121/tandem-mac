package models

type ScimUser struct {
	Email      string
	Name       *string
	ExternalID Nullable[string]
	Active     *bool
	Timezone   *string
	Department *string
	Manager    Nullable[string]
	Attributes map[string]*string
}

type ScimGroup struct {
	Name       *string
	ExternalID Nullable[string]
	Members    *[]string
	Add        []string
	Remove     []string
}

type ScimPage struct {
	Start int
	Count int
}
