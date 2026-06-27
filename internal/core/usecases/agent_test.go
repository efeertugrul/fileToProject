package usecases

import "testing"

func TestAgentCreatePlanAndDryRunApply(t *testing.T) {
	treeUC := NewTreeUsecase(nil)
	agentUC := NewAgentUsecase(treeUC, nil, nil, nil)

	plan, err := agentUC.CreatePlan("demo/\n│── README.md", "output", true)
	if err != nil {
		t.Fatalf("CreatePlan() error = %v", err)
	}

	if len(plan.Actions) == 0 {
		t.Fatal("expected at least one action")
	}

	result, err := agentUC.ApplyPlan(plan.ID)
	if err != nil {
		t.Fatalf("ApplyPlan() error = %v", err)
	}
	if result.Skipped == 0 {
		t.Fatal("expected dry-run apply to skip actions")
	}
}
