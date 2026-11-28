package models

type Course struct {
	ID         int    `json:"ID"`
	Title      string `json:"Title"`
	Category   string `json:"Category"`
	Instructor string `json:"Instructor"`
	Duration   int    `json:"Duration"`
}
