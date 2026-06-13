package engine

import (
	"fmt"
	"slices"
	"strings"
	"time"
)

var protectedTerms = []string{
	"defender",
	"windows defender",
	"windows update",
	"update cache",
	"pagefile",
	"prefetch",
	"service",
}

const (
	gateConfirmation = "confirmation"
	gateRestorePoint = "restore_point_recommended"
)

func DefaultTasks() []Task {
	return []Task{
		{
			ID:             "scan-temp",
			Title:          "Scan temporary directories",
			Description:    "Estimate cleanup candidates in user and system temporary directories.",
			Risk:           RiskLow,
			DefaultEnabled: true,
			RequiresAdmin:  false,
			Protected:      false,
			Reversible:     true,
			Operations: []Operation{
				{Kind: OperationScan, Description: "Inspect temporary directories without deleting files", Target: "%TEMP%"},
			},
			JournalMetadata: map[string]string{"category": "temporary-files"},
		},
		{
			ID:             "scan-recycle-bin",
			Title:          "Scan recycle bin",
			Description:    "Report whether recycle bin cleanup might be useful.",
			Risk:           RiskLow,
			DefaultEnabled: true,
			RequiresAdmin:  false,
			Protected:      false,
			Reversible:     true,
			Operations: []Operation{
				{Kind: OperationScan, Description: "Inspect recycle bin state", Target: "Recycle Bin"},
			},
			JournalMetadata: map[string]string{"category": "recycle-bin"},
		},
	}
}

func BuildPlan(tasks []Task, opts PlanOptions) Plan {
	now := opts.Now
	if now.IsZero() {
		now = time.Now()
	}
	maxRisk := opts.MaxRisk
	if maxRisk == "" {
		maxRisk = RiskLow
	}

	plan := Plan{
		DryRun:    !opts.Apply,
		CreatedAt: now,
	}

	selected := map[string]bool{}
	for _, id := range opts.SelectedTasks {
		selected[id] = true
	}
	filterBySelection := len(selected) > 0

	for _, task := range tasks {
		if !filterBySelection && !task.DefaultEnabled {
			continue
		}
		if filterBySelection && !selected[task.ID] {
			continue
		}

		if filterBySelection {
			delete(selected, task.ID)
		}

		planned := PlannedTask{
			Task:       task,
			Operations: slices.Clone(task.Operations),
		}

		if exceedsRisk(task.Risk, maxRisk) {
			planned.Blocked = true
			planned.Blockers = append(planned.Blockers, fmt.Sprintf("risk %q exceeds allowed risk %q", task.Risk, maxRisk))
		}
		if task.RequiresAdmin && !opts.IsAdmin {
			planned.Blocked = true
			planned.Blockers = append(planned.Blockers, "administrator privileges required")
		}
		if isProtectedTask(task) && !opts.AllowProtected {
			planned.Blocked = true
			planned.Blockers = append(planned.Blockers, "protected Windows area is intentionally gated")
		}
		if task.Protected && !filterBySelection {
			planned.Blocked = true
			planned.Blockers = append(planned.Blockers, "explicit opt-in task must be selected with --task")
		}
		if hasGate(task, gateConfirmation) {
			planned.Blocked = true
			planned.Blockers = append(planned.Blockers, "task-specific confirmation gate is not implemented")
		}
		if hasGate(task, gateRestorePoint) {
			planned.Blocked = true
			planned.Blockers = append(planned.Blockers, "restore point gate is not implemented")
		}
		if isDestructiveTask(task) && !task.Reversible {
			planned.Blocked = true
			planned.Blockers = append(planned.Blockers, "destructive operation has no reversible journal gate")
		}
		for _, op := range task.Operations {
			if op.Kind == OperationUnsupported {
				planned.Blocked = true
				planned.Blockers = append(planned.Blockers, "operation is cataloged but not implemented by the executor yet")
				break
			}
		}

		if planned.Blocked {
			plan.RequiresOK = true
		}
		plan.Tasks = append(plan.Tasks, planned)
	}

	for id := range selected {
		plan.Skipped = append(plan.Skipped, SkippedTask{TaskID: id, Reason: "unknown task", Blocked: true})
		plan.RequiresOK = true
	}

	return plan
}

func RunnableTasks(plan Plan) []PlannedTask {
	var runnable []PlannedTask
	for _, task := range plan.Tasks {
		if !task.Blocked {
			runnable = append(runnable, task)
		}
	}
	return runnable
}

func RiskFromString(value string) (Risk, error) {
	switch Risk(strings.ToLower(strings.TrimSpace(value))) {
	case "", RiskLow:
		return RiskLow, nil
	case RiskMedium:
		return RiskMedium, nil
	case RiskHigh:
		return RiskHigh, nil
	case RiskCritical:
		return RiskCritical, nil
	default:
		return "", fmt.Errorf("unknown risk level %q", value)
	}
}

func exceedsRisk(actual Risk, allowed Risk) bool {
	return riskRank(actual) > riskRank(allowed)
}

func riskRank(risk Risk) int {
	switch risk {
	case RiskLow:
		return 1
	case RiskMedium:
		return 2
	case RiskHigh:
		return 3
	case RiskCritical:
		return 4
	default:
		return 4
	}
}

func isProtectedTask(task Task) bool {
	if task.Protected {
		return true
	}
	text := strings.ToLower(strings.Join([]string{task.ID, task.Title, task.Description}, " "))
	for _, op := range task.Operations {
		text += " " + strings.ToLower(strings.Join([]string{
			op.Description,
			op.Command,
			strings.Join(op.Args, " "),
			op.Target,
		}, " "))
	}
	for _, term := range protectedTerms {
		if strings.Contains(text, term) {
			return true
		}
	}
	return false
}

func hasGate(task Task, gate string) bool {
	for _, candidate := range strings.Split(task.JournalMetadata["gates"], ",") {
		if strings.TrimSpace(candidate) == gate {
			return true
		}
	}
	return false
}

func isDestructiveTask(task Task) bool {
	for _, op := range task.Operations {
		if op.Kind == OperationDelete {
			return true
		}
		text := strings.ToLower(strings.Join(append([]string{
			op.Description,
			op.Command,
			op.Target,
		}, op.Args...), " "))
		if strings.Contains(text, "delete") || strings.Contains(text, "remove") {
			return true
		}
	}
	return false
}
