//go:build windows

package system

import (
	"context"
	"os/exec"
	"time"
)

func IsAdmin() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	return exec.CommandContext(ctx, "net", "session").Run() == nil
}
