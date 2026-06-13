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
		ID:             "dangerous-delete",
		Title:          "Dangerous delete",
		Risk:           RiskHigh,
		DefaultEnabled: true,
		Reversible:     false,
		Operations:     []Operation{{Kind: OperationDelete, Target: "C:\\Windows\\Temp"}},
		Description:    "Delete files from a sensitive location.",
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
		ID:             "clear-prefetch",
		Title:          "Clear prefetch",
		Risk:           RiskLow,
		DefaultEnabled: true,
		Operations:     []Operation{{Kind: OperationDelete, Target: "C:\\Windows\\Prefetch"}},
		Description:    "Nuke prefetch files.",
	}}

	plan := BuildPlan(tasks, PlanOptions{Apply: true, IsAdmin: true, MaxRisk: RiskHigh})

	if !plan.Tasks[0].Blocked {
		t.Fatal("expected protected prefetch task to be blocked")
	}
}

func TestBuildPlanBroadProtectedOverrideDoesNotBypassDestructiveGate(t *testing.T) {
	tasks := []Task{{
		ID:             "update-cache",
		Title:          "Windows Update cache cleanup",
		Risk:           RiskHigh,
		DefaultEnabled: true,
		Protected:      true,
		Operations:     []Operation{{Kind: OperationDelete, Target: "C:\\Windows\\SoftwareDistribution"}},
		Description:    "Windows Update cache cleanup.",
	}}

	plan := BuildPlan(tasks, PlanOptions{Apply: true, IsAdmin: true, MaxRisk: RiskHigh})

	if !plan.Tasks[0].Blocked {
		t.Fatal("expected protected task to remain blocked without protected override")
	}

	plan = BuildPlan(tasks, PlanOptions{Apply: true, IsAdmin: true, MaxRisk: RiskHigh, AllowProtected: true})
	if !plan.Tasks[0].Blocked {
		t.Fatal("expected broad protected override not to unblock destructive task")
	}
}

func TestBuildPlanSelectionDoesNotLeakFollowingTasks(t *testing.T) {
	tasks := []Task{
		{ID: "first", Risk: RiskLow, DefaultEnabled: true},
		{ID: "second", Risk: RiskLow, DefaultEnabled: true},
		{ID: "third", Risk: RiskLow, DefaultEnabled: true},
	}

	plan := BuildPlan(tasks, PlanOptions{SelectedTasks: []string{"second"}})

	if len(plan.Tasks) != 1 {
		t.Fatalf("expected one selected task, got %d", len(plan.Tasks))
	}
	if plan.Tasks[0].Task.ID != "second" {
		t.Fatalf("selected task = %q, want second", plan.Tasks[0].Task.ID)
	}
}

func TestBuildPlanSkipsNonDefaultTasksWithoutSelection(t *testing.T) {
	tasks := []Task{
		{ID: "default", Risk: RiskLow, DefaultEnabled: true},
		{ID: "cataloged", Risk: RiskLow},
	}

	plan := BuildPlan(tasks, PlanOptions{})

	if len(plan.Tasks) != 1 {
		t.Fatalf("expected one default task, got %d", len(plan.Tasks))
	}
	if plan.Tasks[0].Task.ID != "default" {
		t.Fatalf("planned task = %q, want default", plan.Tasks[0].Task.ID)
	}
}

func TestBuildPlanUnknownSelectionRequiresOK(t *testing.T) {
	plan := BuildPlan([]Task{{ID: "known", Risk: RiskLow, DefaultEnabled: true}}, PlanOptions{
		Apply:         true,
		SelectedTasks: []string{"missing"},
	})

	if !plan.RequiresOK {
		t.Fatal("expected unknown selected task to require OK")
	}
	if len(plan.Skipped) != 1 || !plan.Skipped[0].Blocked {
		t.Fatalf("expected blocked skipped task, got %#v", plan.Skipped)
	}
}

func TestBuildPlanRequiresExplicitSelectionForProtectedOptInTasks(t *testing.T) {
	plan := BuildPlan([]Task{{
		ID:             "advanced.ready-looking",
		Risk:           RiskLow,
		DefaultEnabled: true,
		Protected:      true,
		Reversible:     true,
		Operations:     []Operation{{Kind: OperationScan, Description: "inspect advanced state"}},
	}}, PlanOptions{
		Apply:          true,
		AllowProtected: true,
	})

	if len(plan.Tasks) != 1 {
		t.Fatalf("expected one planned task, got %d", len(plan.Tasks))
	}
	if !plan.Tasks[0].Blocked {
		t.Fatal("expected protected opt-in task to require explicit --task selection")
	}
}

func TestBuildPlanBlocksUnsupportedConfirmationAndRestoreGates(t *testing.T) {
	plan := BuildPlan([]Task{{
		ID:         "advanced.confirmed-operation",
		Risk:       RiskHigh,
		Protected:  true,
		Reversible: true,
		Operations: []Operation{{Kind: OperationCommand, Command: "tool.exe", Args: []string{"safe"}}},
		JournalMetadata: map[string]string{
			"gates": "confirmation,restore_point_recommended",
		},
	}}, PlanOptions{
		Apply:          true,
		MaxRisk:        RiskHigh,
		AllowProtected: true,
		SelectedTasks:  []string{"advanced.confirmed-operation"},
		IsAdmin:        true,
	})

	if len(plan.Tasks) != 1 {
		t.Fatalf("expected one planned task, got %d", len(plan.Tasks))
	}
	if !plan.Tasks[0].Blocked {
		t.Fatal("expected confirmation and restore gates to remain blocked until implemented")
	}
}
