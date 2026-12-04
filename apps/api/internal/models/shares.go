package models

import "time"

type ShareInput struct {
	Week    string `json:"week_start" format:"date" doc:"Monday of the week; another day stands for the week that contains it"`
	Content string `json:"content" minLength:"1" doc:"Full text of the weekly report, at most 64 KB in UTF-8"`
}

type ShareRequest struct {
	Body ShareInput
}

type Delivery struct {
	ID      string `json:"id" format:"uuid" doc:"Share ID"`
	Manager string `json:"manager" doc:"Name of the manager who receives the report"`
}

type Share struct {
	ID          string     `json:"id" format:"uuid" doc:"Share ID"`
	Member      string     `json:"member" format:"uuid" doc:"Member ID of who shared the report"`
	Email       string     `json:"email" doc:"Email of the member who shared the report"`
	Name        string     `json:"name" doc:"Name of the member who shared the report"`
	Manager     string     `json:"manager" format:"uuid" doc:"Member ID of the manager who receives it"`
	ManagerName string     `json:"manager_name" doc:"Name of the manager"`
	Week        string     `json:"week_start" format:"date" doc:"Monday of the week"`
	Created     time.Time  `json:"created_at" doc:"Time of the latest sharing"`
	Read        *time.Time `json:"read_at" nullable:"true" doc:"Time the manager first opened it, null while unread"`
}

type ShareDetail struct {
	Share
	Content string `json:"content" doc:"Full text of the weekly report"`
}

type SharePath struct {
	ID string `path:"id" format:"uuid" doc:"Share ID"`
}

type SharesInput struct {
	Window
	Sort  string   `query:"sort" enum:"week_start,-week_start,created_at,-created_at,name,-name" default:"-created_at" doc:"Field to sort by, - in front for descending; the ID breaks ties"`
	Q     string   `query:"q" maxLength:"200" search:"name,email,manager_name" doc:"Case-insensitive search in name, email, manager_name"`
	State []string `query:"state" enum:"read,unread" facet:"true" doc:"read, unread"`
}
