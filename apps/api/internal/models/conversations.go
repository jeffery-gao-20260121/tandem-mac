package models

import "time"

type Output[T any] struct {
	Body T
}

type ConversationsInput struct {
	Email  string `query:"email" required:"true" format:"email" doc:"Employee email"`
	Period string `query:"period" required:"true" enum:"day,week,month,quarter" doc:"The last day, week, 30 days or 90 days"`
}

type SessionPath struct {
	Session string `path:"session" doc:"Session ID"`
}

type TurnPath struct {
	Session string `path:"session" doc:"Session ID"`
	Turn    int    `path:"turn" minimum:"1" doc:"Turn number, starting at 1"`
}

type Conversation struct {
	Session string    `json:"session" doc:"Session ID"`
	Project *string   `json:"project" nullable:"true" doc:"Project name, null when not recorded"`
	Started time.Time `json:"started" doc:"Start of the first turn"`
	Ended   time.Time `json:"ended" doc:"End of the last turn"`
	Turns   int       `json:"turns" doc:"Number of turns"`
	Tokens  int64     `json:"tokens" doc:"Tokens used by model calls"`
}

type Transcript struct {
	Email   string  `json:"email" doc:"Employee email"`
	Name    string  `json:"name" doc:"Employee name"`
	Session string  `json:"session" doc:"Session ID"`
	Project *string `json:"project" nullable:"true" doc:"Project name, null when not recorded"`
	Turns   []Turn  `json:"turns" doc:"Turns in order"`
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
