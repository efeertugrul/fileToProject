package ports

import "github.com/efeertugrul/fileToProject/internal/core/entities"

type AgentExecutor interface {
	PlanFromText(treeText string) (entities.Plan, error)
	ExecutePlan(planID string) (entities.Result, error)
	CreateFromTree(root string, node *entities.Node, dryRun bool) (entities.Plan, error)
}
