package system

import (
	"context"
	"fmt"
	"os/exec"

	"trim-win-go/internal/engine"
)

type CommandExecutor struct{}

func (CommandExecutor) Execute(ctx context.Context, op engine.Operation, dryRun bool) error {
	if dryRun || op.Kind == engine.OperationScan {
		return nil
	}
	if op.Kind != engine.OperationCommand {
		return fmt.Errorf("operation %q is not executable by command executor", op.Kind)
	}
	if op.Command == "" {
		return fmt.Errorf("command operation requires command")
	}

	cmd := exec.CommandContext(ctx, op.Command, op.Args...)
	return cmd.Run()
}
