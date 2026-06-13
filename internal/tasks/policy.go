package tasks

import (
	"fmt"
	"strings"
)

var prohibitedCommandTerms = []string{
	"disableantispyware",
	"disablerealtimemonitoring",
	"set-mppreference",
	"wuauserv disabled",
	"mpssvc disabled",
	"set-netfirewallprofile -enabled false",
	"enablelua 0",
	"bcdedit /set",
	"delete shadows /all /quiet",
	"resetbase",
	"winsxs",
	"pagefile",
	"registry cleaner",
	"disable-uac",
	"secureboot",
	"tpm",
}

var unimplementedRuntimeGates = []Gate{
	GateConfirmation,
	GateTypedConfirmation,
	GateRestorePoint,
	GateWarnPowerChange,
	GateSupportedPathOnly,
}

// ValidateManifest checks the built-in safety policy that every executor and
// UI should preserve when consuming task metadata.
func ValidateManifest(manifest []Task) error {
	seen := map[string]struct{}{}
	for _, task := range manifest {
		if task.ID == "" {
			return fmt.Errorf("task with title %q has empty ID", task.Title)
		}
		if _, ok := seen[task.ID]; ok {
			return fmt.Errorf("duplicate task ID %q", task.ID)
		}
		seen[task.ID] = struct{}{}

		if task.Risk == "" {
			return fmt.Errorf("%s has empty risk", task.ID)
		}
		if task.Risk == RiskForbidden {
			return fmt.Errorf("%s uses forbidden risk class in runnable manifest", task.ID)
		}
		if task.DefaultEnabled && (task.Risk == RiskModerate || task.Risk == RiskHigh) {
			return fmt.Errorf("%s is default-enabled with risk %s", task.ID, task.Risk)
		}
		if (task.Risk == RiskModerate || task.Risk == RiskHigh) && !hasGate(task, GateExplicitOptIn) {
			return fmt.Errorf("%s is %s without explicit opt-in gate", task.ID, task.Risk)
		}
		if task.Risk == RiskHigh && !hasGate(task, GateConfirmation) {
			return fmt.Errorf("%s is high risk without confirmation gate", task.ID)
		}
		if strings.HasPrefix(task.ID, "advanced.") && task.DefaultEnabled {
			return fmt.Errorf("%s is advanced but default-enabled", task.ID)
		}
		if strings.HasPrefix(task.ID, "advanced.") && !hasGate(task, GateExplicitOptIn) {
			return fmt.Errorf("%s is advanced without explicit opt-in", task.ID)
		}
		if task.DefaultEnabled {
			for _, action := range task.Actions {
				if action.Kind == CommandBuiltin || action.Kind == CommandManual {
					return fmt.Errorf("%s is default-enabled with unsupported action %q", task.ID, action.Command)
				}
			}
		}
		if hasAnyGate(task, unimplementedRuntimeGates) {
			if !hasUnsupportedAction(task) {
				return fmt.Errorf("%s has unimplemented runtime gates but no unsupported catalog action", task.ID)
			}
			for _, action := range task.Actions {
				if isMutatingExecutable(action) {
					return fmt.Errorf("%s has unimplemented runtime gates with executable mutating action %q", task.ID, action.Command)
				}
			}
		}
		if err := validateActions(task); err != nil {
			return err
		}
	}
	return nil
}

func validateActions(task Task) error {
	for _, action := range task.Actions {
		combined := strings.ToLower(action.Command + " " + strings.Join(action.Args, " "))
		for _, term := range prohibitedCommandTerms {
			if strings.Contains(combined, term) {
				return fmt.Errorf("%s contains prohibited command term %q", task.ID, term)
			}
		}
	}
	return nil
}

func hasGate(task Task, gate Gate) bool {
	for _, candidate := range task.Gates {
		if candidate == gate {
			return true
		}
	}
	return false
}

func hasAnyGate(task Task, gates []Gate) bool {
	for _, gate := range gates {
		if hasGate(task, gate) {
			return true
		}
	}
	return false
}

func hasUnsupportedAction(task Task) bool {
	for _, action := range task.Actions {
		if action.Kind == CommandManual || action.Kind == CommandBuiltin {
			return true
		}
	}
	return false
}

func isMutatingExecutable(action Action) bool {
	if action.CheckOnly {
		return false
	}
	return action.Kind == CommandPowerShell || action.Kind == CommandExe
}
