package models

import "time"

type ConversationsInput struct {
	Email string `query:"email" required:"true" format:"email" doc:"Email of the member; Langfuse is read one member at a time"`
	Days  int    `query:"days" enum:"1,7,30,90" default:"7" doc:"The last 1, 7, 30 or 90 days; Langfuse is read for at most 90 days"`
	Window
	Sort   string   `query:"sort" enum:"started,-started,turns,-turns,tokens,-tokens" default:"-started" doc:"Field to sort by, - in front for descending; the session breaks ties"`
	Q      string   `query:"q" maxLength:"200" search:"folder,session" doc:"Case-insensitive search in folder, session; Langfuse cannot search the content, so q does not either"`
	Folder []string `query:"folder" facet:"true" doc:"Folders"`
}

type ReviewablesInput struct {
	Window
	Sort string   `query:"sort" enum:"name,-name,email,-email" default:"name" doc:"Field to sort by, - in front for descending; the email breaks ties"`
	Q    string   `query:"q" maxLength:"200" search:"name,email" doc:"Case-insensitive search in name, email"`
	Unit []string `query:"unit" doc:"Slug paths: only members of these units and the units below them"`
}

type SessionPath struct {
	Session string `path:"session" doc:"Session ID"`
}

type TurnPath struct {
	Session string `path:"session" doc:"Session ID"`
	Turn    int    `path:"turn" minimum:"1" doc:"Turn number, starting at 1"`
}

type Person struct {
	Email string  `json:"email" doc:"Email"`
	Name  string  `json:"name" doc:"Name"`
	Unit  *string `json:"unit" nullable:"true" doc:"Slug path of the unit, null when unassigned"`
}

type Conversation struct {
	Session string    `json:"session" doc:"Session ID"`
	Folder  *string   `json:"folder" nullable:"true" doc:"Last folder of the working directory, null when not recorded"`
	Started time.Time `json:"started" doc:"Start of the first visible turn"`
	Ended   time.Time `json:"ended" doc:"End of the last visible turn"`
	Turns   int       `json:"turns" doc:"Visible turns"`
	Tokens  int64     `json:"tokens" doc:"Tokens used by the model calls of the visible turns"`
}

type Transcript struct {
	Email   string  `json:"email" doc:"Email of the member"`
	Name    string  `json:"name" doc:"Name of the member"`
	Session string  `json:"session" doc:"Session ID"`
	Folder  *string `json:"folder" nullable:"true" doc:"Last folder of the working directory, null when not recorded"`
	Turns   []Turn  `json:"turns" doc:"Visible turns in order"`
}

type Turn struct {
	Number  int       `json:"turn" doc:"Turn number"`
	Started time.Time `json:"started" doc:"Start time"`
	Ended   time.Time `json:"ended" doc:"End time"`
	State   string    `json:"state" enum:"done,interrupted,failed" doc:"Done, interrupted or failed"`
	Prompt  string    `json:"prompt" doc:"Prompt"`
	Answer  string    `json:"answer" doc:"Answer"`
	Calls   []Call    `json:"calls" doc:"Tool calls in time order"`
}

type Call struct {
	Tool  string `json:"tool" doc:"Tool name"`
	Input string `json:"input" doc:"Main input, truncated after 300 characters"`
	OK    bool   `json:"ok" doc:"Whether the call succeeded"`
}
