package tasks

import (
	"strings"
	"testing"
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
