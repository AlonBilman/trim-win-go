package tasks

import (
	"strings"
	"testing"

	"trim-win-go/internal/engine"
)

func TestManifestValidatesSafetyPolicy(t *testing.T) {
	if err := ValidateManifest(Manifest()); err != nil {
		t.Fatalf("manifest safety validation failed: %v", err)
	}
}

func TestDefaultTasksStayDiagnosticOrLowRisk(t *testing.T) {
	for _, task := range Manifest() {
		if !task.DefaultEnabled {
			continue
		}
		if task.Risk != RiskDiagnostic && task.Risk != RiskLow {
			t.Fatalf("%s is default-enabled with risk %s", task.ID, task.Risk)
		}
		if hasGate(task, GateExplicitOptIn) {
			t.Fatalf("%s is default-enabled but requires explicit opt-in", task.ID)
		}
		if hasAnyGate(task, unimplementedRuntimeGates) {
			t.Fatalf("%s is default-enabled but has unimplemented runtime gates: %v", task.ID, task.Gates)
		}
		for _, action := range task.Actions {
			if action.Kind == CommandBuiltin || action.Kind == CommandManual {
				t.Fatalf("%s is default-enabled with unsupported action %q", task.ID, action.Command)
			}
		}
	}
}

func TestDefaultEngineTasksHaveNoUnsupportedOperations(t *testing.T) {
	plan := engine.BuildPlan(EngineTasks(), engine.PlanOptions{
		Apply:   true,
		MaxRisk: engine.RiskLow,
		IsAdmin: true,
	})
	for _, planned := range plan.Tasks {
		if !planned.Task.DefaultEnabled {
			t.Fatalf("non-default task %s leaked into default plan", planned.Task.ID)
		}
		for _, op := range planned.Operations {
			if op.Kind == engine.OperationUnsupported {
				t.Fatalf("default task %s has unsupported operation %q", planned.Task.ID, op.Description)
			}
		}
	}
}

func TestAdvancedTasksRequireOptInAndConfirmation(t *testing.T) {
	for _, task := range Manifest() {
		if !strings.HasPrefix(task.ID, "advanced.") {
			continue
		}
		if task.DefaultEnabled {
			t.Fatalf("%s must not be default-enabled", task.ID)
		}
		if task.Risk != RiskHigh {
			t.Fatalf("%s should be high risk, got %s", task.ID, task.Risk)
		}
		if !hasGate(task, GateExplicitOptIn) {
			t.Fatalf("%s missing explicit opt-in gate", task.ID)
		}
		if !hasGate(task, GateConfirmation) {
			t.Fatalf("%s missing confirmation gate", task.ID)
		}
	}
}

func TestDISMComponentCleanupAvoidsResetBase(t *testing.T) {
	task := findTask(t, "storage.component-cleanup")
	joined := actionText(task)
	if !strings.Contains(joined, "/startcomponentcleanup") {
		t.Fatalf("component cleanup missing /StartComponentCleanup: %s", joined)
	}
	if strings.Contains(joined, "/resetbase") {
		t.Fatalf("component cleanup must not include /ResetBase: %s", joined)
	}
}

func TestDefenderTaskOnlyRunsQuickScan(t *testing.T) {
	task := findTask(t, "security.defender-quick-scan")
	joined := actionText(task)
	if !strings.Contains(joined, "start-mpscan") || !strings.Contains(joined, "quickscan") {
		t.Fatalf("Defender task should run a quick scan: %s", joined)
	}
	for _, forbidden := range []string{"disableantispyware", "disablerealtimemonitoring", "set-mppreference"} {
		if strings.Contains(joined, forbidden) {
			t.Fatalf("Defender task contains forbidden operation %q: %s", forbidden, joined)
		}
	}
}

func TestRestorePointDeletionIsCatalogOnly(t *testing.T) {
	task := findTask(t, "advanced.restore-point-deletion")
	if !hasGate(task, GateTypedConfirmation) {
		t.Fatal("restore point deletion must require typed confirmation")
	}
	for _, action := range task.Actions {
		if isMutatingExecutable(action) {
			t.Fatalf("restore point deletion must not be executable until typed confirmation exists: %+v", action)
		}
	}

	plan := engine.BuildPlan(EngineTasks(), engine.PlanOptions{
		Apply:          true,
		MaxRisk:        engine.RiskHigh,
		AllowProtected: true,
		SelectedTasks:  []string{"advanced.restore-point-deletion"},
		IsAdmin:        true,
	})
	if len(plan.Tasks) != 1 {
		t.Fatalf("expected selected restore task, got %d", len(plan.Tasks))
	}
	if !plan.Tasks[0].Blocked {
		t.Fatal("restore point deletion must remain blocked by unsupported catalog action")
	}
	if !containsBlocker(plan.Tasks[0].Blockers, "operation is cataloged but not implemented") {
		t.Fatalf("restore point deletion blocked for wrong reason: %v", plan.Tasks[0].Blockers)
	}
}

func TestUnimplementedGateTasksAreCatalogOnly(t *testing.T) {
	for _, task := range Manifest() {
		if !hasAnyGate(task, unimplementedRuntimeGates) {
			continue
		}
		if task.DefaultEnabled {
			t.Fatalf("%s has unimplemented gates and must not be default-enabled", task.ID)
		}
		if !hasUnsupportedAction(task) {
			t.Fatalf("%s has unimplemented gates but no unsupported catalog action", task.ID)
		}
		for _, action := range task.Actions {
			if isMutatingExecutable(action) {
				t.Fatalf("%s has unimplemented gates with executable mutating action %q", task.ID, action.Command)
			}
		}
	}
}

func TestPolicyRejectsProhibitedCommandTerms(t *testing.T) {
	bad := []Task{
		{
			ID:    "bad.defender-disable",
			Title: "Bad Defender Disable",
			Risk:  RiskLow,
			Actions: []Action{
				{Kind: CommandPowerShell, Command: "Set-MpPreference", Args: []string{"-DisableRealtimeMonitoring", "$true"}},
			},
		},
	}
	if err := ValidateManifest(bad); err == nil {
		t.Fatal("expected prohibited command validation error")
	}
}

func findTask(t *testing.T, id string) Task {
	t.Helper()
	for _, task := range Manifest() {
		if task.ID == id {
			return task
		}
	}
	t.Fatalf("task %s not found", id)
	return Task{}
}

func actionText(task Task) string {
	parts := make([]string, 0, len(task.Actions))
	for _, action := range task.Actions {
		parts = append(parts, action.Command+" "+strings.Join(action.Args, " "))
	}
	return strings.ToLower(strings.Join(parts, " "))
}

func containsBlocker(blockers []string, want string) bool {
	for _, blocker := range blockers {
		if strings.Contains(blocker, want) {
			return true
		}
	}
	return false
}
