package models

type Setting struct {
	Key    string  `json:"key" doc:"Setting key"`
	Value  any     `json:"value" doc:"Value in effect on the node"`
	Origin *string `json:"origin" nullable:"true" doc:"Node the value is set on: the requested node itself, or the node it is inherited from; null for the default"`
}

type NodeInput struct {
	Node string `query:"node" default:"organization" doc:"organization, unit:<slug path> or project:<slug>"`
}

type SettingPath struct {
	NodeInput
	Key string `path:"key" pattern:"^[a-z0-9_]{1,64}$" doc:"Setting key"`
}

type SettingInput struct {
	Value any `json:"value" doc:"Value checked against the type and limits declared in the registry"`
}

type SettingRequest struct {
	SettingPath
	Body SettingInput
}

type Config struct {
	Upload     bool                `json:"content_upload" doc:"Whether conversations are uploaded; when false, /lf/* drops them"`
	Limit      int                 `json:"max_chars" doc:"Truncation length of each conversation field; 0 means fields are not truncated"`
	Images     bool                `json:"capture_images" doc:"Whether images are uploaded"`
	Minimum    string              `json:"min_plugin_version" doc:"Lowest plugin version; older plugins keep working and the website asks the member to upgrade"`
	Exclusions []map[string]string `json:"exclusions" doc:"Upload exclusions that apply to the member, as label key to pattern: sessions whose labels match every key of one are not uploaded; an empty one excludes everything; * matches any characters, case is ignored"`
}
