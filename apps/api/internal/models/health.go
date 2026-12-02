package models

type Health struct {
	Status   string `json:"status" enum:"ok,degraded" doc:"有依赖异常时为 degraded"`
	Database string `json:"db" enum:"ok,error" doc:"统计库"`
	Langfuse string `json:"langfuse" enum:"ok,error" doc:"Langfuse"`
	Version  string `json:"version" doc:"api 的版本"`
}

type HealthOutput struct {
	Status int
	Body   Health
}
