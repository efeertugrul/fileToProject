package ports

import "time"

type AuditEvent struct {
	PlanID    string    `json:"plan_id"`
	User      string    `json:"user"`
	Action    string    `json:"action"`
	Path      string    `json:"path"`
	Diff      string    `json:"diff,omitempty"`
	CreatedAt time.Time `json:"created_at"`
}

type AuditLogger interface {
	Log(event AuditEvent) error
	ListByPlan(planID string) ([]AuditEvent, error)
}
