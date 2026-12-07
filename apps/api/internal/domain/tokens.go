package domain

import (
	"regexp"
	"strings"
)

const (
	tokenPrefix = "tdm_"
	tokenLength = 40
)

var release = regexp.MustCompile(`^[0-9][0-9A-Za-z.+-]{0,31}$`)

type Holder struct {
	ID                     string
	Organization           string
	OrganizationName       string
	OrganizationExternalID string
	Member                 string
	Email                  string
	Name                   string
	ExternalID             string
	Path                   string
}

func (h Holder) Label() string {
	return PrincipalUser + ":" + h.Member
}

type Credential struct {
	Secret string
	IP     string
	Agent  string
}

type Versions struct {
	Plugin string
	Client string
}

func IsToken(secret string) bool {
	rest, found := strings.CutPrefix(secret, tokenPrefix)
	return found && len(rest) == tokenLength && base62(rest)
}

func MintToken() string {
	return tokenPrefix + Random(tokenLength)
}

func ParseAgent(agent string) Versions {
	var versions Versions
	for _, product := range strings.Fields(agent) {
		name, version, _ := strings.Cut(product, "/")
		if !release.MatchString(version) {
			continue
		}
		switch name {
		case "tandem-plugin":
			versions.Plugin = version
		case "claude-code":
			versions.Client = version
		}
	}
	return versions
}
