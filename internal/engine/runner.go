package engine

import (
	"context"
	"errors"
	"time"
)

type Runner struct {
	Executor Executor
	Now      func() time.Time
}

func (r Runner) Run(ctx context.Context, plan Plan) ([]JournalEntry, error) {
	if r.Executor == nil {
		return nil, errors.New("runner requires an executor")
	}

	var entries []JournalEntry
	var runErr error
	for _, task := range RunnableTasks(plan) {
		for _, op := range task.Operations {
			entry := JournalEntry{
				Time:      r.now(),
				TaskID:    task.Task.ID,
				Operation: op,
				DryRun:    plan.DryRun,
				Status:    "ok",
				Metadata:  cloneMap(task.Task.JournalMetadata),
			}

			if err := r.Executor.Execute(ctx, op, plan.DryRun); err != nil {
				entry.Status = "error"
				entry.Error = err.Error()
				if runErr == nil {
					runErr = err
				}
			}
			entries = append(entries, entry)
		}
	}

	return entries, runErr
}

func (r Runner) now() time.Time {
	if r.Now != nil {
		return r.Now()
	}
	return time.Now()
}

func cloneMap(in map[string]string) map[string]string {
	if len(in) == 0 {
		return nil
	}
	out := make(map[string]string, len(in))
	for k, v := range in {
		out[k] = v
	}
	return out
}
