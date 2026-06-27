package audit

import (
	"sync"

	"github.com/efeertugrul/fileToProject/internal/core/ports"
)

type InMemoryAuditLogger struct {
	mu     sync.RWMutex
	events []ports.AuditEvent
}

func NewInMemoryAuditLogger() *InMemoryAuditLogger {
	return &InMemoryAuditLogger{
		events: make([]ports.AuditEvent, 0),
	}
}

func (l *InMemoryAuditLogger) Log(event ports.AuditEvent) error {
	l.mu.Lock()
	defer l.mu.Unlock()
	l.events = append(l.events, event)
	return nil
}

func (l *InMemoryAuditLogger) ListByPlan(planID string) ([]ports.AuditEvent, error) {
	l.mu.RLock()
	defer l.mu.RUnlock()

	filtered := make([]ports.AuditEvent, 0)
	for _, event := range l.events {
		if event.PlanID == planID {
			filtered = append(filtered, event)
		}
	}
	return filtered, nil
}
