package model

import (
	_ "encoding/json"
	_ "log"
)

type Projects struct {
	Name      string `json:"name"`
	Completed bool   `json:"completed"`
}

type Logs struct {
	Date   string `json:"date"`
	Action string `json:"action"`
}

type Team struct {
	Name    string     `json:"name"`
	Leader  bool       `json:"leader"`
	Project []Projects `json:"projects"`
}

type Data struct {
	Id      string `json:"id"`
	Name    string `json:"name"`
	Age     int    `json:"age"`
	Score   int    `json:"score"`
	Active  bool   `json:"active"`
	Country string `json:"country"`
	Team    Team   `json:"team"`
	Logs    []Logs `json:"logs"`
}

type Par struct {
	Chave string `json:"chave"`
	Valor int    `json:"valor"`
}

type Insights struct {
	TotalMembros     int
	Leaders          int
	FinishedProjects int
	ActivePercentage int64
	ActiveMembers    int
}
