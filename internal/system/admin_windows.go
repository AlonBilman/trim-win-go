//go:build windows

package system

import (
	"bytes"
	"context"
	"os/exec"
	"strings"
	"time"
)

func IsAdmin() bool {
	ctx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
	defer cancel()

	out, err := exec.CommandContext(ctx, "whoami", "/groups").Output()
	if err != nil {
		return false
	}

	lower := bytes.ToLower(out)
	return bytes.Contains(lower, []byte("s-1-5-32-544")) && strings.Contains(string(lower), "enabled")
}
