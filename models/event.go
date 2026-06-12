package models

type Event struct {
	ID        int    `json:"id"`
	Phone     string `json:"phone"`
	Country   string `json:"country"`
	Duration  int    `json:"duration"`
	EventType string `json:"event_type"`
}
