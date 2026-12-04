package models

type DaysInput struct {
	Days int `query:"days" enum:"7,30,90" default:"30" doc:"The last 7, 30 or 90 days, today included, in the default report_timezone of the registry"`
}

type Tally struct {
	Active int64 `json:"active" doc:"Active ones: enabled organizations, or active members of enabled organizations"`
	Total  int64 `json:"total" doc:"All of them"`
}

type Consumption struct {
	Users  int64   `json:"users" doc:"Members with at least 1 turn; a member of two organizations counts twice"`
	Turns  int64   `json:"turns" doc:"Turns"`
	Tokens int64   `json:"tokens" doc:"Tokens: input, output, cache read and cache write"`
	Cost   float64 `json:"cost" doc:"Estimated cost in USD; usage without a price counts 0"`
}

type Daily struct {
	Date string `json:"date" format:"date" doc:"Day in the time zone of the overview"`
	Consumption
}

type Mix struct {
	Model    string  `json:"model" doc:"Model ID"`
	Turns    int64   `json:"turns" doc:"Turns that used the model"`
	Tokens   int64   `json:"tokens" doc:"Tokens of the model"`
	Cost     float64 `json:"cost" doc:"Estimated cost of the model in USD; usage without a price counts 0"`
	Unpriced bool    `json:"unpriced" doc:"Whether some usage of the model in the range has no price"`
}

type Platform struct {
	Timezone      string      `json:"timezone" doc:"Time zone of the days: the default report_timezone of the registry"`
	Range         Span        `json:"range" doc:"Days of the range"`
	Organizations Tally       `json:"organizations" doc:"Organizations now"`
	Members       Tally       `json:"members" doc:"Member records now across organizations; a person in two organizations counts twice"`
	Holders       int64       `json:"holders" doc:"Active members of enabled organizations with an unrevoked plugin token now"`
	Usage         Consumption `json:"usage" doc:"Consumption of every organization in the range"`
	Previous      Consumption `json:"previous" doc:"Consumption in the period of the same length right before the range, up to the same moment"`
	Unpriced      int64       `json:"unpriced" doc:"Models with usage in the range that has no price; GET /api/system/prices shows the Langfuse model each one matches"`
	Days          []Daily     `json:"days" doc:"Consumption of each day of the range, oldest first"`
	Models        []Mix       `json:"models" doc:"Models used in the range, by tokens"`
}
