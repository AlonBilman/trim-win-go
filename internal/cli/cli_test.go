package cli

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestTasksCommandShowsCatalog(t *testing.T) {
	code, stdout, stderr := runForTest("tasks")

	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr)
	}
	for _, want := range []string{"Windows component cleanup", "storage.component-cleanup", "Catalog only"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("tasks output missing %q:\n%s", want, stdout)
		}
	}
}

func TestExplainCommandShowsSafetyDetails(t *testing.T) {
	code, stdout, stderr := runForTest("explain", "advanced.restore-point-deletion")

	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr)
	}
	for _, want := range []string{"Restore point deletion", "Preview only", "typed_confirmation", "Why not runnable"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("explain output missing %q:\n%s", want, stdout)
		}
	}
}

func TestRunUnknownTaskApplyFails(t *testing.T) {
	code, stdout, stderr := runForTest("run", "--task", "missing.task", "--apply")

	if code == 0 {
		t.Fatalf("expected non-zero exit, stdout = %s", stdout)
	}
	if !strings.Contains(stderr, "refusing to execute") {
		t.Fatalf("stderr missing refusal:\n%s", stderr)
	}
}

func TestMenuCanExit(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := RunMenu(context.Background(), strings.NewReader("0\n"), &stdout, &stderr)

	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "TRIMWIN") || !strings.Contains(stdout.String(), "Goodbye") {
		t.Fatalf("unexpected menu output:\n%s", stdout.String())
	}
}

func TestMenuPlanExplainsPreviewOnly(t *testing.T) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := RunMenu(context.Background(), strings.NewReader("1\n\n0\n"), &stdout, &stderr)

	if code != 0 {
		t.Fatalf("exit code = %d, stderr = %s", code, stderr.String())
	}
	if !strings.Contains(stdout.String(), "Preview only. This does not change your PC.") {
		t.Fatalf("menu plan did not explain preview-only behavior:\n%s", stdout.String())
	}
}

func runForTest(args ...string) (int, string, string) {
	var stdout bytes.Buffer
	var stderr bytes.Buffer
	code := Run(context.Background(), args, &stdout, &stderr)
	return code, stdout.String(), stderr.String()
}
