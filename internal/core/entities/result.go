package entities

import "time"

type Result struct {
	PlanID      string    `json:"plan_id"`
	Applied     int       `json:"applied"`
	Skipped     int       `json:"skipped"`
	Errors      []string  `json:"errors,omitempty"`
	CompletedAt time.Time `json:"completed_at"`
}
