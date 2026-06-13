package tasks

import (
	"testing"

	"trim-win-go/internal/engine"
)

func TestEngineTasksExposeManifestToPlanner(t *testing.T) {
	tasks := EngineTasks()
	if len(tasks) == 0 {
		t.Fatal("expected converted engine tasks")
	}

	ids := map[string]engine.Task{}
	for _, task := range tasks {
		ids[task.ID] = task
	}

	component := ids["storage.component-cleanup"]
	if component.ID == "" {
		t.Fatal("expected component cleanup task")
	}
	if component.Risk != engine.RiskLow {
		t.Fatalf("component cleanup risk = %s, want low", component.Risk)
	}
	if !component.RequiresAdmin {
		t.Fatal("component cleanup should require admin")
	}
	if len(component.Operations) != 1 || component.Operations[0].Command != "Dism.exe" {
		t.Fatalf("component cleanup should execute DISM, got %#v", component.Operations)
	}

	advanced := ids["advanced.service-startup-change"]
	if advanced.ID == "" {
		t.Fatal("expected advanced service task")
	}
	if !advanced.Protected {
		t.Fatal("advanced explicit opt-in task should be protected in the planner")
	}
}

func TestUnsupportedBuiltinTasksAreBlockedByPlanner(t *testing.T) {
	plan := engine.BuildPlan(EngineTasks(), engine.PlanOptions{
		Apply:         true,
		MaxRisk:       engine.RiskLow,
		SelectedTasks: []string{"storage.temp-supported-paths"},
		IsAdmin:       true,
	})

	if len(plan.Tasks) != 1 {
		t.Fatalf("expected one planned task, got %d", len(plan.Tasks))
	}
	if !plan.Tasks[0].Blocked {
		t.Fatal("expected built-in cleanup task to be blocked until executor support is implemented")
	}
}
