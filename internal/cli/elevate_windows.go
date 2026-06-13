//go:build windows

package cli

import (
	"fmt"
	"os"
	"os/exec"
	"strings"
)

func launchElevatedCleanup() error {
	exe, err := os.Executable()
	if err != nil {
		return err
	}

	command := fmt.Sprintf(
		"& %s run --task storage.component-cleanup --apply; Write-Host ''; Read-Host 'Press Enter to close'",
		powerShellQuote(exe),
	)
	args := []string{
		"-NoProfile",
		"-ExecutionPolicy", "Bypass",
		"-Command",
		"Start-Process",
		"-FilePath", "powershell.exe",
		"-Verb", "RunAs",
		"-ArgumentList", powerShellQuote("-NoProfile -ExecutionPolicy Bypass -NoExit -Command " + powerShellQuote(command)),
	}

	return exec.Command("powershell.exe", args...).Run()
}

func powerShellQuote(value string) string {
	return "'" + strings.ReplaceAll(value, "'", "''") + "'"
}
