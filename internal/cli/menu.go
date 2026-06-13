package cli

import (
	"bufio"
	"context"
	"fmt"
	"io"
	"strings"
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
			fmt.Fprintln(stdout, "It does not use /ResetBase and does not disable Defender, Windows Update, firewall, UAC, pagefile, or registry protections.")
			fmt.Fprintln(stdout, "Administrator PowerShell may be required.")
			fmt.Fprint(stdout, "Type RUN to continue: ")
			confirm, err := readLine(reader)
			if err != nil {
				fmt.Fprintln(stderr, err)
				return 1
			}
			if strings.TrimSpace(confirm) == "RUN" {
				runPlanCommand(ctx, "run", []string{"--task", "storage.component-cleanup", "--apply"}, stdout, stderr)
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
	fmt.Fprintln(w, "      Shows what can run now without changing the PC.")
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
	fmt.Fprintln(w, "      Runs supported DISM component cleanup after typed confirmation.")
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
