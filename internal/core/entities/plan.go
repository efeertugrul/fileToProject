package entities

import "time"

type Plan struct {
	ID        string    `json:"id"`
	Actions   []Action  `json:"actions"`
	Summary   string    `json:"summary"`
	DryRun    bool      `json:"dry_run"`
	CreatedAt time.Time `json:"created_at"`
}
