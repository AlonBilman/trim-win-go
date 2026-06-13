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
  trimwin plan [--task id] [--apply] [--max-risk low|medium|high|critical] [--allow-advanced]
  trimwin run  [--task id] [--apply] [--max-risk low|medium|high|critical] [--allow-advanced]
  trimwin tasks [--ready] [--catalog-only]
  trimwin explain <task-id>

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
	case "tasks":
		return runTasksCommand(args[1:], stdout, stderr)
	case "explain":
		return runExplainCommand(args[1:], stdout, stderr)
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
	fs.StringVar(&riskText, "max-risk", "low", "maximum allowed risk: low, medium, high, critical")
	fs.StringVar(&riskText, "risk", "low", "alias for --max-risk")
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
	ready, blocked, skipped := planCounts(plan)
	fmt.Fprintf(w, "TrimWin plan: %s\n", mode)
	fmt.Fprintf(w, "Ready now: %d task(s). Not runnable: %d task(s). Unknown/skipped: %d task(s).\n", ready, blocked, skipped)
	fmt.Fprintln(w, "Safety promise: no Defender, Windows Update, firewall, UAC, pagefile, WinSxS deletion, or registry-cleaner changes are automated.")
	fmt.Fprintln(w)

	tw := tabwriter.NewWriter(w, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "STATUS\tTASK\tID\tRISK\tNEXT STEP")
	for _, task := range plan.Tasks {
		status := "Ready"
		next := "Can run now"
		if task.Blocked {
			status = userStatus(task.Blockers)
			next = strings.Join(task.Blockers, "; ")
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", status, task.Task.Title, task.Task.ID, task.Task.Risk, next)
	}
	for _, skipped := range plan.Skipped {
		fmt.Fprintf(tw, "Unknown\t-\t%s\t-\t%s\n", skipped.TaskID, skipped.Reason)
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

func runTasksCommand(args []string, stdout io.Writer, stderr io.Writer) int {
	fs := flag.NewFlagSet("tasks", flag.ContinueOnError)
	fs.SetOutput(stderr)

	var readyOnly bool
	var catalogOnly bool
	fs.BoolVar(&readyOnly, "ready", false, "show only tasks that can run in the default plan")
	fs.BoolVar(&catalogOnly, "catalog-only", false, "show only cataloged tasks that are not runnable yet")
	if err := fs.Parse(args); err != nil {
		return 2
	}
	if fs.NArg() != 0 {
		fmt.Fprintf(stderr, "unexpected arguments: %s\n", strings.Join(fs.Args(), " "))
		return 2
	}
	if readyOnly && catalogOnly {
		fmt.Fprintln(stderr, "--ready and --catalog-only cannot be combined")
		return 2
	}

	plan := engine.BuildPlan(tasks.EngineTasks(), engine.PlanOptions{
		Apply:   false,
		MaxRisk: engine.RiskCritical,
		IsAdmin: system.IsAdmin(),
	})
	byID := map[string]engine.PlannedTask{}
	for _, task := range plan.Tasks {
		byID[task.Task.ID] = task
	}

	tw := tabwriter.NewWriter(stdout, 0, 4, 2, ' ', 0)
	fmt.Fprintln(tw, "STATUS\tTASK\tID\tRISK")
	for _, task := range tasks.EngineTasks() {
		planned, defaultPlanned := byID[task.ID]
		status := "Catalog only"
		if defaultPlanned && !planned.Blocked {
			status = "Ready"
		} else if defaultPlanned {
			status = userStatus(planned.Blockers)
		}
		if readyOnly && status != "Ready" {
			continue
		}
		if catalogOnly && status == "Ready" {
			continue
		}
		fmt.Fprintf(tw, "%s\t%s\t%s\t%s\n", status, task.Title, task.ID, task.Risk)
	}
	tw.Flush()
	return 0
}

func runExplainCommand(args []string, stdout io.Writer, stderr io.Writer) int {
	if len(args) != 1 {
		fmt.Fprintln(stderr, "usage: trimwin explain <task-id>")
		return 2
	}

	id := args[0]
	plan := engine.BuildPlan(tasks.EngineTasks(), engine.PlanOptions{
		Apply:          false,
		MaxRisk:        engine.RiskCritical,
		AllowProtected: true,
		SelectedTasks:  []string{id},
		IsAdmin:        system.IsAdmin(),
	})
	if len(plan.Skipped) > 0 {
		fmt.Fprintf(stderr, "unknown task %q\n", id)
		return 1
	}
	if len(plan.Tasks) != 1 {
		fmt.Fprintf(stderr, "unknown task %q\n", id)
		return 1
	}

	task := plan.Tasks[0]
	fmt.Fprintf(stdout, "%s\n", task.Task.Title)
	fmt.Fprintf(stdout, "ID: %s\n", task.Task.ID)
	fmt.Fprintf(stdout, "Risk: %s\n", task.Task.Risk)
	fmt.Fprintf(stdout, "Status: %s\n", userStatus(task.Blockers))
	fmt.Fprintf(stdout, "Description: %s\n", task.Task.Description)
	if gates := task.Task.JournalMetadata["gates"]; gates != "" {
		fmt.Fprintf(stdout, "Gates: %s\n", gates)
	}
	if rollback := task.Task.JournalMetadata["rollback"]; rollback != "" {
		fmt.Fprintf(stdout, "Rollback: %s\n", rollback)
	}
	if len(task.Blockers) > 0 {
		fmt.Fprintf(stdout, "Why not runnable: %s\n", strings.Join(task.Blockers, "; "))
	}
	if len(task.Operations) > 0 {
		fmt.Fprintln(stdout, "Operations:")
		for _, op := range task.Operations {
			fmt.Fprintf(stdout, "  - %s", op.Description)
			if op.Command != "" {
				fmt.Fprintf(stdout, " [%s %s]", op.Command, strings.Join(op.Args, " "))
			}
			fmt.Fprintln(stdout)
		}
	}
	return 0
}

func planCounts(plan engine.Plan) (ready int, blocked int, skipped int) {
	for _, task := range plan.Tasks {
		if task.Blocked {
			blocked++
		} else {
			ready++
		}
	}
	return ready, blocked, len(plan.Skipped)
}

func userStatus(blockers []string) string {
	if len(blockers) == 0 {
		return "Ready"
	}
	for _, blocker := range blockers {
		switch {
		case strings.Contains(blocker, "administrator"):
			return "Needs admin"
		case strings.Contains(blocker, "confirmation") || strings.Contains(blocker, "restore point"):
			return "Preview only"
		case strings.Contains(blocker, "not implemented") || strings.Contains(blocker, "unsupported"):
			return "Preview only"
		case strings.Contains(blocker, "protected") || strings.Contains(blocker, "explicit"):
			return "Needs opt-in"
		case strings.Contains(blocker, "risk"):
			return "Risk gated"
		}
	}
	return "Not runnable"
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
