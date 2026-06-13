package cli

import (
	"context"
	"flag"
	"fmt"
	"io"
	"strings"
	"text/tabwriter"

	"trim-win-go/internal/engine"
	"trim-win-go/internal/system"
	"trim-win-go/internal/tasks"
)

const usage = `trimwin cleans conservatively.

Usage:
  trimwin scan [--task id] [--risk low|medium|high|critical]
  trimwin plan [--task id] [--apply] [--risk low|medium|high|critical] [--allow-advanced]
  trimwin run  [--task id] [--apply] [--risk low|medium|high|critical] [--allow-advanced]

Default mode is dry-run. Operations execute only when --apply is passed and the current engine can represent the task safely.
`

func Run(ctx context.Context, args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) == 0 {
		fmt.Fprint(stderr, usage)
		return 2
	}

	switch args[0] {
	case "scan":
		return runPlanCommand(ctx, "scan", args[1:], stdout, stderr)
	case "plan":
		return runPlanCommand(ctx, "plan", args[1:], stdout, stderr)
	case "run":
		return runPlanCommand(ctx, "run", args[1:], stdout, stderr)
	case "help", "-h", "--help":
		fmt.Fprint(stdout, usage)
		return 0
	default:
		fmt.Fprintf(stderr, "unknown command %q\n\n%s", args[0], usage)
		return 2
	}
}

func runPlanCommand(ctx context.Context, command string, args []string, stdout io.Writer, stderr io.Writer) int {
	fs := flag.NewFlagSet(command, flag.ContinueOnError)
	fs.SetOutput(stderr)

	var taskList csvFlag
	var apply bool
	var riskText string
	var allowAdvanced bool
	fs.Var(&taskList, "task", "task id to include; may be repeated or comma-separated")
	fs.BoolVar(&apply, "apply", false, "execute allowed operations")
	fs.StringVar(&riskText, "risk", "low", "maximum allowed risk: low, medium, high, critical")
	fs.BoolVar(&allowAdvanced, "allow-advanced", false, "allow explicit opt-in tasks after other gates pass")

	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "unexpected arguments: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}
	if command == "scan" {
		apply = false
	}

	maxRisk, err := engine.RiskFromString(riskText)
	if err != nil {
		fmt.Fprintln(stderr, err)
		return 2
	}

	plan := engine.BuildPlan(tasks.EngineTasks(), engine.PlanOptions{
		Apply:          apply,
		MaxRisk:        maxRisk,
		AllowProtected: allowAdvanced,
		SelectedTasks:  taskList.Values,
		IsAdmin:        system.IsAdmin(),
	})

	switch command {
	case "scan", "plan":
		printPlan(stdout, plan)
		return planExitCode(plan)
	case "run":
		printPlan(stdout, plan)
		if plan.DryRun {
			fmt.Fprintln(stdout, "\nDry-run only. Re-run with --apply to execute allowed operations.")
			return planExitCode(plan)
		}
		if plan.RequiresOK {
			fmt.Fprintln(stderr, "plan has blocked or invalid tasks; refusing to execute")
			return 1
		}
		entries, err := engine.Runner{Executor: system.CommandExecutor{}}.Run(ctx, plan)
		printJournal(stdout, entries)
		if err != nil {
			fmt.Fprintln(stderr, err)
			return 1
		}
		return planExitCode(plan)
	default:
		return 2
	}
}

func printPlan(w io.Writer, plan engine.Plan) {
	mode := "dry-run"
	if !plan.DryRun {
		mode = "apply"
	}
	fmt.Fprintf(w, "Mode: %s\n", mode)

	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "TASK\tRISK\tSTATUS\tDESCRIPTION")
	for _, task := range plan.Tasks {
		status := "ready"
		if task.Blocked {
			status = "blocked: " + strings.Join(task.Blockers, "; ")
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", task.Task.ID, task.Task.Risk, status, task.Task.Description)
	}
	for _, skipped := range plan.Skipped {
		fmt.Fprintf(tw, "%s\t-\tskipped: %s\t-\n", skipped.TaskID, skipped.Reason)
	}
	tw.Flush()
}

func printJournal(w io.Writer, entries []engine.JournalEntry) {
	if len(entries) == 0 {
		return
	}
	fmt.Fprintln(w, "\nJournal:")
	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "TASK\tOPERATION\tSTATUS")
	for _, entry := range entries {
		fmt.Fprintf(tw, "%s\t%s\t%s\n", entry.TaskID, entry.Operation.Description, entry.Status)
	}
	tw.Flush()
}

func planExitCode(plan engine.Plan) int {
	if plan.DryRun {
		return 0
	}
	if plan.RequiresOK {
		return 1
	}
	return 0
}

type csvFlag struct {
	Values []string
}

func (f *csvFlag) String() string {
	return strings.Join(f.Values, ",")
}

func (f *csvFlag) Set(value string) error {
	for _, part := range strings.Split(value, ",") {
		part = strings.TrimSpace(part)
		if part != "" {
			f.Values = append(f.Values, part)
		}
	}
	return nil
}
