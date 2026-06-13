package engine

import (
	"context"
	"time"
)

type Risk string

const (
	RiskLow      Risk = "low"
	RiskMedium   Risk = "medium"
	RiskHigh     Risk = "high"
	RiskCritical Risk = "critical"
)

type OperationKind string

const (
	OperationScan        OperationKind = "scan"
	OperationCommand     OperationKind = "command"
	OperationDelete      OperationKind = "delete"
	OperationUnsupported OperationKind = "unsupported"
)

type Task struct {
	ID              string
	Title           string
	Description     string
	Risk            Risk
	DefaultEnabled  bool
	RequiresAdmin   bool
	Protected       bool
	Reversible      bool
	Operations      []Operation
	JournalMetadata map[string]string
}

type Operation struct {
	Kind        OperationKind
	Description string
	Command     string
	Args        []string
	Target      string
}

type PlanOptions struct {
	Apply          bool
	MaxRisk        Risk
	AllowProtected bool
	SelectedTasks  []string
	IsAdmin        bool
	Now            time.Time
}

type Plan struct {
	DryRun     bool
	Tasks      []PlannedTask
	Skipped    []SkippedTask
	CreatedAt  time.Time
	RequiresOK bool
}

type PlannedTask struct {
	Task       Task
	Blocked    bool
	Blockers   []string
	Operations []Operation
}

type SkippedTask struct {
	TaskID  string
	Reason  string
	Blocked bool
}

type JournalEntry struct {
	Time      time.Time
	TaskID    string
	Operation Operation
	DryRun    bool
	Status    string
	Error     string
	Metadata  map[string]string
}

type Executor interface {
	Execute(ctx context.Context, op Operation, dryRun bool) error
}
