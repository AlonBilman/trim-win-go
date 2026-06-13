package engine

import (
	"testing"
	"time"
)

func TestBuildPlanDefaultsToDryRun(t *testing.T) {
	plan := BuildPlan(DefaultTasks(), PlanOptions{Now: time.Unix(10, 0)})

	if !plan.DryRun {
		t.Fatal("expected dry-run plan by default")
	}
	if len(plan.Tasks) == 0 {
		t.Fatal("expected default tasks")
	}
	for _, task := range plan.Tasks {
		if task.Blocked {
			t.Fatalf("expected default task %q to be runnable, blockers: %v", task.Task.ID, task.Blockers)
		}
	}
}

func TestBuildPlanBlocksHighRiskByDefault(t *testing.T) {
	tasks := []Task{{
		ID:          "dangerous-delete",
		Title:       "Dangerous delete",
		Risk:        RiskHigh,
		Reversible:  false,
		Operations:  []Operation{{Kind: OperationDelete, Target: "C:\\Windows\\Temp"}},
		Description: "Delete files from a sensitive location.",
	}}

	plan := BuildPlan(tasks, PlanOptions{Apply: true, IsAdmin: true})

	if len(plan.Tasks) != 1 {
		t.Fatalf("expected one planned task, got %d", len(plan.Tasks))
	}
	if !plan.Tasks[0].Blocked {
		t.Fatal("expected high-risk task to be blocked by default")
	}
	if !plan.RequiresOK {
		t.Fatal("expected blocked plan to require explicit approval")
	}
}

func TestBuildPlanBlocksProtectedWindowsAreas(t *testing.T) {
	tasks := []Task{{
		ID:          "clear-prefetch",
		Title:       "Clear prefetch",
		Risk:        RiskLow,
		Operations:  []Operation{{Kind: OperationDelete, Target: "C:\\Windows\\Prefetch"}},
		Description: "Nuke prefetch files.",
	}}

	plan := BuildPlan(tasks, PlanOptions{Apply: true, IsAdmin: true, MaxRisk: RiskHigh})

	if !plan.Tasks[0].Blocked {
		t.Fatal("expected protected prefetch task to be blocked")
	}
}

func TestBuildPlanAllowsExplicitRiskButStillRequiresProtectedGate(t *testing.T) {
	tasks := []Task{{
		ID:          "update-cache",
		Title:       "Windows Update cache cleanup",
		Risk:        RiskHigh,
		Protected:   true,
		Operations:  []Operation{{Kind: OperationDelete, Target: "C:\\Windows\\SoftwareDistribution"}},
		Description: "Windows Update cache cleanup.",
	}}

	plan := BuildPlan(tasks, PlanOptions{Apply: true, IsAdmin: true, MaxRisk: RiskHigh})

	if !plan.Tasks[0].Blocked {
		t.Fatal("expected protected task to remain blocked without protected override")
	}

	plan = BuildPlan(tasks, PlanOptions{Apply: true, IsAdmin: true, MaxRisk: RiskHigh, AllowProtected: true})
	if plan.Tasks[0].Blocked {
		t.Fatalf("expected explicit protected override to unblock task, blockers: %v", plan.Tasks[0].Blockers)
	}
}

func TestBuildPlanSelectionDoesNotLeakFollowingTasks(t *testing.T) {
	tasks := []Task{
		{ID: "first", Risk: RiskLow},
		{ID: "second", Risk: RiskLow},
		{ID: "third", Risk: RiskLow},
	}

	plan := BuildPlan(tasks, PlanOptions{SelectedTasks: []string{"second"}})

	if len(plan.Tasks) != 1 {
		t.Fatalf("expected one selected task, got %d", len(plan.Tasks))
	}
	if plan.Tasks[0].Task.ID != "second" {
		t.Fatalf("selected task = %q, want second", plan.Tasks[0].Task.ID)
	}
}
