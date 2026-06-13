package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"

	"trim-win-go/internal/system"
)

// RunMenu is the double-click friendly entrypoint. It calls the same command
// handlers as the CLI path, so menu actions keep the same safety gates.
func RunMenu(ctx context.Context, stdin io.Reader, stdout io.Writer, stderr io.Writer) int {
	reader := bufio.NewReader(stdin)

	for {
		printMenu(stdout)
		choice, err := readLine(reader)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}

		fmt.Fprintln(stdout)
		switch strings.TrimSpace(strings.ToLower(choice)) {
		case "1":
			fmt.Fprintln(stdout, "Preview only. This does not change your PC.")
			fmt.Fprintln(stdout, "It shows the tiny set of tasks this version can safely represent right now.")
			fmt.Fprintln(stdout)
			runPlanCommand(ctx, "plan", nil, stdout, stderr)
			pause(reader, stdout)
		case "2":
			runTasksCommand([]string{"--ready"}, stdout, stderr)
			pause(reader, stdout)
		case "3":
			runTasksCommand(nil, stdout, stderr)
			pause(reader, stdout)
		case "4":
			fmt.Fprint(stdout, "Task ID to explain: ")
			id, err := readLine(reader)
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			runExplainCommand([]string{strings.TrimSpace(id)}, stdout, stderr)
			pause(reader, stdout)
		case "5":
			fmt.Fprintln(stdout, "This will run the currently implemented safe cleanup task:")
			fmt.Fprintln(stdout, "  Dism.exe /Online /Cleanup-Image /StartComponentCleanup")
			fmt.Fprintln(stdout)
			fmt.Fprintln(stdout, "What you should see:")
			fmt.Fprintln(stdout, "  - A Windows Administrator prompt if this window is not elevated.")
			fmt.Fprintln(stdout, "  - DISM progress such as 10%, 20%, ... 100%.")
			fmt.Fprintln(stdout, "  - The window stays open after the command finishes.")
			fmt.Fprintln(stdout)
			fmt.Fprintln(stdout, "It does not use /ResetBase and does not disable Defender, Windows Update, firewall, UAC, pagefile, or registry protections.")
			if !system.IsAdmin() {
				fmt.Fprintln(stdout, "This window is not Administrator, so TrimWin will open an elevated PowerShell for the cleanup.")
			}
			fmt.Fprint(stdout, "Type RUN to continue: ")
			confirm, err := readLine(reader)
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			if strings.TrimSpace(confirm) == "RUN" {
				if !system.IsAdmin() {
					if err := launchElevatedCleanup(); err != nil {
						fmt.Fprintf(stderr, "Could not open elevated cleanup window: %v\n", err)
						fmt.Fprintln(stdout, "Fallback: right-click trimwin.exe or TrimWin Menu.bat and choose Run as administrator, then pick option 5 again.")
					} else {
						fmt.Fprintln(stdout, "Elevated cleanup window requested. Approve the Windows prompt if it appears.")
					}
				} else {
					fmt.Fprintln(stdout, "Running cleanup now. This can take several minutes.")
					if code := runPlanCommand(ctx, "run", []string{"--task", "storage.component-cleanup", "--apply"}, stdout, stderr); code != 0 {
						fmt.Fprintln(stdout)
						fmt.Fprintln(stdout, "Cleanup did not run successfully.")
						fmt.Fprintln(stdout, "If this says administrator privileges are required, close this window and use TrimWin Menu.bat.")
					}
				}
			} else {
				fmt.Fprintln(stdout, "Cancelled.")
			}
			pause(reader, stdout)
		case "6":
			fmt.Fprint(stdout, usage)
			pause(reader, stdout)
		case "0", "q", "quit", "exit":
			fmt.Fprintln(stdout, "Goodbye.")
			return 0
		default:
			fmt.Fprintln(stdout, "Please choose 1, 2, 3, 4, 5, 6, or 0.")
			pause(reader, stdout)
		}
	}
}

func printMenu(w io.Writer) {
	fmt.Fprintln(w)
	fmt.Fprintln(w, "==============================================================")
	fmt.Fprintln(w, "  TRIMWIN")
	fmt.Fprintln(w, "  Conservative Windows cleanup planner")
	fmt.Fprintln(w, "==============================================================")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  Safety: no Defender, Windows Update, firewall, UAC, pagefile,")
	fmt.Fprintln(w, "  direct WinSxS deletion, or registry-cleaner changes.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  [1] Recommended plan")
	fmt.Fprintln(w, "      PREVIEW ONLY. Shows what would run; makes no changes.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  [2] Ready tasks")
	fmt.Fprintln(w, "      Shows tasks this version can run.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  [3] Full task catalog")
	fmt.Fprintln(w, "      Shows ready and preview-only tasks.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  [4] Explain a task")
	fmt.Fprintln(w, "      Shows risk, gates, operations, and rollback notes.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  [5] Run safe cleanup")
	fmt.Fprintln(w, "      Actually runs DISM component cleanup after typed confirmation.")
	fmt.Fprintln(w)
	fmt.Fprintln(w, "  [6] Command-line help")
	fmt.Fprintln(w, "  [0] Exit")
	fmt.Fprintln(w)
	fmt.Fprint(w, "Select: ")
}

func readLine(reader *bufio.Reader) (string, error) {
	line, err := reader.ReadString('\n')
	if err != nil && len(line) == 0 {
		return "", err
	}
	return strings.TrimRight(line, "\r\n"), nil
}

func pause(reader *bufio.Reader, w io.Writer) {
	fmt.Fprintln(w)
	fmt.Fprint(w, "Press Enter to return to the menu...")
	_, _ = readLine(reader)
}
