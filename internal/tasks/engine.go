package tasks

import (
	"strings"

	"trim-win-go/internal/engine"
)

// EngineTasks converts the task catalog into the execution engine's stable
// planning model. The catalog remains the source of product/task metadata.
func EngineTasks() []engine.Task {
	manifest := Manifest()
	out := make([]engine.Task, 0, len(manifest))
	for _, task := range manifest {
		out = append(out, toEngineTask(task))
	}
	return out
}

func toEngineTask(task Task) engine.Task {
	ops := make([]engine.Operation, 0, len(task.Actions))
	for _, action := range task.Actions {
		ops = append(ops, toEngineOperation(action))
	}

	return engine.Task{
		ID:             task.ID,
		Title:          task.Title,
		Description:    task.Description,
		Risk:           toEngineRisk(task.Risk),
		DefaultEnabled: task.DefaultEnabled,
		RequiresAdmin:  hasGate(task, GateAdmin) || anyElevated(task.Actions),
		Protected:      hasGate(task, GateExplicitOptIn),
		Reversible:     task.Rollback != "",
		Operations:     ops,
		JournalMetadata: map[string]string{
			"category": task.Category,
			"rollback": task.Rollback,
			"gates":    gatesText(task.Gates),
		},
	}
}

func toEngineRisk(risk Risk) engine.Risk {
	switch risk {
	case RiskDiagnostic, RiskLow:
		return engine.RiskLow
	case RiskModerate:
		return engine.RiskMedium
	case RiskHigh:
		return engine.RiskHigh
	default:
		return engine.RiskCritical
	}
}

func toEngineOperation(action Action) engine.Operation {
	description := action.Command
	if len(action.Args) > 0 {
		description += " " + strings.Join(action.Args, " ")
	}

	if action.CheckOnly {
		return engine.Operation{
			Kind:        engine.OperationScan,
			Description: description,
			Command:     action.Command,
			Args:        action.Args,
		}
	}

	if action.Kind == CommandManual {
		return engine.Operation{
			Kind:        engine.OperationUnsupported,
			Description: description,
			Command:     action.Command,
			Args:        action.Args,
		}
	}

	if action.Kind == CommandPowerShell {
		command := strings.TrimSpace(action.Command + " " + strings.Join(action.Args, " "))
		return engine.Operation{
			Kind:        engine.OperationCommand,
			Description: description,
			Command:     "powershell.exe",
			Args:        []string{"-NoProfile", "-ExecutionPolicy", "Bypass", "-Command", command},
		}
	}

	if action.Kind == CommandExe {
		return engine.Operation{
			Kind:        engine.OperationCommand,
			Description: description,
			Command:     action.Command,
			Args:        action.Args,
		}
	}

	return engine.Operation{
		Kind:        engine.OperationUnsupported,
		Description: description,
		Command:     action.Command,
		Args:        action.Args,
	}
}

func anyElevated(actions []Action) bool {
	for _, action := range actions {
		if action.Elevated {
			return true
		}
	}
	return false
}

func gatesText(gates []Gate) string {
	parts := make([]string, 0, len(gates))
	for _, gate := range gates {
		parts = append(parts, string(gate))
	}
	return strings.Join(parts, ",")
}
