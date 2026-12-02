package models

import "time"

type Output[T any] struct {
	Body T
}

type ConversationsInput struct {
	Email  string `query:"email" required:"true" format:"email" doc:"员工邮箱"`
	Period string `query:"period" required:"true" enum:"day,week,month,quarter" doc:"最近一天、一周、30 天或 90 天"`
}

type SessionPath struct {
	Session string `path:"session" doc:"会话 ID"`
}

type TurnPath struct {
	Session string `path:"session" doc:"会话 ID"`
	Turn    int    `path:"turn" minimum:"1" doc:"第几轮，从 1 开始"`
}

type Conversation struct {
	Session string    `json:"session" doc:"会话 ID"`
	Project *string   `json:"project" nullable:"true" doc:"项目名，没有记录时为 null"`
	Started time.Time `json:"started" doc:"第一轮开始的时间"`
	Ended   time.Time `json:"ended" doc:"最后一轮结束的时间"`
	Turns   int       `json:"turns" doc:"轮数"`
	Tokens  int64     `json:"tokens" doc:"模型调用的 token 数"`
}

type Transcript struct {
	Email   string  `json:"email" doc:"员工邮箱"`
	Name    string  `json:"name" doc:"员工姓名"`
	Session string  `json:"session" doc:"会话 ID"`
	Project *string `json:"project" nullable:"true" doc:"项目名，没有记录时为 null"`
	Turns   []Turn  `json:"turns" doc:"各轮，按轮次排序"`
}

type Turn struct {
	Number  int       `json:"turn" doc:"第几轮"`
	Started time.Time `json:"started" doc:"开始时间"`
	Ended   time.Time `json:"ended" doc:"结束时间"`
	State   string    `json:"state" enum:"done,interrupted,failed" doc:"完成、中断或失败"`
	Prompt  string    `json:"prompt" doc:"提问"`
	Answer  string    `json:"answer" doc:"回答"`
	Calls   []Call    `json:"calls" doc:"工具调用，按时间排序"`
}

type Call struct {
	Tool  string `json:"tool" doc:"工具名"`
	Input string `json:"input" doc:"主要入参，超过 300 个字符时截断"`
	OK    bool   `json:"ok" doc:"是否成功"`
}
