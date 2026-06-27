package usecases

import (
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/efeertugrul/fileToProject/internal/core/entities"
	"github.com/efeertugrul/fileToProject/internal/core/ports"
)

type PlanApplier interface {
	ApplyPlan(plan entities.Plan) (entities.Result, error)
}

type AgentUsecase struct {
	treeUsecase   *TreeUsecase
	agentExecutor ports.AgentExecutor
	auditLogger   ports.AuditLogger
	planApplier   PlanApplier

	mu       sync.RWMutex
	planByID map[string]entities.Plan
	statuses map[string]string
}

func NewAgentUsecase(treeUsecase *TreeUsecase, agentExecutor ports.AgentExecutor, auditLogger ports.AuditLogger, planApplier PlanApplier) *AgentUsecase {
	return &AgentUsecase{
		treeUsecase:   treeUsecase,
		agentExecutor: agentExecutor,
		auditLogger:   auditLogger,
		planApplier:   planApplier,
		planByID:      make(map[string]entities.Plan),
		statuses:      make(map[string]string),
	}
}

func (u *AgentUsecase) PlanFromTreeText(treeText string) (entities.Plan, error) {
	return u.CreatePlan(treeText, ".", true)
}

func (u *AgentUsecase) CreatePlan(treeText, outputRelPath string, dryRun bool) (entities.Plan, error) {
	if strings.TrimSpace(treeText) == "" {
		return entities.Plan{}, fmt.Errorf("tree_text is required")
	}
	if u.treeUsecase == nil {
		return entities.Plan{}, fmt.Errorf("tree usecase is not configured")
	}

	root, err := u.treeUsecase.ParseTreeText(treeText)
	if err != nil {
		return entities.Plan{}, err
	}

	actions := flattenActions(root, outputRelPath)
	plan := entities.Plan{
		ID:        fmt.Sprintf("plan_%d", time.Now().UTC().UnixNano()),
		Actions:   actions,
		Summary:   fmt.Sprintf("Generated %d actions", len(actions)),
		DryRun:    dryRun,
		CreatedAt: time.Now().UTC(),
	}

	if err := u.ValidatePlan(plan); err != nil {
		return entities.Plan{}, err
	}

	u.mu.Lock()
	u.planByID[plan.ID] = plan
	u.statuses[plan.ID] = "planned"
	u.mu.Unlock()

	return plan, nil
}

func (u *AgentUsecase) ValidatePlan(plan entities.Plan) error {
	if strings.TrimSpace(plan.ID) == "" {
		return fmt.Errorf("plan id is required")
	}
	if len(plan.Actions) == 0 {
		return fmt.Errorf("plan requires at least one action")
	}

	for _, action := range plan.Actions {
		if action.Type == "" {
			return fmt.Errorf("invalid action type for path %q", action.Path)
		}
		if strings.TrimSpace(action.Path) == "" {
			return fmt.Errorf("action path is required")
		}
	}
	return nil
}

func (u *AgentUsecase) ApplyPlan(planID string) (entities.Result, error) {
	u.mu.RLock()
	plan, ok := u.planByID[planID]
	u.mu.RUnlock()
	if !ok {
		return entities.Result{}, fmt.Errorf("plan not found")
	}

	result := entities.Result{
		PlanID:      plan.ID,
		CompletedAt: time.Now().UTC(),
	}

	if plan.DryRun {
		result.Skipped = len(plan.Actions)
		u.setStatus(plan.ID, "dry_run")
		return result, nil
	}

	if u.planApplier != nil {
		applied, err := u.planApplier.ApplyPlan(plan)
		if err != nil {
			return entities.Result{}, err
		}
		u.setStatus(plan.ID, "executed")
		for _, action := range plan.Actions {
			_ = u.logAction(plan.ID, action, "system")
		}
		return applied, nil
	}

	if u.agentExecutor != nil {
		executed, err := u.agentExecutor.ExecutePlan(plan.ID)
		if err != nil {
			return entities.Result{}, err
		}
		u.setStatus(plan.ID, "executed")
		for _, action := range plan.Actions {
			_ = u.logAction(plan.ID, action, "system")
		}
		return executed, nil
	}

	result.Applied = len(plan.Actions)
	u.setStatus(plan.ID, "executed")
	for _, action := range plan.Actions {
		_ = u.logAction(plan.ID, action, "system")
	}
	return result, nil
}

func (u *AgentUsecase) GetPlan(planID string) (entities.Plan, string, bool) {
	u.mu.RLock()
	defer u.mu.RUnlock()
	plan, ok := u.planByID[planID]
	if !ok {
		return entities.Plan{}, "", false
	}
	return plan, u.statuses[planID], true
}

func (u *AgentUsecase) setStatus(planID, status string) {
	u.mu.Lock()
	defer u.mu.Unlock()
	u.statuses[planID] = status
}

func (u *AgentUsecase) logAction(planID string, action entities.Action, user string) error {
	if u.auditLogger == nil {
		return nil
	}
	return u.auditLogger.Log(ports.AuditEvent{
		PlanID:    planID,
		User:      user,
		Action:    string(action.Type),
		Path:      action.Path,
		CreatedAt: time.Now().UTC(),
	})
}

func flattenActions(root *entities.Node, outputRelPath string) []entities.Action {
	actions := make([]entities.Action, 0)

	base := filepath.Clean(outputRelPath)
	if base == "." {
		base = ""
	}

	var walk func(node *entities.Node, parent string)
	walk = func(node *entities.Node, parent string) {
		if node == nil {
			return
		}

		current := filepath.Join(parent, node.Name)
		current = filepath.ToSlash(filepath.Clean(current))

		if node.IsDir {
			actions = append(actions, entities.Action{
				Type: entities.ActionCreateDir,
				Path: current,
			})
		} else {
			actions = append(actions, entities.Action{
				Type: entities.ActionCreateFile,
				Path: current,
			})
		}

		for _, child := range node.Children {
			walk(child, current)
		}
	}

	for _, child := range root.Children {
		walk(child, base)
	}

	return actions
}
