package models

type Health struct {
	Status   string `json:"status" enum:"ok,degraded" doc:"Degraded when any dependency fails"`
	Database string `json:"db" enum:"ok,error" doc:"Database"`
	Langfuse string `json:"langfuse" enum:"ok,error" doc:"Langfuse"`
	Version  string `json:"version" doc:"Version of the api"`
}

type HealthOutput struct {
	Status int
	Body   Health
}
